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
var rallylog = logf.Log.WithName("rally-resource")

func (r *Rally) SetupWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr).
		For(r).
		Complete()
}

//+kubebuilder:webhook:path=/mutate-openstack-ospk8s-com-v1beta1-rally,mutating=true,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=rallies,verbs=create;update,versions=v1beta1,name=mrally.kb.io,admissionReviewVersions={v1,v1beta1}

var _ webhook.CustomDefaulter = &Rally{}

// Default implements webhook.CustomDefaulter so a webhook will be registered for the type
func (r *Rally) Default(ctx context.Context, obj runtime.Object) error {
	rl, ok := obj.(*Rally)
	if !ok {
		return nil
	}

	rallylog.Info("default", "name", rl.Name)

	rl.Spec.Data = volumeDefault(rl.Spec.Data)
	rl.Spec.Database = databaseDefault(rl.Spec.Database, rl.Name)
	rl.Spec.DBSyncJob.Image = imageDefault(rl.Spec.DBSyncJob.Image, DefaultRallyImage)
	rl.Spec.Toolbox.Image = imageDefault(rl.Spec.Toolbox.Image, DefaultRallyImage)

	return nil
}

//+kubebuilder:webhook:path=/validate-openstack-ospk8s-com-v1beta1-rally,mutating=false,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=rallies,verbs=create;update,versions=v1beta1,name=vrally.kb.io,admissionReviewVersions={v1,v1beta1}

var _ webhook.CustomValidator = &Rally{}

// ValidateCreate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *Rally) ValidateCreate(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	rl, ok := obj.(*Rally)
	if ok {
		rallylog.Info("validate create", "name", rl.Name)
	}

	// TODO(user): add create validation logic
	return nil, nil
}

// ValidateUpdate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *Rally) ValidateUpdate(ctx context.Context, oldObj, newObj runtime.Object) (admission.Warnings, error) {
	newRL, _ := newObj.(*Rally)
	if newRL != nil {
		rallylog.Info("validate update", "name", newRL.Name)
	}

	// TODO(user): add update validation logic
	return nil, nil
}

// ValidateDelete implements webhook.CustomValidator so a webhook will be registered for the type
func (r *Rally) ValidateDelete(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	rl, _ := obj.(*Rally)
	if rl != nil {
		rallylog.Info("validate delete", "name", rl.Name)
	}

	// TODO(user): add delete validation logic
	return nil, nil
}
