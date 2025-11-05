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
var neutronlog = logf.Log.WithName("neutron-resource")

func (r *Neutron) SetupWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr).
		For(r).
		Complete()
}

//+kubebuilder:webhook:path=/mutate-openstack-ospk8s-com-v1beta1-neutron,mutating=true,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=neutrons,verbs=create;update,versions=v1beta1,name=mneutron.kb.io,admissionReviewVersions={v1,v1beta1}

var _ webhook.CustomDefaulter = &Neutron{}

// Default implements webhook.CustomDefaulter so a webhook will be registered for the type
func (r *Neutron) Default(ctx context.Context, obj runtime.Object) error {
	n, ok := obj.(*Neutron)
	if !ok {
		return nil
	}

	neutronlog.Info("default", "name", n.Name)

	n.Spec.Broker = brokerDefault(n.Spec.Broker, n.Name, defaultVirtualHost)
	n.Spec.Cache = cacheDefault(n.Spec.Cache)
	n.Spec.Database = databaseDefault(n.Spec.Database, n.Name)

	n.Spec.MetadataAgent.Image = imageDefault(n.Spec.MetadataAgent.Image, DefaultNeutronMetadataAgentImage)

	n.Spec.Server.Image = imageDefault(n.Spec.Server.Image, DefaultNeutronServerImage)
	n.Spec.Server.TLS = tlsServerDefault(n.Spec.Server.TLS, n.Name, "server")
	n.Spec.Server.TLSProxy = tlsProxyDefault(n.Spec.Server.TLSProxy)

	n.Spec.Nova = neutronNovaDefault(n.Spec.Nova)

	if n.Spec.Placement.Secret == "" {
		n.Spec.Placement.Secret = "placement-keystone"
	}

	return nil
}

//+kubebuilder:webhook:path=/validate-openstack-ospk8s-com-v1beta1-neutron,mutating=false,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=neutrons,verbs=create;update,versions=v1beta1,name=vneutron.kb.io,admissionReviewVersions={v1,v1beta1}

var _ webhook.CustomValidator = &Neutron{}

// ValidateCreate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *Neutron) ValidateCreate(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	n, ok := obj.(*Neutron)
	if ok {
		neutronlog.Info("validate create", "name", n.Name)
	}

	// TODO(user): add create validation logic
	return nil, nil
}

// ValidateUpdate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *Neutron) ValidateUpdate(ctx context.Context, oldObj, newObj runtime.Object) (admission.Warnings, error) {
	newN, _ := newObj.(*Neutron)
	if newN != nil {
		neutronlog.Info("validate update", "name", newN.Name)
	}

	// TODO(user): add update validation logic
	return nil, nil
}

// ValidateDelete implements webhook.CustomValidator so a webhook will be registered for the type
func (r *Neutron) ValidateDelete(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	n, _ := obj.(*Neutron)
	if n != nil {
		neutronlog.Info("validate delete", "name", n.Name)
	}

	// TODO(user): add delete validation logic
	return nil, nil
}

func neutronNovaDefault(spec NeutronNovaSpec) NeutronNovaSpec {
	if spec.MetadataHost == "" {
		spec.MetadataHost = "nova-cell1-metadata"
	}
	if spec.MetadataProtocol == "" {
		spec.MetadataProtocol = "http"
	}

	if spec.Secret == "" {
		spec.Secret = "nova-keystone"
	}

	return spec
}
