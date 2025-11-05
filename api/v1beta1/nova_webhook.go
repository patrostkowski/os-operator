package v1beta1

import (
	"context"
	"fmt"

	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"
)

// log is for logging in this package.
var novalog = logf.Log.WithName("nova-resource")

func (r *Nova) SetupWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr).
		For(r).
		Complete()
}

//+kubebuilder:webhook:path=/mutate-openstack-ospk8s-com-v1beta1-nova,mutating=true,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=novas,verbs=create;update,versions=v1beta1,name=mnova.kb.io,admissionReviewVersions={v1,v1beta1}

var _ webhook.CustomDefaulter = &Nova{}

// Default implements webhook.CustomDefaulter so a webhook will be registered for the type
func (r *Nova) Default(ctx context.Context, obj runtime.Object) error {
	n, ok := obj.(*Nova)
	if !ok {
		return nil
	}

	novalog.Info("default", "name", n.Name)

	n.Spec.Broker = brokerDefault(n.Spec.Broker, n.Name, defaultVirtualHost)
	n.Spec.Cache = cacheDefault(n.Spec.Cache)
	n.Spec.APIDatabase = databaseDefault(n.Spec.APIDatabase, fmt.Sprintf("%s-api", n.Name))
	n.Spec.CellDatabase = databaseDefault(n.Spec.CellDatabase, fmt.Sprintf("%s-cell0", n.Name))

	n.Spec.API.Image = imageDefault(n.Spec.API.Image, DefaultNovaAPIImage)
	n.Spec.API.TLS = tlsServerDefault(n.Spec.API.TLS, n.Name, "api")

	n.Spec.Conductor.Image = imageDefault(n.Spec.Conductor.Image, DefaultNovaConductorImage)
	n.Spec.Scheduler.Image = imageDefault(n.Spec.Scheduler.Image, DefaultNovaSchedulerImage)

	if n.Spec.Neutron.Secret == "" {
		n.Spec.Neutron.Secret = "neutron-keystone"
	}

	if n.Spec.Placement.Secret == "" {
		n.Spec.Placement.Secret = "placement-keystone"
	}

	return nil
}

//+kubebuilder:webhook:path=/validate-openstack-ospk8s-com-v1beta1-nova,mutating=false,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=novas,verbs=create;update,versions=v1beta1,name=vnova.kb.io,admissionReviewVersions={v1,v1beta1}

var _ webhook.CustomValidator = &Nova{}

// ValidateCreate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *Nova) ValidateCreate(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	n, ok := obj.(*Nova)
	if ok {
		novalog.Info("validate create", "name", n.Name)
	}

	// TODO(user): add creation validation logic
	return nil, nil
}

// ValidateUpdate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *Nova) ValidateUpdate(ctx context.Context, oldObj, newObj runtime.Object) (admission.Warnings, error) {
	newN, _ := newObj.(*Nova)
	if newN != nil {
		novalog.Info("validate update", "name", newN.Name)
	}

	// TODO(user): add update validation logic
	return nil, nil
}

// ValidateDelete implements webhook.CustomValidator so a webhook will be registered for the type
func (r *Nova) ValidateDelete(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	n, _ := obj.(*Nova)
	if n != nil {
		novalog.Info("validate delete", "name", n.Name)
	}

	// TODO(user): add delete validation logic
	return nil, nil
}
