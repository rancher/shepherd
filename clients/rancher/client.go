package rancher

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/rancher/shepherd/clients/rancher/auth"
	"github.com/rancher/shepherd/clients/rancher/auth/oidcprovider"
	"github.com/rancher/shepherd/clients/rancher/auth/saml"

	"github.com/pkg/errors"
	"github.com/rancher/norman/httperror"
	v3 "github.com/rancher/rancher/pkg/apis/management.cattle.io/v3"
	frameworkDynamic "github.com/rancher/shepherd/clients/dynamic"
	"github.com/rancher/shepherd/clients/ec2"
	"github.com/rancher/shepherd/clients/rancher/catalog"
	management "github.com/rancher/shepherd/clients/rancher/generated/management/v3"
	v1 "github.com/rancher/shepherd/clients/rancher/v1"

	kubeProvisioning "github.com/rancher/shepherd/clients/provisioning"
	"github.com/rancher/shepherd/clients/ranchercli"
	kubeRKE "github.com/rancher/shepherd/clients/rke"
	"github.com/rancher/shepherd/pkg/clientbase"
	"github.com/rancher/shepherd/pkg/config"
	"github.com/rancher/shepherd/pkg/environmentflag"
	"github.com/rancher/shepherd/pkg/session"
	"github.com/rancher/shepherd/pkg/wrangler"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/watch"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

// ErrNoMCM is returned by operations that require multi-cluster management.
var ErrNoMCM = errors.New("operation requires multi-cluster management")

// Client is the main rancher Client object that gives an end user access to the Provisioning and Management
// clients in order to create resources on rancher
type Client struct {
	// Client used to access management.cattle.io v3 API resources
	Management *management.Client
	// Client used to access Steve v1 API resources
	Steve *v1.Client
	// Client used to access catalog.cattle.io v1 API resources (apps, charts, etc.)
	Catalog *catalog.Client
	// Config used to test against a rancher instance
	RancherConfig *Config
	// Wrangler context to use to access management.cattle.io v3 API resources
	WranglerContext *wrangler.Context
	// CLI is the client used to interact with the Rancher CLI
	CLI *ranchercli.Client
	// Session is the session object used by the client to track all the resources being created by the client.
	Auth *auth.Client
	// Session is the session object used by the client to track all the resources being created by the client.
	Session *session.Session
	// Flags is the environment flags used by the client to test selectively against a rancher instance.
	Flags      *environmentflag.EnvironmentFlags
	restConfig *rest.Config
	UserID     string
}

// NewClient is the constructor to the initializing a rancher Client. It takes a bearer token and session.Session. If bearer token is not provided,
// the bearer token provided in the configuration file is used.
func NewClient(bearerToken string, session *session.Session) (*Client, error) {
	rancherConfig := new(Config)
	config.LoadConfig(ConfigurationFileKey, rancherConfig)

	environmentFlags := environmentflag.NewEnvironmentFlags()
	environmentflag.LoadEnvironmentFlags(environmentflag.ConfigurationFileKey, environmentFlags)

	if bearerToken == "" {
		bearerToken = rancherConfig.AdminToken
	}

	c := &Client{
		RancherConfig: rancherConfig,
		Flags:         &environmentFlags,
	}

	return newClient(c, bearerToken, rancherConfig, session)
}

// NewClientForConfig is the constructor for initializing a rancher Client for the given config and session.
func NewClientForConfig(bearerToken string, rancherConfig *Config, session *session.Session) (*Client, error) {
	environmentFlags := environmentflag.NewEnvironmentFlags()
	environmentflag.LoadEnvironmentFlags(environmentflag.ConfigurationFileKey, environmentFlags)

	if bearerToken == "" {
		bearerToken = rancherConfig.AdminToken
	}

	c := &Client{
		RancherConfig: rancherConfig,
		Flags:         &environmentFlags,
	}

	return newClient(c, bearerToken, rancherConfig, session)
}

