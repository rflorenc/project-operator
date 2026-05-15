package decorators

import (
	"context"

	v2 "github.com/bit/project-operator/api/v2"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const (
	// RoleBitAdditional the role that is created for each project, that defines the additional policies defined in the cr
	RoleBitAdditional = "bit-project-edit-additional"
)

func init() {
	addToProjectResources(projectAdditionalRole)
}

func projectAdditionalRole(ctx context.Context, sp *v2.BITProject) {
	role := &rbacv1.Role{
		ObjectMeta: metav1.ObjectMeta{
			Name:      RoleBitAdditional,
			Namespace: sp.Namespace,
		},
	}
	addReplace(ctx, role, decorateProjectAdditionalRole)
}

func decorateProjectAdditionalRole(_ context.Context, status *v2.BITProjectStatus, o client.Object) client.Object {
	role := o.(*rbacv1.Role)
	role.Rules = nil
	for _, rule := range status.AdditionalPolicyRules {
		role.Rules = append(role.Rules, rule)
	}

	return role
}
