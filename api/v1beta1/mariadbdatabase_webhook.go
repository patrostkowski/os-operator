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
var mariadbdatabaselog = logf.Log.WithName("mariadbdatabase-resource")

// SetupWebhookWithManager will setup the manager to manage the webhooks
func (r *MariaDBDatabase) SetupWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr).
		For(r).
		Complete()
}

//+kubebuilder:webhook:path=/mutate-openstack-ospk8s-com-v1beta1-mariadbdatabase,mutating=true,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=mariadbdatabases,verbs=create;update,versions=v1beta1,name=mmariadbdatabase.kb.io,admissionReviewVersions=v1

var _ webhook.CustomDefaulter = &MariaDBDatabase{}

// Default implements webhook.CustomDefaulter so a webhook will be registered for the type
func (r *MariaDBDatabase) Default(ctx context.Context, obj runtime.Object) error {
	db, ok := obj.(*MariaDBDatabase)
	if !ok {
		return nil
	}

	mariadbdatabaselog.Info("default", "name", db.Name)

	db.Spec.SetupJob.Image = imageDefault(db.Spec.SetupJob.Image, DefaultMariaDBImage)

	return nil
}

//+kubebuilder:webhook:path=/validate-openstack-ospk8s-com-v1beta1-mariadbdatabase,mutating=false,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=mariadbdatabases,verbs=create;update,versions=v1beta1,name=vmariadbdatabase.kb.io,admissionReviewVersions=v1

var _ webhook.CustomValidator = &MariaDBDatabase{}

// ValidateCreate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *MariaDBDatabase) ValidateCreate(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	db, ok := obj.(*MariaDBDatabase)
	if ok {
		mariadbdatabaselog.Info("validate create", "name", db.Name)
	}

	// TODO(user): add create validation logic
	return nil, nil
}

// ValidateUpdate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *MariaDBDatabase) ValidateUpdate(ctx context.Context, oldObj, newObj runtime.Object) (admission.Warnings, error) {
	newDB, _ := newObj.(*MariaDBDatabase)
	if newDB != nil {
		mariadbdatabaselog.Info("validate update", "name", newDB.Name)
	}

	// TODO(user): add update validation logic
	return nil, nil
}

// ValidateDelete implements webhook.CustomValidator so a webhook will be registered for the type
func (r *MariaDBDatabase) ValidateDelete(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	db, _ := obj.(*MariaDBDatabase)
	if db != nil {
		mariadbdatabaselog.Info("validate delete", "name", db.Name)
	}

	// TODO(user): add delete validation logic
	return nil, nil
}
