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
var ovncontrolplanelog = logf.Log.WithName("ovncontrolplane-resource")

func (r *OVNControlPlane) SetupWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr).
		For(r).
		Complete()
}

//+kubebuilder:webhook:path=/mutate-openstack-ospk8s-com-v1beta1-ovncontrolplane,mutating=true,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=ovncontrolplanes,verbs=create;update,versions=v1beta1,name=movncontrolplane.kb.io,admissionReviewVersions={v1,v1beta1}

var _ webhook.CustomDefaulter = &OVNControlPlane{}

// Default implements webhook.CustomDefaulter so a webhook will be registered for the type
func (r *OVNControlPlane) Default(ctx context.Context, obj runtime.Object) error {
	cp, ok := obj.(*OVNControlPlane)
	if !ok {
		return nil
	}

	ovncontrolplanelog.Info("default", "name", cp.Name)

	cp.Spec.Controller.Image = imageDefault(cp.Spec.Controller.Image, DefaultOVNControllerImage)

	cp.Spec.Node.DB.Image = imageDefault(cp.Spec.Node.DB.Image, DefaultOVSDBImage)
	cp.Spec.Node.Switch.Image = imageDefault(cp.Spec.Node.Switch.Image, DefaultOVSSwitchImage)

	cp.Spec.Northd.Image = imageDefault(cp.Spec.Northd.Image, DefaultOVNNorthdImage)

	cp.Spec.OVSDBNorth.Image = imageDefault(cp.Spec.OVSDBNorth.Image, DefaultOVNOVSDBNorthImage)
	cp.Spec.OVSDBSouth.Image = imageDefault(cp.Spec.OVSDBSouth.Image, DefaultOVNOVSDBSouthImage)
	cp.Spec.OVSDBNorth.Volume = volumeDefault(cp.Spec.OVSDBNorth.Volume)
	cp.Spec.OVSDBSouth.Volume = volumeDefault(cp.Spec.OVSDBSouth.Volume)

	return nil
}

//+kubebuilder:webhook:path=/validate-openstack-ospk8s-com-v1beta1-ovncontrolplane,mutating=false,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=ovncontrolplanes,verbs=create;update,versions=v1beta1,name=vovncontrolplane.kb.io,admissionReviewVersions={v1,v1beta1}

var _ webhook.CustomValidator = &OVNControlPlane{}

// ValidateCreate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *OVNControlPlane) ValidateCreate(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	cp, ok := obj.(*OVNControlPlane)
	if ok {
		ovncontrolplanelog.Info("validate create", "name", cp.Name)
	}

	// TODO(user): add creation validation logic
	return nil, nil
}

// ValidateUpdate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *OVNControlPlane) ValidateUpdate(ctx context.Context, oldObj, newObj runtime.Object) (admission.Warnings, error) {
	newCP, _ := newObj.(*OVNControlPlane)
	if newCP != nil {
		ovncontrolplanelog.Info("validate update", "name", newCP.Name)
	}

	// TODO(user): add update validation logic
	return nil, nil
}

// ValidateDelete implements webhook.CustomValidator so a webhook will be registered for the type
func (r *OVNControlPlane) ValidateDelete(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	cp, _ := obj.(*OVNControlPlane)
	if cp != nil {
		ovncontrolplanelog.Info("validate delete", "name", cp.Name)
	}

	// TODO(user): add deletion validation logic
	return nil, nil
}
