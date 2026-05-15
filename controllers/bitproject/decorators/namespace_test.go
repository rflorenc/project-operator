package decorators

import (
	"context"

	. "github.com/onsi/ginkgo"
	. "github.com/onsi/gomega"

	v2 "github.com/bit/project-operator/api/v2"
	"github.com/bit/project-operator/pkg/test"
	"github.com/google/uuid"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

var _ = Describe("namespace", func() {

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
	Context("namespace()", func() {
		It("should create a namespace and add it as an update", func() {
			namespace(ctx, sp)
			work := GetWork(ctx)

			Ω(work.Updates).Should(HaveLen(1))
			Ω(work.Updates[0].O.GetName()).Should(Equal(nsName))
			Ω(work.Updates[0].O.GetNamespace()).Should(BeEmpty())
			Ω(work.Updates[0].Replace).Should(BeFalse())

			Ω(work.Deletes).Should(BeEmpty())
		})
	})
	Context("decorateNamespace()", func() {
		var (
			ns          *corev1.Namespace
			description string
			displayName string
		)
		BeforeEach(func() {
			name = uuid.NewString()
			description = uuid.NewString()
			displayName = uuid.NewString()
			ns = &corev1.Namespace{
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{},
					Labels:      map[string]string{},
					Namespace:   nsName,
				},
			}
			sp.Status = &v2.BITProjectStatus{
				Description:    description,
				DisplayName:    displayName,
				Classification: "C1",
				ServiceCode:    "AAAAA",
				NodeSelector: map[string]string{
					"a": "b",
					"c": "d",
				},
				OrgGroup: v2.OrgGroupConfig{
					{
						ID: "A1234",
					},
				},
			}
		})
		It("should create a namespace and add it as an update", func() {
			res := decorateNamespace(ctx, sp.Status, ns)

			resNs, ok := res.(*corev1.Namespace)
			Ω(ok).Should(BeTrue())
			Ω(resNs.Annotations[annotationOpenShiftDescription]).Should(Equal(description))
			Ω(resNs.Annotations[annotationOpenShiftDisplayName]).Should(Equal(displayName))
			Ω(resNs.Annotations[annotationDiscovery]).Should(Equal("{\"applications\":[{\"id\":\"A1234\",\"name\":\"test-namespace\"}]}"))
			Ω(resNs.Annotations[annotationKubernetesNodeSelector]).Should(Equal("a=b,c=d"))
			Ω(resNs.Annotations).ShouldNot(HaveKey(annotationLoggingToken))
			Ω(resNs.Annotations).ShouldNot(HaveKey(annotationLoggingEnabled))

			Ω(resNs.Labels[labelServiceCode]).Should(Equal("AAAAA"))
			Ω(resNs.Labels[labelClassification]).Should(Equal("C1"))
		})
		It("should add logging annotations", func() {
			token := uuid.NewString()
			index := uuid.NewString()
			sp.Status.Logging.EnabledForAllPods = true
			sp.Status.Logging.SplunkToken = token
			sp.Status.Logging.SplunkIndex = index
			res := decorateNamespace(ctx, sp.Status, ns)

			resNs, ok := res.(*corev1.Namespace)
			Ω(ok).Should(BeTrue())
			Ω(resNs.Annotations[annotationLoggingToken]).Should(Equal(token))
			Ω(resNs.Annotations[annotationLoggingIndex]).Should(Equal(index))
			Ω(resNs.Annotations[annotationLoggingEnabled]).Should(Equal("true"))
		})
	})
})
