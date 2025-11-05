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
var heatlog = logf.Log.WithName("heat-resource")

func (r *Heat) SetupWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr).
		For(r).
		Complete()
}

//+kubebuilder:webhook:path=/mutate-openstack-ospk8s-com-v1beta1-heat,mutating=true,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=heats,verbs=create;update,versions=v1beta1,name=mheat.kb.io,admissionReviewVersions={v1,v1beta1}

var _ webhook.CustomDefaulter = &Heat{}

// Default implements webhook.CustomDefaulter so a webhook will be registered for the type
func (r *Heat) Default(ctx context.Context, obj runtime.Object) error {
	h, ok := obj.(*Heat)
	if !ok {
		return nil
	}

	heatlog.Info("default", "name", h.Name)

	h.Spec.Broker = brokerDefault(h.Spec.Broker, h.Name, defaultVirtualHost)
	h.Spec.Cache = cacheDefault(h.Spec.Cache)
	h.Spec.Database = databaseDefault(h.Spec.Database, h.Name)

	h.Spec.API.Image = imageDefault(h.Spec.API.Image, DefaultHeatAPIImage)
	h.Spec.API.TLS = tlsServerDefault(h.Spec.API.TLS, h.Name, "api")

	h.Spec.CFN.Image = imageDefault(h.Spec.CFN.Image, DefaultHeatCFNImage)
	h.Spec.CFN.TLS = tlsServerDefault(h.Spec.CFN.TLS, h.Name, "cfn")

	h.Spec.Engine.Image = imageDefault(h.Spec.Engine.Image, DefaultHeatEngineImage)

	return nil
}

//+kubebuilder:webhook:path=/validate-openstack-ospk8s-com-v1beta1-heat,mutating=false,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=heats,verbs=create;update,versions=v1beta1,name=vheat.kb.io,admissionReviewVersions={v1,v1beta1}

var _ webhook.CustomValidator = &Heat{}

// ValidateCreate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *Heat) ValidateCreate(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	h, ok := obj.(*Heat)
	if ok {
		heatlog.Info("validate create", "name", h.Name)
	}

	// TODO(user): fill in your validation logic upon object creation.
	return nil, nil
}

// ValidateUpdate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *Heat) ValidateUpdate(ctx context.Context, oldObj, newObj runtime.Object) (admission.Warnings, error) {
	newH, _ := newObj.(*Heat)
	if newH != nil {
		heatlog.Info("validate update", "name", newH.Name)
	}

	// TODO(user): fill in your validation logic upon object update.
	return nil, nil
}

// ValidateDelete implements webhook.CustomValidator so a webhook will be registered for the type
func (r *Heat) ValidateDelete(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	h, _ := obj.(*Heat)
	if h != nil {
		heatlog.Info("validate delete", "name", h.Name)
	}

	// TODO(user): fill in your validation logic upon object deletion.
	return nil, nil
}
