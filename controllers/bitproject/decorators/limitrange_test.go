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

var _ = Describe("limitRange", func() {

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
	Context("limitRange()", func() {
		It("should create a correctly named limit range", func() {
			limitRange(ctx, sp)
			work := GetWork(ctx)

			Ω(work.Updates).Should(HaveLen(1))
			Ω(work.Updates[0].Replace).Should(BeFalse())
			Ω(work.Updates[0].O.GetName()).Should(Equal(limitRangeBitLimits))
			Ω(work.Updates[0].O.GetNamespace()).Should(Equal(nsName))

			Ω(work.Deletes).Should(BeEmpty())
		})
	})
	Context("decorateLimitRange()", func() {
		var (
			lr *corev1.LimitRange
		)
		BeforeEach(func() {
			lr = &corev1.LimitRange{}
			sp.Status = &v2.BITProjectStatus{
				Resources: v2.BITProjectStatusResources{
					Pod: resources.PodResources{
						Min: resources.Resources{CPU: "1", Memory: "2"},
						Max: resources.Resources{CPU: "3", Memory: "4"},
					},
					Container: resources.ContainerResources{
						Min:            resources.Resources{CPU: "5", Memory: "6"},
						Default:        resources.Resources{CPU: "7", Memory: "8"},
						DefaultRequest: resources.Resources{CPU: "9", Memory: "10"},
						Max:            resources.Resources{CPU: "11", Memory: "12"},
					},
					Storage: resources.StorageResources{
						MaxPvcStorage: "13Gi",
					},
				},
			}
		})
		It("should create a correct limits", func() {
			res := decorateLimitRange(ctx, sp.Status, lr)
			resLR, ok := res.(*corev1.LimitRange)
			Ω(ok).Should(BeTrue())

			Ω(resLR.Spec.Limits).Should(HaveLen(3))
			pod := resLR.Spec.Limits[0]
			Ω(pod.Type).Should(Equal(corev1.LimitTypePod))
			Ω(*pod.Min.Cpu()).Should(Equal(resource.MustParse("1")))
			Ω(*pod.Min.Memory()).Should(Equal(resource.MustParse("2")))
			Ω(*pod.Max.Cpu()).Should(Equal(resource.MustParse("3")))
			Ω(*pod.Max.Memory()).Should(Equal(resource.MustParse("4")))

			container := resLR.Spec.Limits[1]
			Ω(container.Type).Should(Equal(corev1.LimitTypeContainer))
			Ω(*container.Min.Cpu()).Should(Equal(resource.MustParse("5")))
			Ω(*container.Min.Memory()).Should(Equal(resource.MustParse("6")))
			Ω(*container.Default.Cpu()).Should(Equal(resource.MustParse("7")))
			Ω(*container.Default.Memory()).Should(Equal(resource.MustParse("8")))
			Ω(*container.DefaultRequest.Cpu()).Should(Equal(resource.MustParse("9")))
			Ω(*container.DefaultRequest.Memory()).Should(Equal(resource.MustParse("10")))
			Ω(*container.Max.Cpu()).Should(Equal(resource.MustParse("11")))
			Ω(*container.Max.Memory()).Should(Equal(resource.MustParse("12")))

			pvc := resLR.Spec.Limits[2]
			Ω(pvc.Type).Should(Equal(corev1.LimitTypePersistentVolumeClaim))
			Ω(*pvc.Max.Storage()).Should(Equal(resource.MustParse("13Gi")))
		})
	})
})
