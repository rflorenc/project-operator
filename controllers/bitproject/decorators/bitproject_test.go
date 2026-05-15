package decorators

import (
	"context"

	. "github.com/onsi/ginkgo"
	. "github.com/onsi/gomega"

	v2 "github.com/bit/project-operator/api/v2"
	"github.com/bit/project-operator/pkg/config"
	"github.com/bit/project-operator/pkg/resources"
	"github.com/bit/project-operator/pkg/test"
	"github.com/google/uuid"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/json"
)

var _ = Describe("bitproject", func() {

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
	Context("BITProject()", func() {
		It("should add the project to update", func() {

			before, err := json.Marshal(sp)
			Ω(err).ShouldNot(HaveOccurred())

			BITProject(ctx, sp)
			work := GetWork(ctx)

			Ω(work.Updates).Should(HaveLen(1))
			Ω(work.Updates[0].Replace).Should(BeFalse())
			Ω(work.Updates[0].O.GetName()).Should(Equal(name))
			Ω(work.Updates[0].O.GetNamespace()).Should(Equal(nsName))

			after, err := json.Marshal(work.Updates[0].O)
			Ω(err).ShouldNot(HaveOccurred())

			// bit project should bot be changed in this function
			Ω(after).Should(Equal(before))

			Ω(work.Deletes).Should(BeEmpty())
		})
	})
	Context("NewBITProject()", func() {
		var (
			pr *v2.BITProjectRequest
		)
		BeforeEach(func() {
			pr = &v2.BITProjectRequest{
				ObjectMeta: metav1.ObjectMeta{Name: name},
				Spec: v2.BITProjectRequestSpec{
					Access:        v2.Access{},
					ContactEmails: []v2.EMailType{"foo@bar.com"},
				},
			}
		})

		It("should add the project to update", func() {
			newSP := NewBITProject(ctx, pr)

			Ω(newSP.GetName()).Should(Equal(name))
			Ω(newSP.GetNamespace()).Should(Equal(name))

			Ω(newSP.Annotations).ShouldNot(BeNil())
			Ω(newSP.Labels).ShouldNot(BeNil())

			Ω(newSP.Spec.ContactEmails).Should(Equal(pr.Spec.ContactEmails))
			Ω(newSP.Spec.Alerting.Email).Should(Equal(pr.Spec.ContactEmails[0]))
			Ω(newSP.Spec.Classification).Should(Equal(pr.Spec.Classification))
			Ω(newSP.Spec.ServiceCode).Should(Equal(pr.Spec.ServiceCode))
			Ω(newSP.Spec.Access).Should(Equal(pr.Spec.Access))
			Ω(newSP.Spec.OrgGroup).Should(Equal(pr.Spec.OrgGroup))

			cfg := test.DefaultConfig()
			Ω(newSP.Spec.Resources.Project).Should(Equal(cfg.Resources.Project))
		})
	})
	Context("decorateBitProject()", func() {
		var (
			pc  *v2.BITProjectConfiguration
			cfg *config.Config
		)
		BeforeEach(func() {
			cfg = test.DefaultConfig()
			sp = &v2.BITProject{
				ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: nsName},
				Spec: v2.BITProjectSpec{
					ContactEmails: []v2.EMailType{"foo@bar.com"},
					Resources: v2.BITProjectSpecResources{
						Project: resources.ProjectResources{
							Max: resources.Resources{
								CPU:    "99",
								Memory: "98Mi",
							},
						},
					},
					DisplayName: uuid.NewString(),
					Description: uuid.NewString(),
				},
			}
			pc = &v2.BITProjectConfiguration{
				Spec: v2.BITProjectConfigurationSpec{
					Resources: v2.BITProjectConfigurationSpecResources{
						Project:   &resources.ProjectResources{},
						Pod:       &resources.PodResources{},
						Container: &resources.ContainerResources{},
						Storage:   &resources.StorageResources{},
					},
					AdditionalPolicyRules: map[string]rbacv1.PolicyRule{"1": {
						APIGroups: []string{"some-group"},
						Resources: []string{"some-resource"},
						Verbs:     []string{"some-verb"},
					}},
				},
			}
			ctx = dc.ForDecorator(pc)
		})

		When("a bit project is decorated", func() {
			It("should return a bit project instance with a status", func() {
				res := decorateBitProject(ctx, nil, sp)
				resSP, ok := res.(*v2.BITProject)
				Ω(ok).Should(BeTrue())
				Ω(resSP.Status).ShouldNot(BeNil())
			})
			It("should set correct data from bit project", func() {
				resSP, _ := decorateBitProject(ctx, nil, sp).(*v2.BITProject)
				Ω(resSP.Status.DisplayName).Should(Equal(sp.Spec.DisplayName))
				Ω(resSP.Status.Description).Should(Equal(sp.Spec.Description))
				Ω(resSP.Status.OrgGroup).Should(Equal(sp.Spec.OrgGroup))
				Ω(resSP.Status.Access).Should(Equal(sp.Spec.Access))
				Ω(resSP.Status.ServiceCode).Should(Equal(sp.Spec.ServiceCode))
				Ω(resSP.Status.Classification).Should(Equal(sp.Spec.Classification))
				Ω(resSP.Status.ContactEmails).Should(Equal(sp.Spec.ContactEmails))
				Ω(resSP.Status.Alerting.Email).Should(Equal(sp.Spec.Alerting.Email))
				Ω(resSP.Status.Logging).Should(Equal(sp.Spec.Logging))
			})
			It("should set correct data from bit project configuration", func() {
				resSP, _ := decorateBitProject(ctx, nil, sp).(*v2.BITProject)
				Ω(resSP.Status.ClusterRoles).Should(Equal(pc.Spec.ClusterRoles))
				Ω(resSP.Status.NodeSelector).Should(Equal(pc.Spec.NodeSelector))
				Ω(resSP.Status.AdditionalPolicyRules).Should(Equal(pc.Spec.AdditionalPolicyRules))
			})
			It("should set correct project from spec", func() {
				resSP, _ := decorateBitProject(ctx, nil, sp).(*v2.BITProject)
				Ω(resSP.Status.Resources.Project.Max.CPU).Should(Equal("99"))
				Ω(resSP.Status.Resources.Project.Max.Memory).Should(Equal("98Mi"))
			})
			It("should set correct project memory from spec and cpu from config", func() {
				pc.Spec.Resources.Project.Max.CPU = "11"
				resSP, _ := decorateBitProject(ctx, nil, sp).(*v2.BITProject)
				Ω(resSP.Status.Resources.Project.Max.CPU).Should(Equal("11"))
				Ω(resSP.Status.Resources.Project.Max.Memory).Should(Equal("98Mi"))
			})
			It("should set correct project cpu from spec and memory from config", func() {
				pc.Spec.Resources.Project.Max.Memory = "11Mi"
				resSP, _ := decorateBitProject(ctx, nil, sp).(*v2.BITProject)
				Ω(resSP.Status.Resources.Project.Max.CPU).Should(Equal("99"))
				Ω(resSP.Status.Resources.Project.Max.Memory).Should(Equal("11Mi"))
			})
			It("should set correct pod resources from default configuration", func() {
				resSP, _ := decorateBitProject(ctx, nil, sp).(*v2.BITProject)
				Ω(resSP.Status.Resources.Pod.Min.CPU).Should(Equal(cfg.Resources.Pod.Min.CPU))
				Ω(resSP.Status.Resources.Pod.Min.Memory).Should(Equal(cfg.Resources.Pod.Min.Memory))
				Ω(resSP.Status.Resources.Pod.Max.CPU).Should(Equal(cfg.Resources.Pod.Max.CPU))
				Ω(resSP.Status.Resources.Pod.Max.Memory).Should(Equal(cfg.Resources.Pod.Max.Memory))
			})
			It("should set correct pod resources from bit project config", func() {
				pc.Spec.Resources.Pod.Min.CPU = "11"
				pc.Spec.Resources.Pod.Min.Memory = "12Mi"
				pc.Spec.Resources.Pod.Max.CPU = "21"
				pc.Spec.Resources.Pod.Max.Memory = "22Mi"
				resSP, _ := decorateBitProject(ctx, nil, sp).(*v2.BITProject)
				Ω(resSP.Status.Resources.Pod.Min.CPU).Should(Equal("11"))
				Ω(resSP.Status.Resources.Pod.Min.Memory).Should(Equal("12Mi"))
				Ω(resSP.Status.Resources.Pod.Max.CPU).Should(Equal("21"))
				Ω(resSP.Status.Resources.Pod.Max.Memory).Should(Equal("22Mi"))
			})

			It("should set correct container resources from default configuration", func() {
				resSP, _ := decorateBitProject(ctx, nil, sp).(*v2.BITProject)
				Ω(resSP.Status.Resources.Container.Min.CPU).Should(Equal(cfg.Resources.Container.Min.CPU))
				Ω(resSP.Status.Resources.Container.Min.Memory).Should(Equal(cfg.Resources.Container.Min.Memory))
				Ω(resSP.Status.Resources.Container.Default.CPU).Should(Equal(cfg.Resources.Container.Default.CPU))
				Ω(resSP.Status.Resources.Container.Default.Memory).Should(Equal(cfg.Resources.Container.Default.Memory))
				Ω(resSP.Status.Resources.Container.DefaultRequest.CPU).Should(Equal(cfg.Resources.Container.DefaultRequest.CPU))
				Ω(resSP.Status.Resources.Container.DefaultRequest.Memory).Should(Equal(cfg.Resources.Container.DefaultRequest.Memory))
				Ω(resSP.Status.Resources.Container.Max.CPU).Should(Equal(cfg.Resources.Container.Max.CPU))
				Ω(resSP.Status.Resources.Container.Max.Memory).Should(Equal(cfg.Resources.Container.Max.Memory))
			})
			It("should set correct container resources from bit project config", func() {
				pc.Spec.Resources.Container.Min.CPU = "11"
				pc.Spec.Resources.Container.Min.Memory = "12Mi"
				pc.Spec.Resources.Container.Default.CPU = "21"
				pc.Spec.Resources.Container.Default.Memory = "22Mi"
				pc.Spec.Resources.Container.DefaultRequest.CPU = "31"
				pc.Spec.Resources.Container.DefaultRequest.Memory = "32Mi"
				pc.Spec.Resources.Container.Max.CPU = "41"
				pc.Spec.Resources.Container.Max.Memory = "42Mi"
				resSP, _ := decorateBitProject(ctx, nil, sp).(*v2.BITProject)
				Ω(resSP.Status.Resources.Container.Min.CPU).Should(Equal("11"))
				Ω(resSP.Status.Resources.Container.Min.Memory).Should(Equal("12Mi"))
				Ω(resSP.Status.Resources.Container.Default.CPU).Should(Equal("21"))
				Ω(resSP.Status.Resources.Container.Default.Memory).Should(Equal("22Mi"))
				Ω(resSP.Status.Resources.Container.DefaultRequest.CPU).Should(Equal("31"))
				Ω(resSP.Status.Resources.Container.DefaultRequest.Memory).Should(Equal("32Mi"))
				Ω(resSP.Status.Resources.Container.Max.CPU).Should(Equal("41"))
				Ω(resSP.Status.Resources.Container.Max.Memory).Should(Equal("42Mi"))
			})

			It("should set correct storage resources from default configuration", func() {
				resSP, _ := decorateBitProject(ctx, nil, sp).(*v2.BITProject)
				Ω(resSP.Status.Resources.Storage.MaxPvcStorage).Should(Equal(cfg.Resources.Storage.MaxPvcStorage))
				Ω(resSP.Status.Resources.Storage.MaxPvc).Should(Equal(cfg.Resources.Storage.MaxPvc))
				Ω(resSP.Status.Resources.Storage.Classes).Should(Equal(cfg.Resources.Storage.Classes))
				Ω(resSP.Status.Resources.Storage.MaxTotalStorage).Should(Equal(cfg.Resources.Storage.MaxTotalStorage))
			})

			It("should set correct storage resources from bit project config", func() {
				pc.Spec.Resources.Storage.MaxPvcStorage = "11"
				var maxPvc uint64 = 22
				pc.Spec.Resources.Storage.MaxPvc = &maxPvc
				pc.Spec.Resources.Storage.Classes = map[string]uint64{"sc-1": 33, "sc-2": 34}
				pc.Spec.Resources.Storage.MaxTotalStorage = "44"
				resSP, _ := decorateBitProject(ctx, nil, sp).(*v2.BITProject)
				Ω(resSP.Status.Resources.Storage.MaxPvcStorage).Should(Equal(pc.Spec.Resources.Storage.MaxPvcStorage))
				Ω(resSP.Status.Resources.Storage.MaxPvc).Should(Equal(pc.Spec.Resources.Storage.MaxPvc))
				Ω(resSP.Status.Resources.Storage.Classes).Should(Equal(pc.Spec.Resources.Storage.Classes))
				Ω(resSP.Status.Resources.Storage.MaxTotalStorage).Should(Equal(pc.Spec.Resources.Storage.MaxTotalStorage))
			})

			It("should set correct object count from default configuration", func() {
				resSP, _ := decorateBitProject(ctx, nil, sp).(*v2.BITProject)
				Ω(resSP.Status.Resources.Object).Should(Equal(cfg.Resources.Object))
			})

			It("should set correct object count from bit project config", func() {
				pc.Spec.Resources.Object = resources.ObjectCount{Max: map[string]uint32{
					"pod": 11,
				}}
				resSP, _ := decorateBitProject(ctx, nil, sp).(*v2.BITProject)
				Ω(resSP.Status.Resources.Object).Should(Equal(pc.Spec.Resources.Object))
			})
		})
	})
})