func newClient(c *Client, bearerToken string, config *Config, session *session.Session) (*Client, error) {
	if session != nil {
		session.CleanupEnabled = *config.Cleanup
	}

	var err error
	restConfig := newRestConfig(bearerToken, config)
	c.restConfig = restConfig
	c.Session = session

	if !c.Flags.GetValue(environmentflag.NoMCM) {
		c.Management, err = management.NewClient(clientOpts(restConfig, c.RancherConfig))
		if err != nil {
			return nil, err
		}

		c.Management.Ops.Session = session
	}

	c.Steve, err = v1.NewClient(clientOptsV1(restConfig, c.RancherConfig))
	if err != nil {
		return nil, err
	}

	c.Steve.Ops.Session = session

	if config.RancherCLI && !c.Flags.GetValue(environmentflag.NoMCM) {
		c.CLI, err = ranchercli.NewClient(session, bearerToken, config.Host, c.Management)
		if err != nil {
			return nil, err
		}
	}

	catalogClient, err := catalog.NewForConfig(restConfig, session)
	if err != nil {
		return nil, err
	}

	c.Catalog = catalogClient

	wranglerContext, err := wrangler.NewContext(context.TODO(), restConfig, session)
	if err != nil {
		return nil, err
	}

	c.WranglerContext = wranglerContext

	if !c.Flags.GetValue(environmentflag.NoMCM) {
		auth, err := auth.NewClient(c.Management, session)
		if err != nil {
			return nil, err
		}

		c.Auth = auth
	}

	splitBearerKey := strings.Split(bearerToken, ":")
	if len(splitBearerKey) < 2 {
		return nil, fmt.Errorf("invalid bearer token format: expected <tokenID>:<secret> or ext/<tokenID>:<secret>")
	}

	tokenID := splitBearerKey[0]
	if strings.HasPrefix(tokenID, "ext/") {
		tokenID = strings.TrimPrefix(tokenID, "ext/")
		tokenObj, err := c.WranglerContext.Ext.Token().Get(tokenID, metav1.GetOptions{})
		if err != nil {
			return nil, fmt.Errorf("failed to lookup ext token: %w", err)
		}
		c.UserID = tokenObj.Spec.UserID
	} else if !c.Flags.GetValue(environmentflag.NoMCM) {
		tokenObj, err := c.Management.Token.ByID(tokenID)
		if err != nil {
			return nil, fmt.Errorf("failed to lookup token: %w", err)
		}
		c.UserID = tokenObj.UserID
	}

	return c, nil
}

// newRestConfig is a constructor that sets ups rest.Config the configuration used by the Provisioning client.
func newRestConfig(bearerToken string, rancherConfig *Config) *rest.Config {
	return &rest.Config{
		Host:        rancherConfig.Host,
		BearerToken: bearerToken,
		TLSClientConfig: rest.TLSClientConfig{
			Insecure: *rancherConfig.Insecure,
			CAFile:   rancherConfig.CAFile,
		},
	}
}

// clientOpts is a constructor that sets ups clientbase.ClientOpts the configuration used by the Management client.
func clientOpts(restConfig *rest.Config, rancherConfig *Config) *clientbase.ClientOpts {
	return &clientbase.ClientOpts{
		URL:      fmt.Sprintf("https://%s/v3", rancherConfig.Host),
		TokenKey: restConfig.BearerToken,
		Insecure: restConfig.Insecure,
		CACerts:  rancherConfig.CACerts,
	}
}

// clientOptsV1 is a constructor that sets ups clientbase.ClientOpts the configuration used by the v1 Rancher clients.
func clientOptsV1(restConfig *rest.Config, rancherConfig *Config) *clientbase.ClientOpts {
	return &clientbase.ClientOpts{
		URL:      fmt.Sprintf("https://%s/v1", rancherConfig.Host),
		TokenKey: restConfig.BearerToken,
		Insecure: restConfig.Insecure,
		CACerts:  rancherConfig.CACerts,
	}
}

// doAction is used to post an action to an endpoint, and marshal the response into the output parameter.
func (c *Client) doAction(endpoint, action string, body []byte, output interface{}) error {
	url := "https://" + c.restConfig.Host + endpoint + "?action=" + action
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(body))
	if err != nil {
		return err
	}

	req.Header.Add("Authorization", "Bearer "+c.restConfig.BearerToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.Management.APIBaseClient.Ops.Client.Do(req)
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return httperror.NewAPIErrorLong(resp.StatusCode, resp.Status, url)
	}

	byteContent, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if len(byteContent) > 0 {
		err = json.Unmarshal(byteContent, output)
		if err != nil {
			return err
		}
		return nil
	}
	return fmt.Errorf("received empty response")
}

