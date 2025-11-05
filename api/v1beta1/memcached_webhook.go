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
var memcachedlog = logf.Log.WithName("memcached-resource")

func (r *Memcached) SetupWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr).
		For(r).
		Complete()
}

//+kubebuilder:webhook:path=/mutate-openstack-ospk8s-com-v1beta1-memcached,mutating=true,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=memcacheds,verbs=create;update,versions=v1beta1,name=mmemcached.kb.io,admissionReviewVersions={v1,v1beta1}

var _ webhook.CustomDefaulter = &Memcached{}

// Default implements webhook.CustomDefaulter so a webhook will be registered for the type
func (r *Memcached) Default(ctx context.Context, obj runtime.Object) error {
	m, ok := obj.(*Memcached)
	if !ok {
		return nil
	}

	memcachedlog.Info("default", "name", m.Name)

	m.Spec.Image = imageDefault(m.Spec.Image, DefaultMemcachedImage)
	m.Spec.Volume = volumeDefault(m.Spec.Volume)

	if promSpec := m.Spec.Prometheus; promSpec != nil {
		promSpec.Exporter.Image = imageDefault(promSpec.Exporter.Image, DefaultMemcachedExporterImage)
	}

	return nil
}

//+kubebuilder:webhook:path=/validate-openstack-ospk8s-com-v1beta1-memcached,mutating=false,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=memcacheds,verbs=create;update,versions=v1beta1,name=vmemcached.kb.io,admissionReviewVersions={v1,v1beta1}

var _ webhook.CustomValidator = &Memcached{}

// ValidateCreate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *Memcached) ValidateCreate(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	m, ok := obj.(*Memcached)
	if ok {
		memcachedlog.Info("validate create", "name", m.Name)
	}

	// TODO(user): add create validation logic
	return nil, nil
}

// ValidateUpdate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *Memcached) ValidateUpdate(ctx context.Context, oldObj, newObj runtime.Object) (admission.Warnings, error) {
	newM, _ := newObj.(*Memcached)
	if newM != nil {
		memcachedlog.Info("validate update", "name", newM.Name)
	}

	// TODO(user): add update validation logic
	return nil, nil
}

// ValidateDelete implements webhook.CustomValidator so a webhook will be registered for the type
func (r *Memcached) ValidateDelete(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	m, _ := obj.(*Memcached)
	if m != nil {
		memcachedlog.Info("validate delete", "name", m.Name)
	}

	// TODO(user): add delete validation logic
	return nil, nil
}
