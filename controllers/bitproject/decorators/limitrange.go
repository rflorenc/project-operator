package decorators

import (
	"context"

	v2 "github.com/bit/project-operator/api/v2"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const (
	cpu                 = "cpu"
	memory              = "memory"
	storage             = "storage"
	limitRangeBitLimits = "bit-limits"
)

func init() {
	addToProjectResources(limitRange)
}

func limitRange(ctx context.Context, sp *v2.BITProject) {
	ns := &corev1.LimitRange{
		ObjectMeta: metav1.ObjectMeta{
			Namespace: sp.Namespace,
			Name:      limitRangeBitLimits,
		},
	}
	addUpdate(ctx, ns, decorateLimitRange)
}

func decorateLimitRange(_ context.Context, status *v2.BITProjectStatus, o client.Object) client.Object {
	lr := o.(*corev1.LimitRange)
	lr.Spec = corev1.LimitRangeSpec{
		Limits: []corev1.LimitRangeItem{
			{
				Type: corev1.LimitTypePod,
				Min: map[corev1.ResourceName]resource.Quantity{
					cpu:    resource.MustParse(status.Resources.Pod.Min.CPU),
					memory: resource.MustParse(status.Resources.Pod.Min.Memory),
				},
				Max: map[corev1.ResourceName]resource.Quantity{
					cpu:    resource.MustParse(status.Resources.Pod.Max.CPU),
					memory: resource.MustParse(status.Resources.Pod.Max.Memory),
				},
			},
			{
				Type: corev1.LimitTypeContainer,
				DefaultRequest: map[corev1.ResourceName]resource.Quantity{
					cpu:    resource.MustParse(status.Resources.Container.DefaultRequest.CPU),
					memory: resource.MustParse(status.Resources.Container.DefaultRequest.Memory),
				},
				Default: map[corev1.ResourceName]resource.Quantity{
					cpu:    resource.MustParse(status.Resources.Container.Default.CPU),
					memory: resource.MustParse(status.Resources.Container.Default.Memory),
				},
				Min: map[corev1.ResourceName]resource.Quantity{
					cpu:    resource.MustParse(status.Resources.Container.Min.CPU),
					memory: resource.MustParse(status.Resources.Container.Min.Memory),
				},
				Max: map[corev1.ResourceName]resource.Quantity{
					cpu:    resource.MustParse(status.Resources.Container.Max.CPU),
					memory: resource.MustParse(status.Resources.Container.Max.Memory),
				},
			},
			{ // https://docs.openshift.com/container-platform/3.11/admin_guide/limits.html#claim-limits
				Type: corev1.LimitTypePersistentVolumeClaim,
				Max: map[corev1.ResourceName]resource.Quantity{
					storage: resource.MustParse(status.Resources.Storage.MaxPvcStorage),
				},
			},
		},
	}

	return lr
}