// AsUser accepts a user object, and then creates a token for said `user`. Then it instantiates and returns a Client using the token created.
// This function uses the login action, and user must have a correct username and password combination.
func (c *Client) AsUser(user *management.User) (*Client, error) {
	if c.Flags.GetValue(environmentflag.NoMCM) {
		return nil, ErrNoMCM
	}

	returnedToken, err := c.login(user, auth.LocalAuth)
	if err != nil {
		return nil, err
	}

	return NewClient(returnedToken.Token, c.Session)
}

// AsPublicAPIUser accepts a v3 user object, and then creates a token for said `user`. Then it instantiates and returns a Client using the token created.
func (c *Client) AsPublicAPIUser(user *v3.User, password string) (*Client, error) {
	if c.Flags.GetValue(environmentflag.NoMCM) {
		return nil, ErrNoMCM
	}

	returnedToken, err := c.loginPublicAPIUser(user, password, auth.LocalAuth)
	if err != nil {
		return nil, err
	}

	return NewClient(returnedToken.Token, c.Session)
}

// AsAuthUser accepts a user object, and then creates a token for said `user`. Then it instantiates and returns a Client using the token created.
// This function uses the login action, and user must have a correct username and password combination.
func (c *Client) AsAuthUser(user *management.User, authProvider auth.Provider) (*Client, error) {
	if c.Flags.GetValue(environmentflag.NoMCM) {
		return nil, ErrNoMCM
	}

	returnedToken, err := c.login(user, authProvider)
	if err != nil {
		return nil, err
	}

	return NewClientForConfig(returnedToken.Token, c.RancherConfig, c.Session)
}

// AsNamedAuthUser signs a user in through the auth config with the given name of an authentication provider and returns a Client bound to that session.
// An empty configName signs in through the provider's default config, as AsAuthUser does.
func (c *Client) AsNamedAuthUser(user *management.User, authProvider auth.Provider, configName string) (*Client, error) {
	returnedToken, err := c.loginWithCredentials(user.Username, user.Password, authProvider, configName)
	if err != nil {
		return nil, err
	}

	return NewClientForConfig(returnedToken.Token, c.RancherConfig, c.Session)
}

// AsSAMLUser signs a user in through a SAML provider and returns a Client bound to that session.
func (c *Client) AsSAMLUser(user *management.User, provider saml.Provider) (*Client, error) {
	if c.Flags.GetValue(environmentflag.NoMCM) {
		return nil, ErrNoMCM
	}

	result, err := c.Auth.SAML.Login(provider, user.Username, user.Password)
	if err != nil {
		return nil, err
	}

	if !result.Accepted {
		return nil, fmt.Errorf("Rancher did not accept the %s assertion for %s, it answered %d",
			provider.Name, user.Username, result.StatusCode)
	}

	return NewClientForConfig(result.SessionToken, c.RancherConfig, c.Session)
}

// AsOIDCUser signs a user in through an OpenID Connect provider and returns a Client bound to that session
func (c *Client) AsOIDCUser(user *management.User, provider oidcprovider.Provider) (*Client, error) {
	if c.Flags.GetValue(environmentflag.NoMCM) {
		return nil, ErrNoMCM
	}

	if provider.Name != c.Auth.KeycloakOIDC.Provider().Name {
		return nil, fmt.Errorf("this client drives the %s OpenID Connect provider, not %s",
			c.Auth.KeycloakOIDC.Provider().Name, provider.Name)
	}

	token, err := c.Auth.KeycloakOIDC.LoginAsUser(user.Username, user.Password)
	if err != nil {
		return nil, err
	}

	return NewClientForConfig(token.Token, c.RancherConfig, c.Session)
}

// ReLogin reinstantiates a Client to update its API schema. This function would be used for a non admin user that needs to be
// "reloaded" inorder to have updated permissions for certain resources.
func (c *Client) ReLogin() (*Client, error) {
	return NewClient(c.restConfig.BearerToken, c.Session)
}

