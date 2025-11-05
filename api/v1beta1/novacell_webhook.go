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
var novacelllog = logf.Log.WithName("novacell-resource")

func (r *NovaCell) SetupWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr).
		For(r).
		Complete()
}

//+kubebuilder:webhook:path=/mutate-openstack-ospk8s-com-v1beta1-novacell,mutating=true,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=novacells,verbs=create;update,versions=v1beta1,name=mnovacell.kb.io,admissionReviewVersions={v1,v1beta1}

var _ webhook.CustomDefaulter = &NovaCell{}

// Default implements webhook.CustomDefaulter so a webhook will be registered for the type
func (r *NovaCell) Default(ctx context.Context, obj runtime.Object) error {
	nc, ok := obj.(*NovaCell)
	if !ok {
		return nil
	}

	novacelllog.Info("default", "name", nc.Name)

	nc.Spec.Broker = brokerDefault(nc.Spec.Broker, nc.Name, nc.Name)
	nc.Spec.Database = databaseDefault(nc.Spec.Database, nc.Name)

	nc.Spec.Metadata.Image = imageDefault(nc.Spec.Metadata.Image, DefaultNovaAPIImage)
	nc.Spec.Metadata.TLS = tlsServerDefault(nc.Spec.Metadata.TLS, nc.Name, "metadata")

	nc.Spec.Conductor.Image = imageDefault(nc.Spec.Conductor.Image, DefaultNovaConductorImage)

	nc.Spec.NoVNCProxy.Image = imageDefault(nc.Spec.NoVNCProxy.Image, DefaultNovaNoVNCProxyImage)
	nc.Spec.NoVNCProxy.TLS = tlsServerDefault(nc.Spec.NoVNCProxy.TLS, nc.Name, "novncproxy")

	if nc.Spec.Compute == nil {
		nc.Spec.Compute = map[string]NovaComputeSetSpec{
			"default": {},
		}
	}

	return nil
}

//+kubebuilder:webhook:path=/validate-openstack-ospk8s-com-v1beta1-novacell,mutating=false,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=novacells,verbs=create;update,versions=v1beta1,name=vnovacell.kb.io,admissionReviewVersions={v1,v1beta1}

var _ webhook.CustomValidator = &NovaCell{}

// ValidateCreate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *NovaCell) ValidateCreate(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	nc, ok := obj.(*NovaCell)
	if ok {
		novacelllog.Info("validate create", "name", nc.Name)
	}

	// TODO(user): add create validation logic
	return nil, nil
}

// ValidateUpdate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *NovaCell) ValidateUpdate(ctx context.Context, oldObj, newObj runtime.Object) (admission.Warnings, error) {
	newNC, _ := newObj.(*NovaCell)
	if newNC != nil {
		novacelllog.Info("validate update", "name", newNC.Name)
	}

	// TODO(user): add update validation logic
	return nil, nil
}

// ValidateDelete implements webhook.CustomValidator so a webhook will be registered for the type
func (r *NovaCell) ValidateDelete(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	nc, _ := obj.(*NovaCell)
	if nc != nil {
		novacelllog.Info("validate delete", "name", nc.Name)
	}

	// TODO(user): add delete validation logic
	return nil, nil
}
