package decorators

import (
	"context"
	"strconv"
	"strings"

	v2 "github.com/bit/project-operator/api/v2"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

func init() {
	addToProjectResources(genericResources)
}

func genericResources(ctx context.Context, sp *v2.BITProject) {
	for _, res := range getGenericResources(ctx) {
		addUpdate(ctx, res.DeepCopyObject().(client.Object), decorateGenericResources)
	}

	for _, res := range getDeletableGenericResources(ctx) {
		addDelete(ctx, res.ToObject(sp.GetNamespace()))
	}
}

func decorateGenericResources(ctx context.Context, status *v2.BITProjectStatus, o client.Object) client.Object {
	// get the generic resource from cache and use it's data
	res := getGenericResourceFor(ctx, o)
	copyAsUnstructured(o, res, "metadata")
	copyAsUnstructured(o, res, "status")

	if len(status.Alerting.AlertOverrides) > 0 {
		// handle prom rules
		res = overridePromRules(res, status.Alerting.AlertOverrides)
	}

	return res
}

func copyAsUnstructured(from client.Object, to client.Object, fields ...string) {
	usFrom := from.(runtime.Unstructured).UnstructuredContent()
	usTo := to.(runtime.Unstructured).UnstructuredContent()
	val, ok, _ := unstructured.NestedMap(usFrom, fields...)
	if ok {
		_ = unstructured.SetNestedMap(usTo, val, fields...)
	}
}

func overridePromRules(res client.Object, overrides map[string]v2.AlertingConfig) client.Object {
	if res.GetObjectKind().GroupVersionKind().Kind == "PrometheusRule" {
		us := res.(runtime.Unstructured).UnstructuredContent()
		if groups, ok, _ := unstructured.NestedSlice(us, "spec", "groups"); ok {
			for _, group := range groups {
				g := unstructured.Unstructured{Object: group.(map[string]interface{})}
				updatePromRules(g, overrides)
			}
			_ = unstructured.SetNestedSlice(res.(runtime.Unstructured).UnstructuredContent(), groups, "spec", "groups")
		}
	}
	return res
}

func updatePromRules(group unstructured.Unstructured, overrides map[string]v2.AlertingConfig) {
	if rules, ok, _ := unstructured.NestedSlice(group.UnstructuredContent(), "rules"); ok {
		for _, rule := range rules {
			r := unstructured.Unstructured{Object: rule.(map[string]interface{})}
			if alert, ok, _ := unstructured.NestedString(r.UnstructuredContent(), "alert"); ok {
				if override, ok := overrides[alert]; ok {
					updatePromRuleLabels(r, override)
				}
			}
		}
		_ = unstructured.SetNestedSlice(group.UnstructuredContent(), rules, "rules")
	}
}

func updatePromRuleLabels(r unstructured.Unstructured, override v2.AlertingConfig) {
	if labels, ok, _ := unstructured.NestedMap(r.UnstructuredContent(), "labels"); ok {
		if _, ok := labels["bit_alerting_email"]; ok && override.Email != "" {
			labels["bit_alerting_email"] = string(override.Email)
		}
		if _, ok := labels["bit_alarm_type"]; ok && override.AlarmType != "" {
			labels["bit_alarm_type"] = string(override.AlarmType)
		}
		if _, ok := labels["bit_incident"]; ok && override.Incident != nil {
			labels["bit_incident"] = strings.Title(strconv.FormatBool(*override.Incident))
		}
		if _, ok := labels["bit_resp_type"]; ok && override.RespType != "" {
			labels["bit_resp_type"] = string(override.RespType)
		}
		if _, ok := labels["bit_resp"]; ok && override.RespCode != nil {
			labels["bit_resp"] = strconv.Itoa(*override.RespCode)
		}
		if _, ok := labels["severity"]; ok && override.Severity != "" {
			labels["severity"] = string(override.Severity)
		}
		_ = unstructured.SetNestedMap(r.UnstructuredContent(), labels, "labels")
	}
}
