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
var glancelog = logf.Log.WithName("glance-resource")

func (r *Glance) SetupWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr).
		For(r).
		Complete()
}

//+kubebuilder:webhook:path=/mutate-openstack-ospk8s-com-v1beta1-glance,mutating=true,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=glances,verbs=create;update,versions=v1beta1,name=mglance.kb.io,admissionReviewVersions={v1,v1beta1}

var _ webhook.CustomDefaulter = &Glance{}

// Default implements webhook.CustomDefaulter so a webhook will be registered for the type
func (r *Glance) Default(ctx context.Context, obj runtime.Object) error {
	g, ok := obj.(*Glance)
	if !ok {
		return nil
	}

	glancelog.Info("default", "name", g.Name)

	g.Spec.Cache = cacheDefault(g.Spec.Cache)
	g.Spec.Database = databaseDefault(g.Spec.Database, g.Name)

	g.Spec.API.Image = imageDefault(g.Spec.API.Image, DefaultGlanceAPIImage)
	g.Spec.API.TLS = tlsServerDefault(g.Spec.API.TLS, g.Name, "api")
	g.Spec.API.TLSProxy = tlsProxyDefault(g.Spec.API.TLSProxy)

	if g.Spec.Backends == nil {
		g.Spec.Backends = []GlanceBackendSpec{
			{
				Name: "ssd",
				PVC: &VolumeSpec{
					Capacity: "50Gi",
				},
			},
		}
	}

	for i, backend := range g.Spec.Backends {
		if backend.PVC != nil {
			pvc := volumeDefault(*backend.PVC)
			backend.PVC = &pvc
		}
		g.Spec.Backends[i] = backend
	}

	return nil
}

//+kubebuilder:webhook:path=/validate-openstack-ospk8s-com-v1beta1-glance,mutating=false,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=glances,verbs=create;update,versions=v1beta1,name=vglance.kb.io,admissionReviewVersions={v1,v1beta1}

var _ webhook.CustomValidator = &Glance{}

// ValidateCreate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *Glance) ValidateCreate(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	g, ok := obj.(*Glance)
	if ok {
		glancelog.Info("validate create", "name", g.Name)
	}

	// TODO(user): fill in your validation logic upon object creation.
	return nil, nil
}

// ValidateUpdate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *Glance) ValidateUpdate(ctx context.Context, oldObj, newObj runtime.Object) (admission.Warnings, error) {
	newG, _ := newObj.(*Glance)
	if newG != nil {
		glancelog.Info("validate update", "name", newG.Name)
	}

	// TODO(user): fill in your validation logic upon object update.
	return nil, nil
}

// ValidateDelete implements webhook.CustomValidator so a webhook will be registered for the type
func (r *Glance) ValidateDelete(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	g, _ := obj.(*Glance)
	if g != nil {
		glancelog.Info("validate delete", "name", g.Name)
	}

	// TODO(user): fill in your validation logic upon object deletion.
	return nil, nil
}
