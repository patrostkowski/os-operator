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
var rallytasklog = logf.Log.WithName("rallytask-resource")

func (r *RallyTask) SetupWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr).
		For(r).
		Complete()
}

//+kubebuilder:webhook:path=/mutate-openstack-ospk8s-com-v1beta1-rallytask,mutating=true,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=rallytasks,verbs=create;update,versions=v1beta1,name=mrallytask.kb.io,admissionReviewVersions={v1,v1beta1}

var _ webhook.CustomDefaulter = &RallyTask{}

// Default implements webhook.CustomDefaulter so a webhook will be registered for the type
func (r *RallyTask) Default(ctx context.Context, obj runtime.Object) error {
	rt, ok := obj.(*RallyTask)
	if !ok {
		return nil
	}

	rallytasklog.Info("default", "name", rt.Name)

	rt.Spec.Image = imageDefault(rt.Spec.Image, DefaultRallyImage)

	return nil
}

//+kubebuilder:webhook:path=/validate-openstack-ospk8s-com-v1beta1-rallytask,mutating=false,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=rallytasks,verbs=create;update,versions=v1beta1,name=vrallytask.kb.io,admissionReviewVersions={v1,v1beta1}

var _ webhook.CustomValidator = &RallyTask{}

// ValidateCreate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *RallyTask) ValidateCreate(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	rt, ok := obj.(*RallyTask)
	if ok {
		rallytasklog.Info("validate create", "name", rt.Name)
	}

	// TODO(user): add creation validation logic
	return nil, nil
}

// ValidateUpdate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *RallyTask) ValidateUpdate(ctx context.Context, oldObj, newObj runtime.Object) (admission.Warnings, error) {
	newRT, _ := newObj.(*RallyTask)
	if newRT != nil {
		rallytasklog.Info("validate update", "name", newRT.Name)
	}

	// TODO(user): add update validation logic
	return nil, nil
}

// ValidateDelete implements webhook.CustomValidator so a webhook will be registered for the type
func (r *RallyTask) ValidateDelete(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	rt, _ := obj.(*RallyTask)
	if rt != nil {
		rallytasklog.Info("validate delete", "name", rt.Name)
	}

	// TODO(user): add delete validation logic
	return nil, nil
}
