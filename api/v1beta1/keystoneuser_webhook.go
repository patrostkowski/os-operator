package v1beta1

import (
	"context"

	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"
)

var keystoneuserlog = logf.Log.WithName("keystoneuser-resource")

func (r *KeystoneUser) SetupWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr).
		For(r).
		Complete()
}

//+kubebuilder:webhook:path=/mutate-openstack-ospk8s-com-v1beta1-keystoneuser,mutating=true,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=keystoneusers,verbs=create;update,versions=v1beta1,name=mkeystoneuser.kb.io,admissionReviewVersions={v1,v1beta1}

var _ webhook.CustomDefaulter = &KeystoneUser{}

// Default implements webhook.CustomDefaulter so a webhook will be registered for the type
func (r *KeystoneUser) Default(ctx context.Context, obj runtime.Object) error {
	ku, ok := obj.(*KeystoneUser)
	if !ok {
		return nil
	}

	keystoneuserlog.Info("default", "name", ku.Name)

	if ku.Spec.Domain == "" {
		ku.Spec.Domain = "Default"
	}

	if ku.Spec.ProjectDomain == "" {
		ku.Spec.ProjectDomain = "Default"
	}

	if len(ku.Spec.Roles) == 0 {
		ku.Spec.Roles = []string{"admin"}
	}

	return nil
}

//+kubebuilder:webhook:path=/validate-openstack-ospk8s-com-v1beta1-keystoneuser,mutating=false,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=keystoneusers,verbs=create;update,versions=v1beta1,name=vkeystoneuser.kb.io,admissionReviewVersions={v1,v1beta1}

var _ webhook.CustomValidator = &KeystoneUser{}

// ValidateCreate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *KeystoneUser) ValidateCreate(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	ku, ok := obj.(*KeystoneUser)
	if ok {
		keystoneuserlog.Info("validate create", "name", ku.Name)
	}

	// TODO(user): add create validation logic
	return nil, nil
}

// ValidateUpdate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *KeystoneUser) ValidateUpdate(ctx context.Context, oldObj, newObj runtime.Object) (admission.Warnings, error) {
	newKU, _ := newObj.(*KeystoneUser)
	if newKU != nil {
		keystoneuserlog.Info("validate update", "name", newKU.Name)
	}

	// TODO(user): add update validation logic
	return nil, nil
}

// ValidateDelete implements webhook.CustomValidator so a webhook will be registered for the type
func (r *KeystoneUser) ValidateDelete(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	ku, _ := obj.(*KeystoneUser)
	if ku != nil {
		keystoneuserlog.Info("validate delete", "name", ku.Name)
	}

	// TODO(user): add delete validation logic
	return nil, nil
}
