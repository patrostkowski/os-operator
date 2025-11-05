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
var rabbitmquserlog = logf.Log.WithName("rabbitmquser-resource")

// SetupWebhookWithManager will setup the manager to manage the webhooks
func (r *RabbitMQUser) SetupWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr).
		For(r).
		Complete()
}

//+kubebuilder:webhook:path=/mutate-openstack-ospk8s-com-v1beta1-rabbitmquser,mutating=true,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=rabbitmqusers,verbs=create;update,versions=v1beta1,name=mrabbitmquser.kb.io,admissionReviewVersions=v1

var _ webhook.CustomDefaulter = &RabbitMQUser{}

// Default implements webhook.CustomDefaulter so a webhook will be registered for the type
func (r *RabbitMQUser) Default(ctx context.Context, obj runtime.Object) error {
	u, ok := obj.(*RabbitMQUser)
	if !ok {
		return nil
	}

	rabbitmquserlog.Info("default", "name", u.Name)

	u.Spec.SetupJob.Image = imageDefault(u.Spec.SetupJob.Image, DefaultRabbitMQManagementImage)

	return nil
}

//+kubebuilder:webhook:path=/validate-openstack-ospk8s-com-v1beta1-rabbitmquser,mutating=false,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=rabbitmqusers,verbs=create;update,versions=v1beta1,name=vrabbitmquser.kb.io,admissionReviewVersions=v1

var _ webhook.CustomValidator = &RabbitMQUser{}

// ValidateCreate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *RabbitMQUser) ValidateCreate(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	u, ok := obj.(*RabbitMQUser)
	if ok {
		rabbitmquserlog.Info("validate create", "name", u.Name)
	}

	// add creation validation here if needed
	return nil, nil
}

// ValidateUpdate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *RabbitMQUser) ValidateUpdate(ctx context.Context, oldObj, newObj runtime.Object) (admission.Warnings, error) {
	newU, _ := newObj.(*RabbitMQUser)
	if newU != nil {
		rabbitmquserlog.Info("validate update", "name", newU.Name)
	}

	// add update validation here if needed
	return nil, nil
}

// ValidateDelete implements webhook.CustomValidator so a webhook will be registered for the type
func (r *RabbitMQUser) ValidateDelete(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	u, _ := obj.(*RabbitMQUser)
	if u != nil {
		rabbitmquserlog.Info("validate delete", "name", u.Name)
	}

	// add delete validation here if needed
	return nil, nil
}
