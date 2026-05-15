package decorators

import (
	"context"
	"fmt"
	"strconv"

	v2 "github.com/bit/project-operator/api/v2"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const (
	storageClassSuffix string = ".storageclass.storage.k8s.io/"
	quotaComputing            = "bit-computing-quota"
	quotaStorage              = "bit-storage-quota"
	quotaObjectCount          = "bit-object-count-quota"
)

func init() {
	addToProjectResources(resourceQuotaComputing)
	addToProjectResources(resourceQuotaStorage)
	addToProjectResources(resourceObjectCount)
}

func resourceQuotaComputing(ctx context.Context, sp *v2.BITProject) {
	rq := &corev1.ResourceQuota{
		ObjectMeta: metav1.ObjectMeta{
			Namespace: sp.Namespace,
			Name:      quotaComputing,
		},
	}
	addUpdate(ctx, rq, decorateResourceQuotaComputing)
}

func decorateResourceQuotaComputing(_ context.Context, status *v2.BITProjectStatus, o client.Object) client.Object {
	rq := o.(*corev1.ResourceQuota)
	rq.Spec = corev1.ResourceQuotaSpec{
		Hard: corev1.ResourceList{
			corev1.ResourceCPU:    resource.MustParse(status.Resources.Project.Max.CPU),
			corev1.ResourceMemory: resource.MustParse(status.Resources.Project.Max.Memory),
		},
		Scopes: []corev1.ResourceQuotaScope{
			corev1.ResourceQuotaScopeNotTerminating,
		},
	}
	return rq
}

func resourceQuotaStorage(ctx context.Context, sp *v2.BITProject) {
	rq := &corev1.ResourceQuota{
		ObjectMeta: metav1.ObjectMeta{
			Namespace: sp.Namespace,
			Name:      quotaStorage,
		},
	}
	addUpdate(ctx, rq, decorateResourceQuotaStorage)
}

func decorateResourceQuotaStorage(_ context.Context, status *v2.BITProjectStatus, o client.Object) client.Object {
	rq := o.(*corev1.ResourceQuota)
	rq.Spec = corev1.ResourceQuotaSpec{
		Hard: corev1.ResourceList{
			corev1.ResourceRequestsStorage: resource.MustParse(status.Resources.Storage.MaxTotalStorage),
		},
	}

	// persistent value claim might be nil
	if status.Resources.Storage.MaxPvc != nil {
		rq.Spec.Hard[corev1.ResourcePersistentVolumeClaims] = resource.MustParse(strconv.FormatUint(*status.Resources.Storage.MaxPvc, 10))
	}

	// handle storage classes
	if status.Resources.Storage.Classes != nil {
		for st, sr := range status.Resources.Storage.Classes {
			rq.Spec.Hard[toRes(st, corev1.ResourcePersistentVolumeClaims)] = resource.MustParse(strconv.FormatUint(sr, 10))
		}
	}

	return rq
}

func toRes(storageClass string, resourceName corev1.ResourceName) corev1.ResourceName {
	return corev1.ResourceName(fmt.Sprintf("%s%s%v", storageClass, storageClassSuffix, resourceName))
}

func resourceObjectCount(ctx context.Context, sp *v2.BITProject) {
	rq := &corev1.ResourceQuota{
		ObjectMeta: metav1.ObjectMeta{
			Namespace: sp.Namespace,
			Name:      quotaObjectCount,
		},
	}
	addUpdate(ctx, rq, decorateResourceObjectCount)
}

func decorateResourceObjectCount(_ context.Context, status *v2.BITProjectStatus, o client.Object) client.Object {
	rq := o.(*corev1.ResourceQuota)

	list := corev1.ResourceList{}
	for res, max := range status.Resources.Object.Max {
		list[corev1.ResourceName(res)] = *resource.NewQuantity(int64(max), resource.DecimalSI)
	}

	rq.Spec = corev1.ResourceQuotaSpec{
		Hard: list,
	}
	return rq
}
