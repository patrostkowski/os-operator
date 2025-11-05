package v1beta1

import (
	"context"

	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"
)

// log is for logging in this package.
var keystonelog = logf.Log.WithName("keystone-resource")

func (r *Keystone) SetupWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr).
		For(r).
		Complete()
}

//+kubebuilder:webhook:path=/mutate-openstack-ospk8s-com-v1beta1-keystone,mutating=true,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=keystones,verbs=create;update,versions=v1beta1,name=mkeystone.kb.io,admissionReviewVersions={v1,v1beta1}

var _ webhook.CustomDefaulter = &Keystone{}

// Default implements webhook.CustomDefaulter so a webhook will be registered for the type
func (r *Keystone) Default(ctx context.Context, obj runtime.Object) error {
	k, ok := obj.(*Keystone)
	if !ok {
		return nil
	}

	keystonelog.Info("default", "name", k.Name)

	k.Spec.Broker = brokerDefault(k.Spec.Broker, k.Name, defaultVirtualHost)
	k.Spec.Cache = cacheDefault(k.Spec.Cache)
	k.Spec.Database = databaseDefault(k.Spec.Database, k.Name)

	k.Spec.API.Image = imageDefault(k.Spec.API.Image, DefaultKeystoneAPIImage)
	k.Spec.API.TLS = tlsServerDefault(k.Spec.API.TLS, k.Name, "api")

	if k.Spec.OIDC.Enabled {
		if len(k.Spec.OIDC.Scopes) == 0 {
			k.Spec.OIDC.Scopes = []string{"openid", "email", "profile"}
		}
		if k.Spec.OIDC.Secret == "" {
			k.Spec.OIDC.Secret = "keystone-oidc"
		}
	}

	return nil
}

//+kubebuilder:webhook:path=/validate-openstack-ospk8s-com-v1beta1-keystone,mutating=false,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=keystones,verbs=create;update,versions=v1beta1,name=vkeystone.kb.io,admissionReviewVersions={v1,v1beta1}

var _ webhook.CustomValidator = &Keystone{}

// ValidateCreate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *Keystone) ValidateCreate(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	k, ok := obj.(*Keystone)
	if ok {
		keystonelog.Info("validate create", "name", k.Name)
	}

	// TODO(user): add create validation logic
	return nil, nil
}

// ValidateUpdate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *Keystone) ValidateUpdate(ctx context.Context, oldObj, newObj runtime.Object) (admission.Warnings, error) {
	newK, _ := newObj.(*Keystone)
	if newK != nil {
		keystonelog.Info("validate update", "name", newK.Name)
	}

	// TODO(user): add update validation logic
	return nil, nil
}

// ValidateDelete implements webhook.CustomValidator so a webhook will be registered for the type
func (r *Keystone) ValidateDelete(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	k, _ := obj.(*Keystone)
	if k != nil {
		keystonelog.Info("validate delete", "name", k.Name)
	}

	// TODO(user): add delete validation logic
	return nil, nil
}
