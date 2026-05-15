package decorators

import (
	"context"

	"github.com/bit/project-operator/pkg/config"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	v2 "github.com/bit/project-operator/api/v2"
	"github.com/bit/project-operator/pkg/resources"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

func BITProject(ctx context.Context, sp *v2.BITProject) {
	addStatusUpdate(ctx, sp, decorateBitProject)
}

func decorateBitProject(ctx context.Context, _ *v2.BITProjectStatus, o client.Object) client.Object {
	sp := o.(*v2.BITProject)

	pc := pc(ctx)
	cfg := cfg(ctx)
	if sp.Status == nil {
		sp.Status = &v2.BITProjectStatus{}
	}

	{
		// Metadata
		sp.Status.DisplayName = sp.Spec.DisplayName
		sp.Status.Description = sp.Spec.Description
	}
	sp.Status.ClusterRoles = pc.Spec.ClusterRoles
	sp.Status.NodeSelector = pc.Spec.NodeSelector
	sp.Status.AdditionalPolicyRules = pc.Spec.AdditionalPolicyRules

	sp.Status.OrgGroup = sp.Spec.OrgGroup
	sp.Status.Access = sp.Spec.Access
	sp.Status.ServiceCode = sp.Spec.ServiceCode
	sp.Status.Classification = sp.Spec.Classification
	sp.Status.ContactEmails = sp.Spec.ContactEmails
	sp.Status.Alerting = sp.Spec.Alerting
	sp.Status.Logging = sp.Spec.Logging

	{
		// Resources
		// project
		if pc.Spec.Resources.Project != nil && pc.Spec.Resources.Project.Max.CPU != "" {
			sp.Status.Resources.Project.Max.CPU = pc.Spec.Resources.Project.Max.CPU
		} else {
			sp.Status.Resources.Project.Max.CPU = sp.Spec.Resources.Project.Max.CPU
		}
		if pc.Spec.Resources.Project != nil && pc.Spec.Resources.Project.Max.Memory != "" {
			sp.Status.Resources.Project.Max.Memory = pc.Spec.Resources.Project.Max.Memory
		} else {
			sp.Status.Resources.Project.Max.Memory = sp.Spec.Resources.Project.Max.Memory
		}

		// pod
		if pc.Spec.Resources.Pod != nil && pc.Spec.Resources.Pod.Min.CPU != "" {
			sp.Status.Resources.Pod.Min.CPU = pc.Spec.Resources.Pod.Min.CPU
		} else {
			sp.Status.Resources.Pod.Min.CPU = cfg.Resources.Pod.Min.CPU
		}
		if pc.Spec.Resources.Pod != nil && pc.Spec.Resources.Pod.Min.Memory != "" {
			sp.Status.Resources.Pod.Min.Memory = pc.Spec.Resources.Pod.Min.Memory
		} else {
			sp.Status.Resources.Pod.Min.Memory = cfg.Resources.Pod.Min.Memory
		}
		if pc.Spec.Resources.Pod != nil && pc.Spec.Resources.Pod.Max.CPU != "" {
			sp.Status.Resources.Pod.Max.CPU = pc.Spec.Resources.Pod.Max.CPU
		} else {
			sp.Status.Resources.Pod.Max.CPU = cfg.Resources.Pod.Max.CPU
		}
		if pc.Spec.Resources.Pod != nil && pc.Spec.Resources.Pod.Max.Memory != "" {
			sp.Status.Resources.Pod.Max.Memory = pc.Spec.Resources.Pod.Max.Memory
		} else {
			sp.Status.Resources.Pod.Max.Memory = cfg.Resources.Pod.Max.Memory
		}

		// container
		if pc.Spec.Resources.Container != nil && pc.Spec.Resources.Container.Min.CPU != "" {
			sp.Status.Resources.Container.Min.CPU = pc.Spec.Resources.Container.Min.CPU
		} else {
			sp.Status.Resources.Container.Min.CPU = cfg.Resources.Container.Min.CPU
		}
		if pc.Spec.Resources.Container != nil && pc.Spec.Resources.Container.Min.Memory != "" {
			sp.Status.Resources.Container.Min.Memory = pc.Spec.Resources.Container.Min.Memory
		} else {
			sp.Status.Resources.Container.Min.Memory = cfg.Resources.Container.Min.Memory
		}
		if pc.Spec.Resources.Container != nil && pc.Spec.Resources.Container.Default.CPU != "" {
			sp.Status.Resources.Container.Default.CPU = pc.Spec.Resources.Container.Default.CPU
		} else {
			sp.Status.Resources.Container.Default.CPU = cfg.Resources.Container.Default.CPU
		}
		if pc.Spec.Resources.Container != nil && pc.Spec.Resources.Container.Default.Memory != "" {
			sp.Status.Resources.Container.Default.Memory = pc.Spec.Resources.Container.Default.Memory
		} else {
			sp.Status.Resources.Container.Default.Memory = cfg.Resources.Container.Default.Memory
		}
		if pc.Spec.Resources.Container != nil && pc.Spec.Resources.Container.DefaultRequest.CPU != "" {
			sp.Status.Resources.Container.DefaultRequest.CPU = pc.Spec.Resources.Container.DefaultRequest.CPU
		} else {
			sp.Status.Resources.Container.DefaultRequest.CPU = cfg.Resources.Container.DefaultRequest.CPU
		}
		if pc.Spec.Resources.Container != nil && pc.Spec.Resources.Container.DefaultRequest.Memory != "" {
			sp.Status.Resources.Container.DefaultRequest.Memory = pc.Spec.Resources.Container.DefaultRequest.Memory
		} else {
			sp.Status.Resources.Container.DefaultRequest.Memory = cfg.Resources.Container.DefaultRequest.Memory
		}
		if pc.Spec.Resources.Container != nil && pc.Spec.Resources.Container.Max.CPU != "" {
			sp.Status.Resources.Container.Max.CPU = pc.Spec.Resources.Container.Max.CPU
		} else {
			sp.Status.Resources.Container.Max.CPU = cfg.Resources.Container.Max.CPU
		}
		if pc.Spec.Resources.Container != nil && pc.Spec.Resources.Container.Max.Memory != "" {
			sp.Status.Resources.Container.Max.Memory = pc.Spec.Resources.Container.Max.Memory
		} else {
			sp.Status.Resources.Container.Max.Memory = cfg.Resources.Container.Max.Memory
		}

		if pc.Spec.Resources.Storage != nil {
			sp.Status.Resources.Storage = *pc.Spec.Resources.Storage
		} else {
			sp.Status.Resources.Storage = cfg.Resources.Storage
		}

		sp.Status.Resources.Object = pc.Spec.Resources.Object
	}
	{
		// Custom Resources
		cr, err := loadGenericResources(ctx, sp)
		if err != nil {
			AddError(ctx, sp, "error creating generic resources", err)
			return nil
		}
		sp.Status.AppliedGenericResources = resources.GenericResourceList{}
		for id := range cr {
			sp.Status.AppliedGenericResources = append(sp.Status.AppliedGenericResources, id)
		}
		sp.Status.AppliedGenericResources.Sort()
	}
	return sp
}

func NewBITProject(ctx context.Context, pr *v2.BITProjectRequest) *v2.BITProject {
	cfg := config.From(ctx)
	sp := &v2.BITProject{
		ObjectMeta: metav1.ObjectMeta{
			Namespace:   pr.Name,
			Name:        pr.Name,
			Labels:      make(map[string]string),
			Annotations: make(map[string]string),
		},
		Spec: v2.BITProjectSpec{
			Classification: pr.Spec.Classification,
			ContactEmails:  pr.Spec.ContactEmails,
			Alerting: v2.AlertingSetup{
				AlertingConfig: v2.AlertingConfig{
					Email:     pr.Spec.ContactEmails[0],
					AlarmType: cfg.Alerting.AlarmType,
					Severity:  cfg.Alerting.Severity,
					RespType:  cfg.Alerting.RespType,
				},
			},
			ServiceCode: pr.Spec.ServiceCode,
			Access:      pr.Spec.Access,
			OrgGroup:    pr.Spec.OrgGroup,
			Resources: v2.BITProjectSpecResources{
				Project: cfg.Resources.Project,
			},
		},
	}
	InitLabels(sp)
	AddFinalizer(sp)
	return sp
}

// AddFinalizer add the finalizer if not already applied.
// return true if the finalizer was added
func AddFinalizer(sp *v2.BITProject) bool {
	if !controllerutil.ContainsFinalizer(sp, BitProjectFinalizer) {
		controllerutil.AddFinalizer(sp, BitProjectFinalizer)
		return true
	}
	return false
}
