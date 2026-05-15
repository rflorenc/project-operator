package config

import (
	"bytes"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"text/template"

	"github.com/bit/project-operator/pkg/resources"
	sprig "github.com/go-task/slim-sprig"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/yaml"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
)

const (
	delimMarkerFmt       = "GO_TEMPLATE_DELIMITER %s %s"
	labelGenericResource = "project.example.com/generic-resource"
)

var (
	log                = logf.Log.WithName("template")
	customDelimPattern = regexp.MustCompile(fmt.Sprintf(delimMarkerFmt, `(\S+)`, `(\S+)`))
)

func readTemplates(config map[string]string, suffix string) map[string]string {
	templates := make(map[string]string)
	for fileName, content := range config {
		if strings.HasSuffix(fileName, suffix) {
			name := strings.TrimSuffix(fileName, filepath.Ext(fileName))
			templates[name] = content
		}
	}
	return templates
}

func (c *Config) GenericResources(project client.Object) (map[resources.GenericResourceID]client.Object, error) {
	clone := project.DeepCopyObject().(client.Object)
	res := make(map[resources.GenericResourceID]client.Object)
	for name := range c.resourceTemplates {
		if u, err := c.genericResource(name, clone); u != nil && err == nil {
			for k, v := range u {
				v.SetNamespace(project.GetNamespace())
				l := v.GetLabels()
				if l == nil {
					l = make(map[string]string)
				}
				l[labelGenericResource] = "true"
				v.SetLabels(l)
				res[k] = v
			}
		} else {
			return nil, err
		}
	}
	return res, nil
}

func (c *Config) genericResource(name string, project runtime.Object) (map[resources.GenericResourceID]client.Object, error) {
	var us runtime.Unstructured = &unstructured.Unstructured{}
	dat := c.resourceTemplates[name]

	if dat != "" {
		tmpl := template.New(name)

		if customDelimPattern.MatchString(dat) {
			matches := customDelimPattern.FindStringSubmatch(dat)
			tmpl = tmpl.Delims(matches[1], matches[2])
			// remove the marker
			dat = strings.ReplaceAll(dat, fmt.Sprintf(delimMarkerFmt, matches[1], matches[2]), "")
		}
		tmpl, err := tmpl.Funcs(sprig.TxtFuncMap()).Parse(dat)

		if err != nil {
			return nil, err
		}

		var tpl bytes.Buffer
		if err := tmpl.Execute(&tpl, project); err != nil {
			return nil, err
		}

		result := tpl.String()

		// template might be empty
		if result != "" {
			err = readTemplate(result, us)
			if err != nil {
				return nil, err
			}
			if us.IsList() {
				usl, err := us.(*unstructured.Unstructured).ToList()
				return asMap(usl), err
			}
			if (len(us.UnstructuredContent())) == 0 {
				return map[resources.GenericResourceID]client.Object{}, nil
			}
			o := us.(client.Object)
			return map[resources.GenericResourceID]client.Object{resources.GenericResourceIDFor(o): o}, nil
		} else {
			log.WithValues("name", name).Info("ignoring empty template")
		}
	}
	return nil, nil
}

func readTemplate(content string, target interface{}) error {
	decoder := yaml.NewYAMLOrJSONDecoder(strings.NewReader(content), 20)
	return decoder.Decode(target)
}

func asMap(usl *unstructured.UnstructuredList) map[resources.GenericResourceID]client.Object {
	m := make(map[resources.GenericResourceID]client.Object)

	// pointer slice -> iterate with index
	for i := range usl.Items {
		var u runtime.Unstructured = &usl.Items[i]
		o := u.(client.Object)
		m[resources.GenericResourceIDFor(o)] = o
	}

	return m
}

func NameForGenericObject(o client.Object) string {
	return o.GetObjectKind().GroupVersionKind().Kind + "-" + o.GetName()
}
