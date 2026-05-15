# BIT Project Operator

Kubernetes operator for managing project namespaces with automated RBAC, resource quotas, limit ranges, and alerting. Built with [operator-sdk](https://sdk.operatorframework.io/) and [kubebuilder v3](https://book.kubebuilder.io/).

## Overview

When a user creates a `BITProjectRequest`, the operator provisions a fully configured namespace with RBAC (editors/viewers), resource quotas (compute, storage, object count), limit ranges, alerting, Splunk logging integration, and enforced data classification..

## Architecture

The operator uses a **decorator pattern** where each decorator (namespace, role, rolebinding, limitrange, resourcequota, generic-resources) independently manages its resource type within the reconciliation loop.
So it would be easy to extend it to add additional types such as NetworkPolicies.

### Managed Resources

![Legend](doc/managed-resources-legend.png)

![Managed Resources](doc/managed-resources.png)

## CRDs

| CRD | Scope | Short Name | Purpose |
|---|---|---|---|
| `BITProjectRequest` | Cluster | `spr` | Entry point — users request a new project |
| `BITProject` | Namespaced | `sp` | Created automatically, owns namespace resources |
| `BITProjectConfiguration` | Cluster | `spc` | Cluster-wide defaults (quotas, roles, node selectors) |
| `BreakGlassRequest` | Cluster | — | Temporary elevated access with duration/notifications |

### Example BITProjectRequest

```yaml
apiVersion: project.example.com/v2
kind: BITProjectRequest
metadata:
  name: my-project
spec:
  classification: C2
  access:
    editors:
      - name: my-team-edit
    viewers:
      - name: my-team-view
  orgGroup:
    - id: ORG001
      environment: DEV
      instances: []
  serviceCode: ABCD
  contactEmails:
    - team@example.com
```

## Controllers

- **BITProjectRequestReconciler** — validates requests, creates `BITProject` resources
- **BITProjectReconciler** — reconciles namespace, RBAC, quotas, limits via decorators
- **ConfigReconciler** — watches operator ConfigMap, updates in-memory config
- **ClusterRoleReconciler** — manages aggregated ClusterRoles (`bit-project-edit`, `bit-project-view`)

## Installation

### Helm

```bash
oc login <cluster-url>
oc new-project bit-operator
make install
helm install project-operator helm/project-operator/ \
  --set operator.image.name=<registry>/project-operator \
  --set operator.image.version=v1.0.0
```

### Off-cluster (development)

```bash
oc login <cluster-url>
oc new-project bit-demo
./build-run-off-cluster.sh
```

Or manually:

```bash
make install && make build
helm install helm/project-operator --generate-name
export SKIP_WEBHOOK=false POD_NAMESPACE=bit-demo CONFIG_CONFIGMAP_NAME=project-operator-config
./project-operator
```

## Development

```bash
make build          # Build binary
make test           # Ginkgo tests + Helm lint
make manifests      # Generate CRDs, RBAC, webhooks
make doc            # Generate diagram
make gosec          # Security scanning
make docker-build   # Build container image
```

## References

- [Kubebuilder Markers](https://book.kubebuilder.io/reference/markers.html) | [CRD Generation](https://book.kubebuilder.io/reference/markers/crd.html) | [CRD Validation](https://book.kubebuilder.io/reference/markers/crd-validation.html)
- [OpenAPI Specification](https://github.com/OAI/OpenAPI-Specification/blob/main/versions/3.0.0.md#schemaObject)
- [Certificate Injection using Operators](https://docs.openshift.com/container-platform/4.6/networking/configuring-a-custom-pki.html#certificate-injection-using-operators_configuring-a-custom-pki)

## License

Apache License 2.0
