package decorators

import (
	"context"

	v2 "github.com/bit/project-operator/api/v2"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const (
	roleBindingBitProjectEditClusterRole    = "bit-project-edit"
	roleBindingBitProjectEditRoleAdditional = "bit-project-edit-additional"
	roleBindingBitProjectViewClusterRole    = "bit-project-view"
)

func init() {
	addToProjectResources(bitProjectEditRoleBinding)
	addToProjectResources(bitProjectViewRoleBinding)

	addToProjectResources(bitProjectEditAdditionalBinding)
}

func bitProjectEditRoleBinding(ctx context.Context, sp *v2.BITProject) {
	rb := &rbacv1.RoleBinding{
		ObjectMeta: metav1.ObjectMeta{
			Name:      roleBindingBitProjectEditClusterRole,
			Namespace: sp.Namespace,
		},
	}
	addReplace(ctx, rb, decorateBitProjectEditRoleBinding)
}

func decorateBitProjectEditRoleBinding(_ context.Context, status *v2.BITProjectStatus, o client.Object) client.Object {
	rb := o.(*rbacv1.RoleBinding)

	rb.RoleRef = rbacv1.RoleRef{
		Name:     status.ClusterRoles.Edit,
		Kind:     "ClusterRole",
		APIGroup: "rbac.authorization.k8s.io",
	}
	addSubjects(rb, status.Access.Editors)
	return rb
}

func bitProjectViewRoleBinding(ctx context.Context, sp *v2.BITProject) {
	rb := &rbacv1.RoleBinding{
		ObjectMeta: metav1.ObjectMeta{
			Name:      roleBindingBitProjectViewClusterRole,
			Namespace: sp.Namespace,
		},
	}
	addReplace(ctx, rb, decorateBitProjectViewRoleBinding)
}

func decorateBitProjectViewRoleBinding(_ context.Context, status *v2.BITProjectStatus, o client.Object) client.Object {
	rb := o.(*rbacv1.RoleBinding)

	rb.RoleRef = rbacv1.RoleRef{
		Name:     status.ClusterRoles.View,
		Kind:     "ClusterRole",
		APIGroup: "rbac.authorization.k8s.io",
	}
	addSubjects(rb, status.Access.Viewers)
	return rb
}

func bitProjectEditAdditionalBinding(ctx context.Context, sp *v2.BITProject) {
	rb := &rbacv1.RoleBinding{
		ObjectMeta: metav1.ObjectMeta{
			Name:      RoleBitAdditional,
			Namespace: sp.Namespace,
		},
	}
	addReplace(ctx, rb, decorateBitProjectAdditionalRoleBinding)

}

func decorateBitProjectAdditionalRoleBinding(_ context.Context, status *v2.BITProjectStatus, o client.Object) client.Object {
	rb := o.(*rbacv1.RoleBinding)

	rb.RoleRef = rbacv1.RoleRef{
		Name:     RoleBitAdditional,
		Kind:     "Role",
		APIGroup: "rbac.authorization.k8s.io",
	}
	addSubjects(rb, status.Access.Editors)
	return rb
}

func addSubjects(rb *rbacv1.RoleBinding, actors []v2.Actor) {
	rb.Subjects = nil
	for _, actor := range actors {
		s := rbacv1.Subject{
			Name:     actor.Name,
			Kind:     string(actor.Kind),
			APIGroup: "rbac.authorization.k8s.io",
		}
		if actor.Kind == v2.ActorTypeEmpty {
			s.Kind = string(v2.ActorTypeGroup)
		}
		if actor.Kind == v2.ActorTypeServiceAccount {
			s.APIGroup = ""
			s.Namespace = actor.Namespace
		}
		rb.Subjects = append(rb.Subjects, s)
	}
}
