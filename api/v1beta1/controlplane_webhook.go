/*
Copyright 2021.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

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
var controlplanelog = logf.Log.WithName("controlplane-resource")

// SetupWebhookWithManager will setup the manager to manage the webhooks
func (r *ControlPlane) SetupWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr).
		For(r).
		Complete()
}

//+kubebuilder:webhook:path=/mutate-openstack-ospk8s-com-v1beta1-controlplane,mutating=true,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=controlplanes,verbs=create;update,versions=v1beta1,name=mcontrolplane.kb.io,admissionReviewVersions=v1

var _ webhook.CustomDefaulter = &ControlPlane{}

// Default implements webhook.CustomDefaulter so a webhook will be registered for the type
func (r *ControlPlane) Default(ctx context.Context, obj runtime.Object) error {
	cp, ok := obj.(*ControlPlane)
	if !ok {
		return nil
	}

	controlplanelog.Info("default", "name", cp.Name)

	cp.Spec.TLS = controlPlaneTLSDefaults(cp.Spec.TLS)

	return nil
}

// TODO(user): change verbs to "verbs=create;update;delete" if you want to enable deletion validation.
//+kubebuilder:webhook:path=/validate-openstack-ospk8s-com-v1beta1-controlplane,mutating=false,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=controlplanes,verbs=create;update,versions=v1beta1,name=vcontrolplane.kb.io,admissionReviewVersions=v1

var _ webhook.CustomValidator = &ControlPlane{}

// ValidateCreate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *ControlPlane) ValidateCreate(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	cp, ok := obj.(*ControlPlane)
	if ok {
		controlplanelog.Info("validate create", "name", cp.Name)
	}

	// TODO(user): add create validation logic
	return nil, nil
}

// ValidateUpdate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *ControlPlane) ValidateUpdate(ctx context.Context, oldObj, newObj runtime.Object) (admission.Warnings, error) {
	newCP, _ := newObj.(*ControlPlane)
	if newCP != nil {
		controlplanelog.Info("validate update", "name", newCP.Name)
	}

	// TODO(user): add update validation logic
	return nil, nil
}

// ValidateDelete implements webhook.CustomValidator so a webhook will be registered for the type
func (r *ControlPlane) ValidateDelete(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	cp, _ := obj.(*ControlPlane)
	if cp != nil {
		controlplanelog.Info("validate delete", "name", cp.Name)
	}

	// TODO(user): add delete validation logic
	return nil, nil
}

func controlPlaneTLSDefaults(spec ControlPlaneTLSSpec) ControlPlaneTLSSpec {
	if spec.Disabled {
		return spec
	}

	if spec.Client.CABundle == "" {
		spec.Client.CABundle = "default-ca-root"
	}

	if spec.Server.Issuer.Name == "" {
		spec.Server.Issuer.Name = "default-ca"
	}

	return spec
}
