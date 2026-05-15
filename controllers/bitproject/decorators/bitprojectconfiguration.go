package decorators

import (
	"context"

	rbacv1 "k8s.io/api/rbac/v1"

	v2 "github.com/bit/project-operator/api/v2"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

func BITProjectConfiguration(ctx context.Context, sp *v2.BITProject) {
	pc := &v2.BITProjectConfiguration{
		ObjectMeta: metav1.ObjectMeta{Name: sp.Namespace},
	}
	addUpdate(ctx, pc, decorateBitProjectConfiguration)
}

func decorateBitProjectConfiguration(ctx context.Context, status *v2.BITProjectStatus, o client.Object) client.Object {
	pc := o.(*v2.BITProjectConfiguration)

	// do initial setup if new - no updates
	if pc.ObjectMeta.ResourceVersion == "" {
		var err error

		cfg := cfg(ctx)

		pc.Spec.ClusterRoles = v2.ClusterRoles{Edit: cfg.ClusterRoles.DefaultEdit, View: cfg.ClusterRoles.DefaultView}
		pc.Spec.NodeSelector, err = cfg.DefaultNodeSelector(status)
		pc.Spec.Resources.Project = &cfg.Resources.Project
		pc.Spec.Resources.Object = cfg.Resources.Object
		pc.Spec.AdditionalPolicyRules = make(map[string]rbacv1.PolicyRule)

		if err != nil {
			AddError(ctx, pc, "could not get default nodes selector", err)
			return nil
		}
	}

	return pc
}
