package decorators

import (
	"context"

	v2 "github.com/bit/project-operator/api/v2"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const (
	annotationDiscovery            = "project.example.com/discovery"
	annotationOpenShiftDescription = "openshift.io/description"
	annotationOpenShiftDisplayName = "openshift.io/display-name"
	// AnnotationKubernetesNodeSelector use kubernetes node selector annotation instead of the openshift one
	// using the openshift one does not work with labels with empty values
	// https://docs.openshift.com/container-platform/3.11/admin_guide/scheduling/pod_placement.html
	annotationKubernetesNodeSelector = "scheduler.alpha.kubernetes.io/node-selector"

	annotationLoggingToken   = "logging.example.com/token"
	annotationLoggingIndex   = "logging.example.com/index"
	annotationLoggingEnabled = "logging.example.com/enabled"

	labelClassification = "project.example.com/classification"
	labelServiceCode    = "project.example.com/service-code"

	labelBITProjectInitialized = "project.example.com/initialized"
)

func init() {
	addToProjectResources(namespace)
}

func NewNamespace(name string, ns *corev1.Namespace) {
	ns.ObjectMeta = metav1.ObjectMeta{Name: name}
	if ns.ObjectMeta.Labels == nil {
		ns.ObjectMeta.Labels = make(map[string]string)
	}
	ns.ObjectMeta.Labels[labelBITProjectInitialized] = "true"
}

func namespace(ctx context.Context, sp *v2.BITProject) {
	ns := &corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{
			Name:        sp.Namespace,
			Annotations: make(map[string]string),
			Labels:      make(map[string]string),
		},
	}
	addUpdate(ctx, ns, decorateNamespace)
}

func decorateNamespace(ctx context.Context, status *v2.BITProjectStatus, o client.Object) client.Object {
	ns := o.(*corev1.Namespace)

	// annotations
	updateInMap(ns.Annotations, annotationOpenShiftDescription, status.Description)
	updateInMap(ns.Annotations, annotationOpenShiftDisplayName, status.DisplayName)
	updateInMap(ns.Annotations, annotationDiscovery, status.OrgGroup.ToDiscovery(ns.Namespace).JSON())
	updateInMap(ns.Annotations, annotationKubernetesNodeSelector, status.NodeSelectorString())
	updateInMap(ns.Annotations, annotationLoggingToken, status.Logging.SplunkToken)
	updateInMap(ns.Annotations, annotationLoggingIndex, status.Logging.SplunkIndex)
	updateInMap(ns.Annotations, annotationLoggingEnabled, boolToString(status.Logging.EnabledForAllPods))

	// labels
	if ns.Labels[labelBITProjectInitialized] != "" {
		setNewProject(ctx)
	}
	delete(ns.Labels, labelBITProjectInitialized)

	updateInMap(ns.Labels, labelServiceCode, string(status.ServiceCode))
	updateInMap(ns.Labels, labelClassification, string(status.Classification))

	return ns
}

func updateInMap(m map[string]string, key string, value string) {
	if value == "" {
		if _, ok := m[key]; ok {
			delete(m, key)
		}
	} else if m[key] != value {
		m[key] = value
	}
}

func boolToString(b bool) string {
	if b {
		return "true"
	}
	return ""
}
