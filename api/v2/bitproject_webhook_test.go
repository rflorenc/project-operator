package v2_test

import (
	. "github.com/onsi/ginkgo"
	. "github.com/onsi/gomega"

	v2 "github.com/bit/project-operator/api/v2"
	"github.com/bit/project-operator/pkg/resources"
	"github.com/bit/project-operator/pkg/test"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

var _ = Describe("namespace", func() {

	var (
		sp *v2.BITProject
	)
	BeforeEach(func() {
		test.InitTestConfig()
		sp = &v2.BITProject{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "foo",
				Namespace: "foo",
			},
			Spec: v2.BITProjectSpec{
				Classification: "C1",
				Resources: v2.BITProjectSpecResources{
					Project: resources.ProjectResources{
						Max: resources.Resources{CPU: "1", Memory: "1Gi"},
					},
				},
			},
		}
	})
	Context("BITProject()", func() {
		Context("Validate()", func() {
			When("all is ok", func() {
				It("should be valid", func() {
					err := sp.Validate()
					Ω(err).ShouldNot(HaveOccurred())
				})
			})
			When("the name is not equal the namespace", func() {
				It("should should return a validation error", func() {
					sp.Namespace = "bar"
					err := sp.Validate()
					Ω(err).Should(HaveOccurred())
					Ω(err.Error()).Should(Equal(`only project name "bar" is allowed; current: "foo"`))
				})
			})
			When("max cpu is higher than the limit", func() {
				It("should should return a validation error", func() {
					sp.Spec.Resources.Project.Max.CPU = "999"
					err := sp.Validate()
					Ω(err).Should(HaveOccurred())
					Ω(err.Error()).Should(HavePrefix(`project.max.cpu "999" must be <=`))
				})
			})
			When("max memory is higher than the limit", func() {
				It("should should return a validation error", func() {
					sp.Spec.Resources.Project.Max.Memory = "999Gi"
					err := sp.Validate()
					Ω(err).Should(HaveOccurred())
					Ω(err.Error()).Should(HavePrefix(`project.max.memory "999Gi" must be <=`))
				})
			})
		})

		Context("ValidateUpdate()", func() {
			var (
				oldSp *v2.BITProject
			)
			BeforeEach(func() {
				oldSp = sp.DeepCopy()
			})
			When("all is ok", func() {
				It("should be valid", func() {
					err := sp.ValidateUpdate(oldSp)
					Ω(err).ShouldNot(HaveOccurred())
				})
			})
			When("classification is changed", func() {
				It("should should return a validation error", func() {
					sp.Spec.Classification = "C2"
					err := sp.ValidateUpdate(oldSp)
					Ω(err).Should(HaveOccurred())
					Ω(err.Error()).Should(Equal(`classification may not be changed`))
				})
			})
		})
	})
})
