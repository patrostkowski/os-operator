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
var mariadblog = logf.Log.WithName("mariadb-resource")

func (r *MariaDB) SetupWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr).
		For(r).
		Complete()
}

//+kubebuilder:webhook:path=/mutate-openstack-ospk8s-com-v1beta1-mariadb,mutating=true,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=mariadbs,verbs=create;update,versions=v1beta1,name=mmariadb.kb.io,admissionReviewVersions={v1,v1beta1}

var _ webhook.CustomDefaulter = &MariaDB{}

// Default implements webhook.CustomDefaulter so a webhook will be registered for the type
func (r *MariaDB) Default(ctx context.Context, obj runtime.Object) error {
	m, ok := obj.(*MariaDB)
	if !ok {
		return nil
	}

	mariadblog.Info("default", "name", m.Name)

	m.Spec.Image = imageDefault(m.Spec.Image, DefaultMariaDBImage)
	m.Spec.Volume = volumeDefault(m.Spec.Volume)

	if promSpec := m.Spec.Prometheus; promSpec != nil {
		promSpec.Exporter.Image = imageDefault(promSpec.Exporter.Image, DefaultMariaDBExporterImage)
	}

	return nil
}

//+kubebuilder:webhook:path=/validate-openstack-ospk8s-com-v1beta1-mariadb,mutating=false,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=mariadbs,verbs=create;update,versions=v1beta1,name=vmariadb.kb.io,admissionReviewVersions={v1,v1beta1}

var _ webhook.CustomValidator = &MariaDB{}

// ValidateCreate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *MariaDB) ValidateCreate(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	m, ok := obj.(*MariaDB)
	if ok {
		mariadblog.Info("validate create", "name", m.Name)
	}

	// TODO(user): add creation validation logic
	return nil, nil
}

// ValidateUpdate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *MariaDB) ValidateUpdate(ctx context.Context, oldObj, newObj runtime.Object) (admission.Warnings, error) {
	newM, _ := newObj.(*MariaDB)
	if newM != nil {
		mariadblog.Info("validate update", "name", newM.Name)
	}

	// TODO(user): add update validation logic
	return nil, nil
}

// ValidateDelete implements webhook.CustomValidator so a webhook will be registered for the type
func (r *MariaDB) ValidateDelete(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	m, _ := obj.(*MariaDB)
	if m != nil {
		mariadblog.Info("validate delete", "name", m.Name)
	}

	// TODO(user): add deletion validation logic
	return nil, nil
}
