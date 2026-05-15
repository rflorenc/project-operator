package decorators

import (
	"strings"

	v2 "github.com/bit/project-operator/api/v2"
	"github.com/bit/project-operator/pkg/test"
	. "github.com/onsi/ginkgo"
	. "github.com/onsi/gomega"
	yaml2 "gopkg.in/yaml.v2"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/yaml"
	"k8s.io/utils/pointer"
)

var _ = Describe("generic-resources", func() {

	var (
		us *unstructured.Unstructured
	)
	BeforeEach(func() {
		test.InitTestConfig()
		m := map[string]interface{}{}
		decoder := yaml.NewYAMLOrJSONDecoder(strings.NewReader(promRuleInitial), 20)
		Ω(decoder.Decode(&m)).ShouldNot(HaveOccurred())
		us = &unstructured.Unstructured{Object: m}
	})
	Context("overridePromRules()", func() {
		It("should not touch the prom rules", func() {
			overridePromRules(us, nil)
			b, err := yaml2.Marshal(us.UnstructuredContent())
			Ω(err).ShouldNot(HaveOccurred())
			Ω(string(b)).Should(Equal(promRuleInitial))
		})

		It("should replace the overwritten labels", func() {
			var rc = 9999
			res := overridePromRules(us, map[string]v2.AlertingConfig{
				"KubePodCrashLooping": {
					RespCode:  &rc,
					Incident:  pointer.BoolPtr(false),
					RespType:  "SMS",
					AlarmType: "MANUAL",
					Email:     "other@email.com",
					Severity:  "warning",
				},
			})
			b, err := yaml2.Marshal(res.(runtime.Unstructured).UnstructuredContent())
			Ω(err).ShouldNot(HaveOccurred())
			Ω(string(b)).Should(Equal(promRuleReplaced))
		})
	})
})

const (
	promRuleInitial = `kind: PrometheusRule
spec:
  groups:
  - name: kubernetes-apps
    rules:
    - alert: KubePodCrashLooping
      labels:
        severity: critical
        bit_alarm_type: AUTO_OM
        bit_alerting_email: foo@bar.com
        bit_incident: "True"
        bit_resp: "1234"
        bit_resp_type: PHONE
`
	promRuleReplaced = `kind: PrometheusRule
spec:
  groups:
  - name: kubernetes-apps
    rules:
    - alert: KubePodCrashLooping
      labels:
        severity: warning
        bit_alarm_type: MANUAL
        bit_alerting_email: other@email.com
        bit_incident: "False"
        bit_resp: "9999"
        bit_resp_type: SMS
`
)
