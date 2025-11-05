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
var novacomputesetlog = logf.Log.WithName("novacomputeset-resource")

func (r *NovaComputeSet) SetupWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr).
		For(r).
		Complete()
}

//+kubebuilder:webhook:path=/mutate-openstack-ospk8s-com-v1beta1-novacomputeset,mutating=true,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=novacomputesets,verbs=create;update,versions=v1beta1,name=mnovacomputeset.kb.io,admissionReviewVersions={v1,v1beta1}

var _ webhook.CustomDefaulter = &NovaComputeSet{}

// Default implements webhook.CustomDefaulter so a webhook will be registered for the type
func (r *NovaComputeSet) Default(ctx context.Context, obj runtime.Object) error {
	ncs, ok := obj.(*NovaComputeSet)
	if !ok {
		return nil
	}

	novacomputesetlog.Info("default", "name", ncs.Name)

	if ncs.Spec.Cell == "" {
		ncs.Spec.Cell = "cell1"
	}

	ncs.Spec.Image = imageDefault(ncs.Spec.Image, DefaultNovaComputeImage)
	ncs.Spec.Libvirtd.Image = imageDefault(ncs.Spec.Libvirtd.Image, DefaultNovaLibvirtdImage)
	ncs.Spec.SSH.Image = imageDefault(ncs.Spec.SSH.Image, DefaultNovaComputeSSHImage)

	return nil
}

//+kubebuilder:webhook:path=/validate-openstack-ospk8s-com-v1beta1-novacomputeset,mutating=false,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=novacomputesets,verbs=create;update,versions=v1beta1,name=vnovacomputeset.kb.io,admissionReviewVersions={v1,v1beta1}

var _ webhook.CustomValidator = &NovaComputeSet{}

// ValidateCreate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *NovaComputeSet) ValidateCreate(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	ncs, ok := obj.(*NovaComputeSet)
	if ok {
		novacomputesetlog.Info("validate create", "name", ncs.Name)
	}

	// TODO(user): add create validation logic
	return nil, nil
}

// ValidateUpdate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *NovaComputeSet) ValidateUpdate(ctx context.Context, oldObj, newObj runtime.Object) (admission.Warnings, error) {
	newNCS, _ := newObj.(*NovaComputeSet)
	if newNCS != nil {
		novacomputesetlog.Info("validate update", "name", newNCS.Name)
	}

	// TODO(user): add update validation logic
	return nil, nil
}

// ValidateDelete implements webhook.CustomValidator so a webhook will be registered for the type
func (r *NovaComputeSet) ValidateDelete(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	ncs, _ := obj.(*NovaComputeSet)
	if ncs != nil {
		novacomputesetlog.Info("validate delete", "name", ncs.Name)
	}

	// TODO(user): add delete validation logic
	return nil, nil
}
