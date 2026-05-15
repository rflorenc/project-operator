package decorators

import (
	"context"

	. "github.com/onsi/ginkgo"
	. "github.com/onsi/gomega"

	v2 "github.com/bit/project-operator/api/v2"
	"github.com/bit/project-operator/pkg/resources"
	"github.com/bit/project-operator/pkg/test"
	"github.com/google/uuid"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

var _ = Describe("resource", func() {

	var (
		name   string
		nsName string
		ctx    context.Context
		sp     *v2.BITProject
		dc     DecoratorContext
	)
	BeforeEach(func() {
		test.InitTestConfig()
		name = uuid.NewString()
		nsName = "test-namespace"
		sp = &v2.BITProject{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: nsName},
		}
		dc = Start(context.TODO(), nil, nil)
		ctx = dc.ForDecorator(nil)
	})
	Context("resourceQuotaComputing()", func() {
		It("should create a computing resource quota", func() {
			resourceQuotaComputing(ctx, sp)
			work := GetWork(ctx)

			Ω(work.Updates).Should(HaveLen(1))
			Ω(work.Updates[0].Replace).Should(BeFalse())
			Ω(work.Updates[0].O.GetName()).Should(Equal(quotaComputing))
			Ω(work.Updates[0].O.GetNamespace()).Should(Equal(nsName))

			Ω(work.Deletes).Should(BeEmpty())
		})
	})
	Context("resourceQuotaStorage()", func() {
		It("should create a storage resource quota", func() {
			resourceQuotaStorage(ctx, sp)
			work := GetWork(ctx)

			Ω(work.Updates).Should(HaveLen(1))
			Ω(work.Updates[0].Replace).Should(BeFalse())
			Ω(work.Updates[0].O.GetName()).Should(Equal(quotaStorage))
			Ω(work.Updates[0].O.GetNamespace()).Should(Equal(nsName))

			Ω(work.Deletes).Should(BeEmpty())
		})
	})
	Context("resourceObjectCount()", func() {
		It("should create a object count resource quota", func() {
			resourceObjectCount(ctx, sp)
			work := GetWork(ctx)

			Ω(work.Updates).Should(HaveLen(1))
			Ω(work.Updates[0].Replace).Should(BeFalse())
			Ω(work.Updates[0].O.GetName()).Should(Equal(quotaObjectCount))
			Ω(work.Updates[0].O.GetNamespace()).Should(Equal(nsName))

			Ω(work.Deletes).Should(BeEmpty())
		})
	})
	Context("decorator functions", func() {
		var (
			rq *corev1.ResourceQuota
		)
		BeforeEach(func() {
			rq = &corev1.ResourceQuota{}
			var maxPVC uint64 = 4
			sp.Status = &v2.BITProjectStatus{
				Resources: v2.BITProjectStatusResources{
					Project: resources.ProjectResources{
						Max: resources.Resources{CPU: "1", Memory: "2"},
					},
					Storage: resources.StorageResources{
						MaxTotalStorage: "3Gi",
						MaxPvc:          &maxPVC, // 4
						Classes: map[string]uint64{
							"sc1": 5,
							"sc2": 6,
						},
					},
					Object: resources.ObjectCount{
						Max: map[string]uint32{"pods": 7, "secrets": 8},
					},
				},
			}
		})
		Context("decorateResourceQuotaComputing", func() {
			It("should add computing quota", func() {
				res := decorateResourceQuotaComputing(ctx, sp.Status, rq)
				resRQ, ok := res.(*corev1.ResourceQuota)
				Ω(ok).Should(BeTrue())

				Ω(resRQ.Spec.Hard).Should(HaveLen(2))
				Ω(*resRQ.Spec.Hard.Cpu()).Should(Equal(resource.MustParse("1")))
				Ω(*resRQ.Spec.Hard.Memory()).Should(Equal(resource.MustParse("2")))

				Ω(resRQ.Spec.Scopes).Should(ConsistOf(corev1.ResourceQuotaScopeNotTerminating))
			})
		})
		Context("decorateResourceQuotaStorage", func() {
			It("should add storage quota", func() {
				res := decorateResourceQuotaStorage(ctx, sp.Status, rq)
				resRQ, ok := res.(*corev1.ResourceQuota)
				Ω(ok).Should(BeTrue())

				Ω(resRQ.Spec.Hard).Should(HaveLen(4))
				Ω(resRQ.Spec.Hard[corev1.ResourceRequestsStorage]).Should(Equal(resource.MustParse("3Gi")))
				Ω(resRQ.Spec.Hard[corev1.ResourcePersistentVolumeClaims]).Should(Equal(resource.MustParse("4")))
				Ω(resRQ.Spec.Hard["sc1.storageclass.storage.k8s.io/persistentvolumeclaims"]).Should(Equal(resource.MustParse("5")))
				Ω(resRQ.Spec.Hard["sc2.storageclass.storage.k8s.io/persistentvolumeclaims"]).Should(Equal(resource.MustParse("6")))

				Ω(resRQ.Spec.Scopes).Should(BeEmpty())
			})
		})
		Context("decorateResourceObjectCount", func() {
			It("should add object count quota", func() {
				res := decorateResourceObjectCount(ctx, sp.Status, rq)
				resRQ, ok := res.(*corev1.ResourceQuota)
				Ω(ok).Should(BeTrue())

				Ω(resRQ.Spec.Hard).Should(HaveLen(2))
				Ω(resRQ.Spec.Hard["pods"]).Should(Equal(*resource.NewQuantity(int64(7), resource.DecimalSI)))
				Ω(resRQ.Spec.Hard["secrets"]).Should(Equal(*resource.NewQuantity(int64(8), resource.DecimalSI)))

				Ω(resRQ.Spec.Scopes).Should(BeEmpty())
			})
		})
	})
})
