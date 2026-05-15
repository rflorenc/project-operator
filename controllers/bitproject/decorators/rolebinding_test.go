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

var _ = Describe("rolebinding", func() {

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
			Status:     &v2.BITProjectStatus{},
		}
		dc = Start(context.TODO(), nil, nil)
		ctx = dc.ForDecorator(nil)
	})
	Context("bitProjectEditRoleBinding()", func() {
		It("should create a project view role binding update with replace", func() {
			bitProjectEditRoleBinding(ctx, sp)
			work := GetWork(ctx)

			Ω(work.Updates).Should(HaveLen(1))
			Ω(work.Updates[0].Replace).Should(BeTrue())
			Ω(work.Updates[0].O.GetName()).Should(Equal(roleBindingBitProjectEditClusterRole))
			Ω(work.Updates[0].O.GetNamespace()).Should(Equal(nsName))

			Ω(work.Deletes).Should(BeEmpty())
		})
	})
	Context("bitProjectViewRoleBinding()", func() {
		It("should create a project view role binding update with replace", func() {
			bitProjectViewRoleBinding(ctx, sp)
			work := GetWork(ctx)

			Ω(work.Updates).Should(HaveLen(1))
			Ω(work.Updates[0].Replace).Should(BeTrue())
			Ω(work.Updates[0].O.GetName()).Should(Equal(roleBindingBitProjectViewClusterRole))
			Ω(work.Updates[0].O.GetNamespace()).Should(Equal(nsName))

			Ω(work.Deletes).Should(BeEmpty())
		})
	})
	Context("bitProjectEditAdditionalBinding()", func() {
		It("should create a project additional role binding update with replace", func() {
			bitProjectEditAdditionalBinding(ctx, sp)
			work := GetWork(ctx)

			Ω(work.Updates).Should(HaveLen(1))
			Ω(work.Updates[0].Replace).Should(BeTrue())
			Ω(work.Updates[0].O.GetName()).Should(Equal(RoleBitAdditional))
			Ω(work.Updates[0].O.GetNamespace()).Should(Equal(nsName))

			Ω(work.Deletes).Should(BeEmpty())
		})
	})
	Context("decorator functions", func() {
		var (
			rb *rbacv1.RoleBinding
		)
		BeforeEach(func() {
			rb = &rbacv1.RoleBinding{}
			sp.Status = &v2.BITProjectStatus{
				ClusterRoles: v2.ClusterRoles{
					Edit: "test-edit-cluster-role",
					View: "test-view-cluster-role",
				},
				Access: v2.Access{
					Editors: []v2.Actor{
						{Name: "edit-group"},
						{Name: "edit-user", Kind: v2.ActorTypeUser},
						{Name: "edit-sa", Kind: v2.ActorTypeServiceAccount, Namespace: ""},
						{Name: "edit-remote-sa", Kind: v2.ActorTypeServiceAccount, Namespace: "some-other-namespace"},
					},
					Viewers: []v2.Actor{
						{Name: "view-group"},
						{Name: "view-user", Kind: v2.ActorTypeUser},
						{Name: "view-sa", Kind: v2.ActorTypeServiceAccount, Namespace: ""},
						{Name: "view-remote-sa", Kind: v2.ActorTypeServiceAccount, Namespace: "some-other-namespace"}},
				},
				AdditionalPolicyRules: map[string]rbacv1.PolicyRule{"1": {
					APIGroups: []string{"some-group"},
					Resources: []string{"some-resource"},
					Verbs:     []string{"some-verb"},
				}},
			}
		})

		Context("decorateBitProjectAdditionalRoleBinding()", func() {
			It("should add the view role if standard access", func() {
				res := decorateBitProjectAdditionalRoleBinding(ctx, sp.Status, rb)
				resRb, ok := res.(*rbacv1.RoleBinding)
				Ω(ok).Should(BeTrue())

				Ω(resRb.RoleRef.APIGroup).Should(Equal("rbac.authorization.k8s.io"))
				Ω(resRb.RoleRef.Kind).Should(Equal("Role"))
				Ω(resRb.RoleRef.Name).Should(Equal(RoleBitAdditional))

				Ω(resRb.Subjects).Should(HaveLen(4))
				grp := resRb.Subjects[0]
				Ω(grp.Kind).Should(Equal("Group"))
				Ω(grp.APIGroup).Should(Equal("rbac.authorization.k8s.io"))
				Ω(grp.Name).Should(Equal("edit-group"))
				Ω(grp.Namespace).Should(Equal(""))
				usr := resRb.Subjects[1]
				Ω(usr.Kind).Should(Equal("User"))
				Ω(usr.APIGroup).Should(Equal("rbac.authorization.k8s.io"))
				Ω(usr.Name).Should(Equal("edit-user"))
				Ω(usr.Namespace).Should(Equal(""))
				sa := resRb.Subjects[2]
				Ω(sa.Kind).Should(Equal("ServiceAccount"))
				Ω(sa.APIGroup).Should(Equal(""))
				Ω(sa.Name).Should(Equal("edit-sa"))
				Ω(sa.Namespace).Should(Equal(""))
				sar := resRb.Subjects[3]
				Ω(sar.Kind).Should(Equal("ServiceAccount"))
				Ω(sar.APIGroup).Should(Equal(""))
				Ω(sar.Name).Should(Equal("edit-remote-sa"))
				Ω(sar.Namespace).Should(Equal("some-other-namespace"))
			})
		})
	})
})
