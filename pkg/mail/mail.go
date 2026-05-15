package mail

import (
	"fmt"
	"strings"

	v2 "github.com/bit/project-operator/api/v2"
	"github.com/bit/project-operator/pkg/config"
	"gopkg.in/mail.v2"
	"gopkg.in/yaml.v2"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
)

func SendMail(recipients []string, subject string, body string) error {
	cfg := config.GetConfig()

	d := mail.NewDialer(cfg.MailConfig.Host, cfg.MailConfig.Port, cfg.MailConfig.User, cfg.MailConfig.Password)

	m := mail.NewMessage()
	m.SetHeader("From", cfg.MailConfig.Sender)
	m.SetHeader("To", recipients...)
	m.SetHeader("Subject", subject)
	m.SetBody("text/html", body)

	return d.DialAndSend(m)
}

func NamespaceCreated(sp *v2.BITProject) {
	cfg := config.GetConfig()
	if cfg.MailConfig.Enabled {
		log := logf.Log.WithName("mail").WithValues("host", cfg.MailConfig.Host, "port", cfg.MailConfig.Port)

		clone := sp.DeepCopyObject().(*v2.BITProject)
		clone.ObjectMeta.ManagedFields = []metav1.ManagedFieldsEntry{}

		// Paas Mail
		body, err := yaml.Marshal(clone)
		if err != nil {
			log.Error(err, "Error marshalling project provisioning")
		}

		subject := fmt.Sprintf("[%v] OpenShift project '%v' has been created by ocp-project-provisioning-operator", cfg.ClusterName, sp.Namespace)

		err = SendMail([]string{cfg.MailConfig.Helpdesk},
			subject,
			"<pre>"+string(body)+"</pre>")

		if err != nil {
			log.Error(err, "Error sending helpdesk mail")
		} else {
			log.Info("helpdesk mail sent")
		}

		// Customer Mail
		if len(sp.Status.ContactEmails) > 0 {
			data := map[string]interface{}{
				"Cluster":   strings.TrimPrefix(strings.ToLower(cfg.ClusterName), "ocp"),
				"Namespace": sp.Namespace,
			}
			body, err := cfg.MailConfig.RenderTemplate("project-created", data)
			if err != nil {
				log.WithValues("template", "project-created").Error(err, "Error rendering mail template")
				return
			}
			err = SendMail(sp.Status.ContactEmails.Strings(), subject, body)

			if err != nil {
				log.Error(err, "Error sending customer mail")
			} else {
				log.Info("customer mail sent")
			}
		}
	}
}
