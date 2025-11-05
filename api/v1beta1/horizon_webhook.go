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
var horizonlog = logf.Log.WithName("horizon-resource")

func (r *Horizon) SetupWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr).
		For(r).
		Complete()
}

//+kubebuilder:webhook:path=/mutate-openstack-ospk8s-com-v1beta1-horizon,mutating=true,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=horizons,verbs=create;update,versions=v1beta1,name=mhorizon.kb.io,admissionReviewVersions={v1,v1beta1}

var _ webhook.CustomDefaulter = &Horizon{}

// Default implements webhook.CustomDefaulter so a webhook will be registered for the type
func (r *Horizon) Default(ctx context.Context, obj runtime.Object) error {
	h, ok := obj.(*Horizon)
	if !ok {
		return nil
	}

	horizonlog.Info("default", "name", h.Name)

	h.Spec.Cache = cacheDefault(h.Spec.Cache)

	h.Spec.Server.Image = imageDefault(h.Spec.Image, DefaultHorizonServerImage)
	h.Spec.Server.TLS = tlsServerDefault(h.Spec.Server.TLS, h.Name, "server")

	return nil
}

//+kubebuilder:webhook:path=/validate-openstack-ospk8s-com-v1beta1-horizon,mutating=false,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=horizons,verbs=create;update,versions=v1beta1,name=vhorizon.kb.io,admissionReviewVersions={v1,v1beta1}

var _ webhook.CustomValidator = &Horizon{}

// ValidateCreate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *Horizon) ValidateCreate(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	h, ok := obj.(*Horizon)
	if ok {
		horizonlog.Info("validate create", "name", h.Name)
	}

	// TODO(user): add create validation logic
	return nil, nil
}

// ValidateUpdate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *Horizon) ValidateUpdate(ctx context.Context, oldObj, newObj runtime.Object) (admission.Warnings, error) {
	newH, _ := newObj.(*Horizon)
	if newH != nil {
		horizonlog.Info("validate update", "name", newH.Name)
	}

	// TODO(user): add update validation logic
	return nil, nil
}

// ValidateDelete implements webhook.CustomValidator so a webhook will be registered for the type
func (r *Horizon) ValidateDelete(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	h, _ := obj.(*Horizon)
	if h != nil {
		horizonlog.Info("validate delete", "name", h.Name)
	}

	// TODO(user): add delete validation logic
	return nil, nil
}
