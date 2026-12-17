module github.com/rancher/shepherd

go 1.27.5

replace (
	github.com/docker/distribution => github.com/docker/distribution v2.8.2+incompatible // rancher-machine requires a replace is set
	// all rancher replacements
	github.com/rancher/aks-operator => github.com/rancher-teja/aks-operator v1.13.0-rc.1.0.20261222113345-3f2ddf68662a
	github.com/rancher/ali-operator => github.com/rancher-teja/ali-operator v1.13.0-rc.1.0.20261222114859-239931c51daf
	github.com/rancher/apiserver => github.com/rancher-teja/apiserver v0.9.3-0.20261222053512-895c364d0974
	github.com/rancher/eks-operator => github.com/rancher-teja/eks-operator v1.15.0-rc.1.0.20261222114507-04ad2d92b04c
	github.com/rancher/gke-operator => github.com/rancher-teja/gke-operator v1.15.0-rc.1.0.20261222114443-d25930dfa5a9
	github.com/rancher/lasso => github.com/rancher-teja/lasso v0.2.9-0.20261222045753-b60921826b46
	github.com/rancher/norman => github.com/rancher-teja/norman v0.9.3-0.20261222054806-698b00a2e5e4
	github.com/rancher/system-upgrade-controller/pkg/apis => github.com/rancher-teja/system-upgrade-controller/pkg/apis v0.0.0-20261222072044-d2e328f88549
	github.com/rancher/wrangler/v3 => github.com/rancher-teja/wrangler/v3 v3.6.0-rc.1.0.20261222074847-1b329109587a

	k8s.io/client-go => k8s.io/client-go v0.38.0
	sigs.k8s.io/cluster-api => sigs.k8s.io/cluster-api v1.14.4
)

require (
	github.com/Masterminds/semver/v3 v3.4.0
	github.com/aws/aws-sdk-go v1.55.8
	github.com/creasty/defaults v1.5.2
	github.com/gorilla/websocket v1.5.4-0.20250319132907-e064f32e3674
	github.com/hashicorp/go-multierror v1.1.1
	github.com/hashicorp/go-version v1.9.0
	github.com/hashicorp/hc-install v0.6.2
	github.com/hashicorp/terraform-exec v0.20.0
	github.com/hashicorp/terraform-json v0.20.0
	github.com/pkg/errors v0.9.1
	github.com/pkg/sftp v1.13.5
	github.com/prometheus-operator/prometheus-operator/pkg/apis/monitoring v0.52.0
	github.com/rancher/aks-operator v1.16.0-rc.7
	github.com/rancher/apiserver v0.9.6
	github.com/rancher/eks-operator v1.16.0-rc.6
	github.com/rancher/fleet/pkg/apis v0.17.0-rc.1
	github.com/rancher/gke-operator v1.16.0-rc.5
	github.com/rancher/lasso v0.2.10
	github.com/rancher/norman v0.10.2
	github.com/rancher/rancher/pkg/apis v0.0.0-20261113080752-fd05373f461d
	github.com/rancher/system-upgrade-controller/pkg/apis v0.0.0-20260923180507-96eced818739
	github.com/rancher/wrangler v1.1.2
	github.com/rancher/wrangler/v3 v3.8.0
	github.com/sirupsen/logrus v1.10.2
	github.com/spf13/cobra v1.10.2
	golang.org/x/crypto v0.61.0
	gopkg.in/yaml.v2 v2.4.0
	k8s.io/api v0.38.0
	k8s.io/apimachinery v0.38.0
	k8s.io/apiserver v0.38.0
	k8s.io/cli-runtime v0.38.0
	k8s.io/client-go v12.0.0+incompatible
	k8s.io/kube-aggregator v0.38.0
	k8s.io/kubectl v0.38.0
	sigs.k8s.io/cluster-api/api v1.14.4
	sigs.k8s.io/structured-merge-diff/v7 v7.0.1
	sigs.k8s.io/yaml v1.6.0
)

