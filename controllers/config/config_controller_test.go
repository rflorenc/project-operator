package config

import (
	"context"

	. "github.com/onsi/ginkgo"
	. "github.com/onsi/gomega"

	v2 "github.com/bit/project-operator/api/v2"
	"github.com/bit/project-operator/pkg/config"
	"github.com/bit/project-operator/pkg/test"
	"github.com/google/uuid"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

var _ = Describe("ConfigReconciler", func() {
	var (
		r         *ConfigReconciler
		cm        *corev1.ConfigMap
		namespace string
		cmName    string
		scheme    *runtime.Scheme
		cl        client.Client
		ctx       context.Context
	)
	BeforeEach(func() {
		ctx = context.TODO()

		scheme = runtime.NewScheme()
		utilruntime.Must(clientgoscheme.AddToScheme(scheme))
		utilruntime.Must(v2.AddToScheme(scheme))

		namespace = uuid.NewString()
		cmName = uuid.NewString()

		r = &ConfigReconciler{nn: types.NamespacedName{Namespace: namespace, Name: cmName}, Log: ctrl.Log}
		cm = &corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: cmName},
			Data:       make(map[string]string),
			BinaryData: make(map[string][]byte),
		}
	})

	Context("isMyConfig", func() {
		It("should be false with nil object", func() {
			Ω(r.isMyConfig(nil)).Should(BeFalse())
		})
		It("should be false with incorrect namespace", func() {
			cm.ObjectMeta.Namespace = uuid.NewString()
			Ω(r.isMyConfig(cm)).Should(BeFalse())
		})
		It("should be false with incorrect name", func() {
			cm.ObjectMeta.Name = uuid.NewString()
			Ω(r.isMyConfig(cm)).Should(BeFalse())
		})
		It("should be true", func() {
			Ω(r.isMyConfig(cm)).Should(BeTrue())
		})
	})

	Context("updateLocalConfig", func() {
		BeforeEach(func() {
			config.Reset()
			cm.Data["config.yaml"] = test.DefaultConfigString
			cl = fake.NewClientBuilder().WithScheme(scheme).WithObjects(cm).Build()
			r.Reader = cl
		})
		It("should set the config", func() {
			Ω(config.IsSet()).Should(BeFalse())
			res, err := r.updateLocalConfig(ctx)
			Ω(res.Requeue).Should(BeFalse())
			Ω(res.IsZero()).Should(BeTrue())
			Ω(err).ShouldNot(HaveOccurred())
			Ω(config.IsSet()).Should(BeTrue())
		})
		It("should update the config", func() {
			res, err := r.updateLocalConfig(ctx)
			Ω(res.Requeue).Should(BeFalse())
			Ω(res.IsZero()).Should(BeTrue())
			Ω(err).ShouldNot(HaveOccurred())
			Ω(config.IsSet()).Should(BeTrue())
		})
		It("should fail when configmap is not found", func() {
			cl = fake.NewClientBuilder().WithScheme(scheme).Build()
			r.Reader = cl
			_, err := r.updateLocalConfig(ctx)
			Ω(err).Should(HaveOccurred())
		})
	})
})
