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
var placementlog = logf.Log.WithName("placement-resource")

func (r *Placement) SetupWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr).
		For(r).
		Complete()
}

//+kubebuilder:webhook:path=/mutate-openstack-ospk8s-com-v1beta1-placement,mutating=true,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=placements,verbs=create;update,versions=v1beta1,name=mplacement.kb.io,admissionReviewVersions={v1,v1beta1}

var _ webhook.CustomDefaulter = &Placement{}

// Default implements webhook.CustomDefaulter so a webhook will be registered for the type
func (r *Placement) Default(ctx context.Context, obj runtime.Object) error {
	p, ok := obj.(*Placement)
	if !ok {
		return nil
	}

	placementlog.Info("default", "name", p.Name)

	p.Spec.Cache = cacheDefault(p.Spec.Cache)
	p.Spec.Database = databaseDefault(p.Spec.Database, p.Name)

	p.Spec.API.Image = imageDefault(p.Spec.API.Image, DefaultPlacementAPIImage)
	p.Spec.API.TLS = tlsServerDefault(p.Spec.API.TLS, p.Name, "api")

	return nil
}

//+kubebuilder:webhook:path=/validate-openstack-ospk8s-com-v1beta1-placement,mutating=false,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=placements,verbs=create;update,versions=v1beta1,name=vplacement.kb.io,admissionReviewVersions={v1,v1beta1}

var _ webhook.CustomValidator = &Placement{}

// ValidateCreate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *Placement) ValidateCreate(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	p, ok := obj.(*Placement)
	if ok {
		placementlog.Info("validate create", "name", p.Name)
	}

	// TODO(user): add create validation logic
	return nil, nil
}

// ValidateUpdate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *Placement) ValidateUpdate(ctx context.Context, oldObj, newObj runtime.Object) (admission.Warnings, error) {
	newP, _ := newObj.(*Placement)
	if newP != nil {
		placementlog.Info("validate update", "name", newP.Name)
	}

	// TODO(user): add update validation logic
	return nil, nil
}

// ValidateDelete implements webhook.CustomValidator so a webhook will be registered for the type
func (r *Placement) ValidateDelete(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	p, _ := obj.(*Placement)
	if p != nil {
		placementlog.Info("validate delete", "name", p.Name)
	}

	// TODO(user): add delete validation logic
	return nil, nil
}
