package bitproject

import (
	v2 "github.com/bit/project-operator/api/v2"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo"
	. "github.com/onsi/gomega"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/util/workqueue"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllertest"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

var _ = Describe("BITProjectReconciler", func() {
	var (
		pr          *v2.BITProjectRequest
		q           controllertest.Queue
		projectName string
	)
	BeforeEach(func() {
		projectName = uuid.NewString()
		pr = &v2.BITProjectRequest{
			ObjectMeta: metav1.ObjectMeta{
				Name: projectName,
			},
		}
		q = controllertest.Queue{Interface: workqueue.New()}
	})

	Context("addProject", func() {
		It("should add a correct project to the queue", func() {
			addProject(pr, q)
			Ω(q.Len()).Should(Equal(1))

			it, _ := q.Get()
			rr, ok := it.(reconcile.Request)
			Ω(ok).Should(BeTrue())
			Ω(rr.Namespace).Should(Equal(projectName))
			Ω(rr.Name).Should(Equal(projectName))
		})
		It("should add nothing if object is nil", func() {
			addProject(nil, q)
			Ω(q.Len()).Should(Equal(0))
		})
	})
})
