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
var magnumlog = logf.Log.WithName("magnum-resource")

func (r *Magnum) SetupWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr).
		For(r).
		Complete()
}

//+kubebuilder:webhook:path=/mutate-openstack-ospk8s-com-v1beta1-magnum,mutating=true,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=magnums,verbs=create;update,versions=v1beta1,name=mmagnum.kb.io,admissionReviewVersions={v1,v1beta1}

var _ webhook.CustomDefaulter = &Magnum{}

// Default implements webhook.CustomDefaulter so a webhook will be registered for the type
func (r *Magnum) Default(ctx context.Context, obj runtime.Object) error {
	m, ok := obj.(*Magnum)
	if !ok {
		return nil
	}

	magnumlog.Info("default", "name", m.Name)

	m.Spec.Broker = brokerDefault(m.Spec.Broker, m.Name, defaultVirtualHost)
	m.Spec.Cache = cacheDefault(m.Spec.Cache)
	m.Spec.Database = databaseDefault(m.Spec.Database, m.Name)

	m.Spec.API.Image = imageDefault(m.Spec.API.Image, DefaultMagnumAPIImage)
	m.Spec.API.TLS = tlsServerDefault(m.Spec.API.TLS, m.Name, "api")

	m.Spec.Conductor.Image = imageDefault(m.Spec.Conductor.Image, DefaultMagnumConductorImage)

	return nil
}

//+kubebuilder:webhook:path=/validate-openstack-ospk8s-com-v1beta1-magnum,mutating=false,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=magnums,verbs=create;update,versions=v1beta1,name=vmagnum.kb.io,admissionReviewVersions={v1,v1beta1}

var _ webhook.CustomValidator = &Magnum{}

// ValidateCreate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *Magnum) ValidateCreate(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	m, ok := obj.(*Magnum)
	if ok {
		magnumlog.Info("validate create", "name", m.Name)
	}

	// TODO(user): add creation validation logic
	return nil, nil
}

// ValidateUpdate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *Magnum) ValidateUpdate(ctx context.Context, oldObj, newObj runtime.Object) (admission.Warnings, error) {
	newM, _ := newObj.(*Magnum)
	if newM != nil {
		magnumlog.Info("validate update", "name", newM.Name)
	}

	// TODO(user): add update validation logic
	return nil, nil
}

// ValidateDelete implements webhook.CustomValidator so a webhook will be registered for the type
func (r *Magnum) ValidateDelete(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	m, _ := obj.(*Magnum)
	if m != nil {
		magnumlog.Info("validate delete", "name", m.Name)
	}

	// TODO(user): add deletion validation logic
	return nil, nil
}