// ReLoginForconfig reinstantiates a Client to update its API schema with the same Config. This function would be used for a non admin user that needs to be
// "reloaded" inorder to have updated permissions for certain resources.
func (c *Client) ReLoginForConfig(rancherConfig *Config) (*Client, error) {
	return NewClientForConfig(c.restConfig.BearerToken, rancherConfig, c.Session)
}

// WithSession accepts a session.Session and instantiates a new Client to reference this new session.Session. The main purpose is to use it
// when created "sub sessions" when tracking resources created at a test case scope.
func (c *Client) WithSession(session *session.Session) (*Client, error) {
	return NewClient(c.restConfig.BearerToken, session)
}

// WithSessionForConfig accepts a Config and a session.Session and instantiates a new Client to reference this new session.Session. The main purpose is to use it
// when created "sub sessions" when tracking resources created at a test case scope.
func (c *Client) WithSessionForConfig(rancherConfig *Config, session *session.Session) (*Client, error) {
	return NewClientForConfig(c.restConfig.BearerToken, rancherConfig, session)
}

// GetClusterCatalogClient is a function that takes a clusterID and instantiates a catalog client to directly communicate with that specific cluster.
func (c *Client) GetClusterCatalogClient(clusterID string) (*catalog.Client, error) {
	restConfig := *c.restConfig
	restConfig.Host = fmt.Sprintf("https://%s/k8s/clusters/%s", c.restConfig.Host, clusterID)

	catalogClient, err := catalog.NewForConfig(&restConfig, c.Session)
	if err != nil {
		return nil, err
	}

	return catalogClient, nil
}

// GetRancherDynamicClient is a helper function that instantiates a dynamic client to communicate with the rancher host.
func (c *Client) GetRancherDynamicClient() (dynamic.Interface, error) {
	dynamic, err := frameworkDynamic.NewForConfig(c.Session, c.restConfig)
	if err != nil {
		return nil, err
	}
	return dynamic, nil
}

// GetKubeAPIProvisioningClient is a function that instantiates a provisioning client that communicates with the Kube API of a cluster
func (c *Client) GetKubeAPIProvisioningClient() (*kubeProvisioning.Client, error) {
	provClient, err := kubeProvisioning.NewForConfig(c.restConfig, c.Session)
	if err != nil {
		return nil, err
	}

	return provClient, nil
}

// GetKubeAPIRKEClient is a function that instantiates a rke client that communicates with the Kube API of a cluster
func (c *Client) GetKubeAPIRKEClient() (*kubeRKE.Client, error) {
	rkeClient, err := kubeRKE.NewForConfig(c.restConfig, c.Session)
	if err != nil {
		return nil, err
	}

	return rkeClient, nil
}

// GetDownStreamClusterClient is a helper function that instantiates a dynamic client to communicate with a specific cluster.
func (c *Client) GetDownStreamClusterClient(clusterID string) (dynamic.Interface, error) {
	if c.Flags.GetValue(environmentflag.NoMCM) {
		return nil, ErrNoMCM
	}

	restConfig := *c.restConfig
	restConfig.Host = fmt.Sprintf("https://%s/k8s/clusters/%s", c.restConfig.Host, clusterID)

	dynamic, err := frameworkDynamic.NewForConfig(c.Session, &restConfig)
	if err != nil {
		return nil, err
	}
	return dynamic, nil
}

// SwitchContext is a helper function that changes the current context to `context` and instantiates a dynamic client
func (c *Client) SwitchContext(context string, clientConfig *clientcmd.ClientConfig) (dynamic.Interface, error) {
	overrides := clientcmd.ConfigOverrides{CurrentContext: context}

	rawConfig, err := (*clientConfig).RawConfig()
	if err != nil {
		return nil, err
	}

	updatedConfig := clientcmd.NewNonInteractiveClientConfig(rawConfig, rawConfig.CurrentContext, &overrides, (*clientConfig).ConfigAccess())

	restConfig, err := updatedConfig.ClientConfig()
	if err != nil {
		return nil, err
	}

	dynamic, err := frameworkDynamic.NewForConfig(c.Session, restConfig)
	if err != nil {
		return nil, err
	}

	return dynamic, nil
}

