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
var manilalog = logf.Log.WithName("manila-resource")

func (r *Manila) SetupWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr).
		For(r).
		Complete()
}

//+kubebuilder:webhook:path=/mutate-openstack-ospk8s-com-v1beta1-manila,mutating=true,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=manilas,verbs=create;update,versions=v1beta1,name=mmanila.kb.io,admissionReviewVersions={v1,v1beta1}

var _ webhook.CustomDefaulter = &Manila{}

// Default implements webhook.CustomDefaulter so a webhook will be registered for the type
func (r *Manila) Default(ctx context.Context, obj runtime.Object) error {
	m, ok := obj.(*Manila)
	if !ok {
		return nil
	}

	manilalog.Info("default", "name", m.Name)

	m.Spec.Broker = brokerDefault(m.Spec.Broker, m.Name, defaultVirtualHost)
	m.Spec.Cache = cacheDefault(m.Spec.Cache)
	m.Spec.Database = databaseDefault(m.Spec.Database, m.Name)

	m.Spec.API.Image = imageDefault(m.Spec.API.Image, DefaultManilaAPIImage)
	m.Spec.API.TLS = tlsServerDefault(m.Spec.API.TLS, m.Name, "api")

	m.Spec.Scheduler.Image = imageDefault(m.Spec.Scheduler.Image, DefaultManilaSchedulerImage)
	m.Spec.Share.Image = imageDefault(m.Spec.Share.Image, DefaultManilaShareImage)

	return nil
}

//+kubebuilder:webhook:path=/validate-openstack-ospk8s-com-v1beta1-manila,mutating=false,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=manilas,verbs=create;update,versions=v1beta1,name=vmanila.kb.io,admissionReviewVersions={v1,v1beta1}

var _ webhook.CustomValidator = &Manila{}

// ValidateCreate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *Manila) ValidateCreate(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	m, ok := obj.(*Manila)
	if ok {
		manilalog.Info("validate create", "name", m.Name)
	}

	// TODO(user): add creation validation logic
	return nil, nil
}

// ValidateUpdate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *Manila) ValidateUpdate(ctx context.Context, oldObj, newObj runtime.Object) (admission.Warnings, error) {
	newM, _ := newObj.(*Manila)
	if newM != nil {
		manilalog.Info("validate update", "name", newM.Name)
	}

	// TODO(user): add update validation logic
	return nil, nil
}

// ValidateDelete implements webhook.CustomValidator so a webhook will be registered for the type
func (r *Manila) ValidateDelete(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	m, _ := obj.(*Manila)
	if m != nil {
		manilalog.Info("validate delete", "name", m.Name)
	}

	// TODO(user): add deletion validation logic
	return nil, nil
}
