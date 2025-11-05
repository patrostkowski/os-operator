package v1beta1

import (
	"context"
	"errors"

	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"
)

var octavialog = logf.Log.WithName("octavia-resource")

const (
	DefaultAmphoraImageURL = "https://tarballs.opendev.org/openstack/octavia/test-images/test-only-amphora-x64-haproxy-ubuntu-jammy.qcow2"
)

func (r *Octavia) SetupWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr).
		For(r).
		Complete()
}

//+kubebuilder:webhook:path=/mutate-openstack-ospk8s-com-v1beta1-octavia,mutating=true,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=octavias,verbs=create;update,versions=v1beta1,name=moctavia.kb.io,admissionReviewVersions={v1,v1beta1}

var _ webhook.CustomDefaulter = &Octavia{}

// Default implements webhook.CustomDefaulter so a webhook will be registered for the type
func (r *Octavia) Default(ctx context.Context, obj runtime.Object) error {
	o, ok := obj.(*Octavia)
	if !ok {
		return nil
	}

	octavialog.Info("default", "name", o.Name)

	o.Spec.Broker = brokerDefault(o.Spec.Broker, o.Name, defaultVirtualHost)
	o.Spec.Cache = cacheDefault(o.Spec.Cache)
	o.Spec.Database = databaseDefault(o.Spec.Database, o.Name)

	o.Spec.API.Image = imageDefault(o.Spec.API.Image, DefaultOctaviaAPIImage)
	o.Spec.API.TLS = tlsServerDefault(o.Spec.API.TLS, o.Name, "api")

	o.Spec.DriverAgent.Image = imageDefault(o.Spec.DriverAgent.Image, DefaultOctaviaDriverAgentImage)

	o.Spec.HealthManager.Image = imageDefault(o.Spec.HealthManager.Image, DefaultOctaviaHealthManagerImage)
	o.Spec.HealthManager.InitDHCPImage = imageDefault(o.Spec.HealthManager.InitDHCPImage, DefaultOctaviaHealthManagerInitDHCPImage)
	o.Spec.HealthManager.InitOVSImage = imageDefault(o.Spec.HealthManager.InitOVSImage, DefaultOVSSwitchImage)

	o.Spec.Housekeeping.Image = imageDefault(o.Spec.Housekeeping.Image, DefaultOctaviaHousekeepingImage)

	o.Spec.Worker.Image = imageDefault(o.Spec.Worker.Image, DefaultOctaviaWorkerImage)

	if o.Spec.Amphora.Enabled {
		if o.Spec.Amphora.ImageURL == "" {
			o.Spec.Amphora.ImageURL = DefaultAmphoraImageURL
		}
		if o.Spec.Amphora.ManagementCIDR == "" {
			o.Spec.Amphora.ManagementCIDR = "172.28.0.0/24"
		}
	}

	o.Spec.API.NodeSelector = nodeSelectorDefault(o.Spec.API.NodeSelector, o.Spec.NodeSelector)
	o.Spec.DriverAgent.NodeSelector = nodeSelectorDefault(o.Spec.DriverAgent.NodeSelector, o.Spec.NodeSelector)
	o.Spec.HealthManager.NodeSelector = nodeSelectorDefault(o.Spec.HealthManager.NodeSelector, o.Spec.NodeSelector)
	o.Spec.Housekeeping.NodeSelector = nodeSelectorDefault(o.Spec.Housekeeping.NodeSelector, o.Spec.NodeSelector)
	o.Spec.Worker.NodeSelector = nodeSelectorDefault(o.Spec.Worker.NodeSelector, o.Spec.NodeSelector)

	return nil
}

//+kubebuilder:webhook:path=/validate-openstack-ospk8s-com-v1beta1-octavia,mutating=false,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=octavias,verbs=create;update,versions=v1beta1,name=voctavia.kb.io,admissionReviewVersions={v1,v1beta1}

var _ webhook.CustomValidator = &Octavia{}

// ValidateCreate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *Octavia) ValidateCreate(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	o, ok := obj.(*Octavia)
	if ok {
		octavialog.Info("validate create", "name", o.Name)
	}

	if o != nil {
		if err := o.validateProviders(); err != nil {
			return nil, err
		}
	}

	return nil, nil
}

// ValidateUpdate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *Octavia) ValidateUpdate(ctx context.Context, oldObj, newObj runtime.Object) (admission.Warnings, error) {
	o, _ := newObj.(*Octavia)
	if o != nil {
		octavialog.Info("validate update", "name", o.Name)
	}

	if o != nil {
		if err := o.validateProviders(); err != nil {
			return nil, err
		}
	}

	// TODO(user): amphora ManagementCIDR should be immutable

	return nil, nil
}

// ValidateDelete implements webhook.CustomValidator so a webhook will be registered for the type
func (r *Octavia) ValidateDelete(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	o, _ := obj.(*Octavia)
	if o != nil {
		octavialog.Info("validate delete", "name", o.Name)
	}

	return nil, nil
}

func (r *Octavia) validateProviders() error {
	if !r.Spec.Amphora.Enabled && !r.Spec.OVN.Enabled {
		return errors.New("at least one provider must be enabled")
	}
	return nil
}
