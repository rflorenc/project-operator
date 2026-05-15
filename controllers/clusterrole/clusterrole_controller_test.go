package clusterrole

import (
	. "github.com/onsi/ginkgo"
	. "github.com/onsi/gomega"
)

var _ = Describe("ClusterRoleReconciler", func() {
	var ()
	BeforeEach(func() {
	})

	Context("contains", func() {
		It("should match with one matching", func() {
			Ω(contains([]string{"foo"}, "foo")).Should(BeTrue())
		})
		It("should not match with one matching", func() {
			Ω(contains([]string{"foo"}, "")).Should(BeFalse())
		})
	})
})
