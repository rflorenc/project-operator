package decorators

import (
	"context"

	. "github.com/onsi/ginkgo"
	. "github.com/onsi/gomega"

	v2 "github.com/bit/project-operator/api/v2"
	"github.com/bit/project-operator/pkg/test"
	"github.com/google/uuid"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

var _ = Describe("bitprojectconfiguration", func() {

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
	Context("projectAdditionalRole()", func() {
		It("should create a project additional role and add it to update with replace", func() {
			projectAdditionalRole(ctx, sp)
			work := GetWork(ctx)

			Ω(work.Updates).Should(HaveLen(1))
			Ω(work.Updates[0].Replace).Should(BeTrue())
			Ω(work.Updates[0].O.GetName()).Should(Equal(RoleBitAdditional))
			Ω(work.Updates[0].O.GetNamespace()).Should(Equal(nsName))

			Ω(work.Deletes).Should(BeEmpty())
		})
	})
	Context("decorateProjectAdditionalRole()", func() {
		var (
			role *rbacv1.Role
		)
		BeforeEach(func() {
			role = &rbacv1.Role{}
			sp.Status = &v2.BITProjectStatus{
				AdditionalPolicyRules: map[string]rbacv1.PolicyRule{"1": {
					APIGroups: []string{"some-group"},
					Resources: []string{"some-resource"},
					Verbs:     []string{"some-verb"},
				}},
			}
		})
		It("should create a project additional role and add it to update and replace", func() {
			res := decorateProjectAdditionalRole(ctx, sp.Status, role)
			resRole, ok := res.(*rbacv1.Role)
			Ω(ok).Should(BeTrue())

			Ω(resRole.Rules).Should(HaveLen(1))
			Ω(resRole.Rules[0].APIGroups[0]).Should(Equal("some-group"))
			Ω(resRole.Rules[0].Resources[0]).Should(Equal("some-resource"))
			Ω(resRole.Rules[0].Verbs[0]).Should(Equal("some-verb"))
		})
	})
})