// GetEC2Client is a helper function that instantiates an aws ec2 client to communicate with the ec2 instances on aws.
func (c *Client) GetEC2Client() (*ec2.Client, error) {
	return ec2.NewClient()
}

// GetManagementWatchInterface is a functions used to get a watch.Interface from a resource created by the Management Client.
// As is the Management resources do not have a watch.Interface, so therefore, the dynamic Client is used to get the watch.Interface.
// The `schemaType` is a string that is found in different Management clients packages. Ex) management.ProjectType
func (c *Client) GetManagementWatchInterface(schemaType string, opts metav1.ListOptions) (watch.Interface, error) {
	if c.Flags.GetValue(environmentflag.NoMCM) {
		return nil, ErrNoMCM
	}

	schemaResource, ok := c.Management.APIBaseClient.Ops.Types[schemaType]
	if !ok {
		return nil, errors.New("Unknown schema type [" + schemaType + "]")
	}

	groupVersionResource := schema.GroupVersionResource{
		Group:    "management.cattle.io",
		Version:  "v3",
		Resource: schemaResource.PluralName,
	}
	dynamicClient, err := c.GetRancherDynamicClient()
	if err != nil {
		return nil, err
	}

	return dynamicClient.Resource(groupVersionResource).Watch(context.TODO(), opts)
}

// loginWithCredentials uses the given authentication provider to authenticate a user and return the token.
// A non-empty configName signs the user in through that auth config rather than the provider's default one.
func (c *Client) loginWithCredentials(username, password string, provider auth.Provider, configName string) (*management.Token, error) {
	token := &management.Token{}
	if configName == "" {
		configName = strings.ToLower(provider.String())
	}

	bodyContent, err := json.Marshal(struct {
		Username   string `json:"username"`
		Password   string `json:"password"`
		ConfigName string `json:"configName,omitempty"`
	}{
		Username:   username,
		Password:   password,
		ConfigName: configName,
	})
	if err != nil {
		return nil, err
	}

	endpoint := fmt.Sprintf("/v3-public/%vProviders/%v", provider.String(), configName)
	if err := c.doAction(endpoint, "login", bodyContent, token); err != nil {
		return nil, err
	}

	return token, nil
}

// login uses the local authentication provider to authenticate a user and return the token.
func (c *Client) login(user *management.User, provider auth.Provider) (*management.Token, error) {
	return c.loginWithCredentials(user.Username, user.Password, provider, "")
}

// loginPublicAPIUser uses the local authentication provider to authenticate a v3 user and return the token.
func (c *Client) loginPublicAPIUser(user *v3.User, password string, provider auth.Provider) (*management.Token, error) {
	return c.loginWithCredentials(user.Username, password, provider, "")
}

// IsConnected is a helper function that pings rancher ping endpoint with the management, steve and rest clients.
// Returns boolean value depending on if all the clients are able to get pong respond.
func (c *Client) IsConnected() (isConnected bool, err error) {
	mngmntPong := true

	if !c.Flags.GetValue(environmentflag.NoMCM) {
		mngmntPong, err = c.ping(c.Management.APIBaseClient.Ops.Client)
		if err != nil {
			return
		}
	}

	stevePong, err := c.ping(c.Steve.APIBaseClient.Ops.Client)
	if err != nil {
		return
	}

	restHTTP, err := rest.HTTPClientFor(c.restConfig)
	if err != nil {
		return false, err
	}
	restPong, err := c.ping(restHTTP)
	if err != nil {
		return
	}

	isConnected = mngmntPong == stevePong == restPong != isConnected
	return
}

// ping uses http client to ping rancher ping endpoint, returns boolean value if pong is returned
func (c *Client) ping(httpClient *http.Client) (bool, error) {
	url := "https://" + c.restConfig.Host + "/ping"
	pong := "pong"

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return false, err
	}

	req.Header.Add("Authorization", "Bearer "+c.restConfig.BearerToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return false, err
	}

	if resp != nil {
		defer resp.Body.Close()

		bodyBytes, err := io.ReadAll(resp.Body)
		if err != nil {
			return false, err
		}
		if len(bodyBytes) > 0 {
			return string(bodyBytes) == pong, err
		}
	}

	return false, err
}
