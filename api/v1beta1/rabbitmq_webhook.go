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
var rabbitmqlog = logf.Log.WithName("rabbitmq-resource")

func (r *RabbitMQ) SetupWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr).
		For(r).
		Complete()
}

//+kubebuilder:webhook:path=/mutate-openstack-ospk8s-com-v1beta1-rabbitmq,mutating=true,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=rabbitmqs,verbs=create;update,versions=v1beta1,name=mrabbitmq.kb.io,admissionReviewVersions={v1,v1beta1}

var _ webhook.CustomDefaulter = &RabbitMQ{}

// Default implements webhook.CustomDefaulter so a webhook will be registered for the type
func (r *RabbitMQ) Default(ctx context.Context, obj runtime.Object) error {
	rb, ok := obj.(*RabbitMQ)
	if !ok {
		return nil
	}

	rabbitmqlog.Info("default", "name", rb.Name)

	rb.Spec.Image = imageDefault(rb.Spec.Image, DefaultRabbitMQImage)
	rb.Spec.Volume = volumeDefault(rb.Spec.Volume)
	rb.Spec.TLS = tlsServerDefault(rb.Spec.TLS, rb.Name)

	return nil
}

//+kubebuilder:webhook:path=/validate-openstack-ospk8s-com-v1beta1-rabbitmq,mutating=false,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=rabbitmqs,verbs=create;update,versions=v1beta1,name=vrabbitmq.kb.io,admissionReviewVersions={v1,v1beta1}

var _ webhook.CustomValidator = &RabbitMQ{}

// ValidateCreate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *RabbitMQ) ValidateCreate(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	rb, ok := obj.(*RabbitMQ)
	if ok {
		rabbitmqlog.Info("validate create", "name", rb.Name)
	}

	// TODO(user): add creation validation logic
	return nil, nil
}

// ValidateUpdate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *RabbitMQ) ValidateUpdate(ctx context.Context, oldObj, newObj runtime.Object) (admission.Warnings, error) {
	newRB, _ := newObj.(*RabbitMQ)
	if newRB != nil {
		rabbitmqlog.Info("validate update", "name", newRB.Name)
	}

	// TODO(user): add update validation logic
	return nil, nil
}

// ValidateDelete implements webhook.CustomValidator so a webhook will be registered for the type
func (r *RabbitMQ) ValidateDelete(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	rb, _ := obj.(*RabbitMQ)
	if rb != nil {
		rabbitmqlog.Info("validate delete", "name", rb.Name)
	}

	// TODO(user): add deletion validation logic
	return nil, nil
}