require (
	dario.cat/mergo v1.0.1 // indirect
	github.com/Azure/go-ansiterm v0.0.0-20250102033503-faa5f7b0171c // indirect
	github.com/MakeNowJust/heredoc v1.0.0 // indirect
	github.com/Microsoft/go-winio v0.6.2 // indirect
	github.com/ProtonMail/go-crypto v0.0.0-20230828082145-3c4c8a2d2371 // indirect
	github.com/apparentlymart/go-textseg/v15 v15.0.0 // indirect
	github.com/beorn7/perks v1.0.1 // indirect
	github.com/blang/semver/v4 v4.0.0 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/chai2010/gettext-go v1.0.3 // indirect
	github.com/cloudflare/circl v1.6.1 // indirect
	github.com/cyphar/filepath-securejoin v0.6.0 // indirect
	github.com/davecgh/go-spew v1.1.2-0.20180830191138-d8f796af33cc // indirect
	github.com/evanphx/json-patch v5.9.11+incompatible // indirect
	github.com/exponent-io/jsonpath v0.0.0-20210407135951-1de76d718b3f // indirect
	github.com/fatih/camelcase v1.0.0 // indirect
	github.com/fxamacker/cbor/v2 v2.9.4 // indirect
	github.com/go-errors/errors v1.5.1 // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-openapi/jsonpointer v1.0.2 // indirect
	github.com/go-openapi/jsonreference v1.0.2 // indirect
	github.com/go-openapi/swag/conv v0.29.2 // indirect
	github.com/go-openapi/swag/jsonutils v0.29.2 // indirect
	github.com/go-openapi/swag/pools v0.29.2 // indirect
	github.com/go-openapi/swag/typeutils v0.29.2 // indirect
	github.com/google/btree v1.1.3 // indirect
	github.com/google/gnostic-models v0.7.1 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/hashicorp/errwrap v1.1.0 // indirect
	github.com/hashicorp/go-cleanhttp v0.5.2 // indirect
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/jmespath/go-jmespath v0.4.0 // indirect
	github.com/kr/fs v0.1.0 // indirect
	github.com/kubereboot/kured v1.13.1 // indirect
	github.com/liggitt/tabwriter v0.0.0-20181228230101-89fcab3d43de // indirect
	github.com/matryer/moq v0.8.1 // indirect
	github.com/mitchellh/go-wordwrap v1.0.1 // indirect
	github.com/moby/spdystream v0.5.1 // indirect
	github.com/moby/term v0.5.2 // indirect
	github.com/monochromegane/go-gitignore v0.0.0-20200626010858-205db1a8cc00 // indirect
	github.com/munnerz/goautoneg v0.0.0-20191010083416-a7dc8b61c822 // indirect
	github.com/pandatix/go-abnf v0.5.5 // indirect
	github.com/peterbourgon/diskv/v3 v3.0.1 // indirect
	github.com/pmezard/go-difflib v1.0.1-0.20181226105442-5d4384ee4fb2 // indirect
	github.com/prometheus/client_golang v1.25.0 // indirect
	github.com/prometheus/client_model v0.6.3 // indirect
	github.com/prometheus/common v0.73.1 // indirect
	github.com/prometheus/procfs v0.22.0 // indirect
	github.com/rancher/ali-operator v1.16.0-rc.3 // indirect
	github.com/russross/blackfriday/v2 v2.1.0 // indirect
	github.com/spf13/pflag v1.0.10 // indirect
	github.com/x448/float16 v0.8.4 // indirect
	github.com/xlab/treeprint v1.2.0 // indirect
	github.com/zclconf/go-cty v1.14.1 // indirect
	go.yaml.in/yaml/v2 v2.4.4 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	go.yaml.in/yaml/v4 v4.0.0 // indirect
	golang.org/x/mod v0.43.0 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/oauth2 v0.38.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/term v0.49.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	golang.org/x/time v0.16.0 // indirect
	golang.org/x/tools v0.53.0 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
	gopkg.in/evanphx/json-patch.v4 v4.13.0 // indirect
	gopkg.in/inf.v0 v0.9.1 // indirect
	k8s.io/apiextensions-api v0.38.0 // indirect
	k8s.io/apiextensions-apiserver v0.38.0 // indirect
	k8s.io/code-generator v0.38.0 // indirect
	k8s.io/component-base v0.38.0 // indirect
	k8s.io/component-helpers v0.38.0 // indirect
	k8s.io/gengo v0.0.0-20261201014101-14b0fe469b16 // indirect
	k8s.io/gengo/v2 v2.0.0-20261201014101-14b0fe469b16 // indirect
	k8s.io/klog/v2 v2.140.0 // indirect
	k8s.io/kube-openapi v0.0.0-20261014044854-ca3452a79603 // indirect
	k8s.io/streaming v0.38.0 // indirect
	k8s.io/utils v0.0.0-20261209134722-0fdc4ec4e9cd // indirect
	sigs.k8s.io/cli-utils v0.37.2 // indirect
	sigs.k8s.io/json v0.0.0-20250730193827-2d320260d730 // indirect
	sigs.k8s.io/kustomize/api v0.21.3 // indirect
	sigs.k8s.io/kustomize/kyaml v0.21.3 // indirect
	sigs.k8s.io/randfill v1.0.0 // indirect
)

tool golang.org/x/tools/cmd/stringer
