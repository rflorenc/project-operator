module github.com/bit/project-operator

go 1.16

require (
	github.com/ghodss/yaml v1.0.0
	github.com/go-logr/logr v0.3.0
	github.com/go-playground/validator/v10 v10.6.1
	github.com/go-task/slim-sprig v0.0.0-20210107165309-348f09dbbbc0
	github.com/goccy/go-graphviz v0.0.9
	github.com/google/uuid v1.2.0
	github.com/onsi/ginkgo v1.16.3
	github.com/onsi/gomega v1.12.0
	github.com/openshift/api v0.0.0-20210428205234-a8389931bee7 // release-4.7
	go.uber.org/zap v1.15.0
	gopkg.in/alexcesaro/quotedprintable.v3 v3.0.0-20150716171945-2caba252f4dc // indirect
	gopkg.in/mail.v2 v2.3.1
	gopkg.in/yaml.v2 v2.4.0
	k8s.io/api v0.20.5
	k8s.io/apimachinery v0.20.5
	k8s.io/client-go v0.20.5
	k8s.io/klog/v2 v2.4.0
	k8s.io/utils v0.0.0-20201110183641-67b214c5f920
	sigs.k8s.io/controller-runtime v0.7.2
)
