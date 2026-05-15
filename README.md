# Project Operator

## CRD kubebuilder links

- [Markers for Config/Code Generation](https://book.kubebuilder.io/reference/markers.html)
- [CRD Generation](https://book.kubebuilder.io/reference/markers/crd.html)
- [CRD Validation](https://book.kubebuilder.io/reference/markers/crd-validation.html)
  [OpenAPI Specification](https://github.com/OAI/OpenAPI-Specification/blob/main/versions/3.0.0.md#schemaObject)

## CA bundle injection
[Certificate injection using Operators](https://docs.openshift.com/container-platform/4.6/networking/configuring-a-custom-pki.html#certificate-injection-using-operators_configuring-a-custom-pki)


## Manual run steps

```
# copy project-operator to $HOME/workspace/bit/ and go to correct dir
cd $HOME/workspace/bit/project-operator

# login to OpenShift cluster
oc login ... ...

# Create operator project
oc new-project bit-demo

# Install required CRDs
make install

# Build project operator
make build

# Helm install resources
helm install helm/project-operator --generate-name

# Execute binary in namespace bit-demo
export SKIP_WEBHOOK=false; export POD_NAMESPACE=bit-demo; export CONFIG_CONFIGMAP_NAME=project-operator-config; ./project-operator
```


## Scripted installation

See `hack/run_steps.txt` for output details.

This example assumes `$HOME/workspace/bit/project-operator` as the base directory.

```
pwd
$HOME/workspace/bit/project-operator

oc login ... ...

oc new-project bit-demo

./build-run-off-cluster.sh

```

## Creating bitProjectRequest CustomResources

As a developer or admin

`oc create -f bitProjectRequest-demo1.yaml`


## Operator-sdk setup steps

```bash
# init
operator-sdk init --domain example.com --repo github.com/bit/project-operator

# api
operator-sdk create api \
    --group project \
    --version v2 \
    --namespaced false \
    --resource \
    --controller \
    --kind BITProjectRequest

operator-sdk create api \
    --group project \
    --version v2 \
    --namespaced true \
    --resource \
    --controller \
    --kind BITProject

operator-sdk create api \
    --group project \
    --version v2 \
    --namespaced false \
    --resource \
    --controller false \
    --kind BITProjectConfiguration

operator-sdk create api \
    --group project \
    --version v2 \
    --namespaced false \
    --resource \
    --controller false \
    --kind BreakGlassRequest

# webhooks

operator-sdk create webhook \
  --group project \
  --version v2 \
  --kind BITProject \
  --defaulting \
  --programmatic-validation

operator-sdk create webhook \
  --group project \
  --version v2 \
  --kind BITProjectRequest \
  --defaulting \
  --programmatic-validation

operator-sdk create webhook \
  --group project \
  --version v2 \
  --kind BITProjectConfiguration \
  --defaulting \
  --programmatic-validation

operator-sdk create webhook \
  --group project \
  --version v2 \
  --kind BreakGlassRequest \
  --defaulting \
  --programmatic-validation
```


```
go env
GO111MODULE=""
GOARCH="amd64"
GOBIN=""
GOCACHE="/home/rlourenc/.cache/go-build"
GOENV="/home/rlourenc/.config/go/env"
GOEXE=""
GOEXPERIMENT=""
GOFLAGS=""
GOHOSTARCH="amd64"
GOHOSTOS="linux"
GOINSECURE=""
GOMODCACHE="/home/rlourenc/go/pkg/mod"
GONOPROXY=""
GONOSUMDB=""
GOOS="linux"
GOPATH="/home/rlourenc/go"
GOPRIVATE=""
GOPROXY="https://proxy.golang.org,direct"
GOROOT="/home/rlourenc/go"
GOSUMDB="sum.golang.org"
GOTMPDIR=""
GOTOOLDIR="/home/rlourenc/go/pkg/tool/linux_amd64"
GOVCS=""
GOVERSION="go1.17.2"
GCCGO="gccgo"
AR="ar"
CC="gcc"
CXX="g++"
CGO_ENABLED="1"
GOMOD="/home/rlourenc/workspace/bit/project-operator/go.mod"
CGO_CFLAGS="-g -O2"
CGO_CPPFLAGS=""
CGO_CXXFLAGS="-g -O2"
CGO_FFLAGS="-g -O2"
CGO_LDFLAGS="-g -O2"
PKG_CONFIG="pkg-config"
GOGCCFLAGS="-fPIC -m64 -pthread -fmessage-length=0 -fdebug-prefix-map=/tmp/go-build2577331346=/tmp/go-build -gno-record-gcc-switches"
```
