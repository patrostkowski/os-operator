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
var barbicanlog = logf.Log.WithName("barbican-resource")

func (r *Barbican) SetupWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr).
		For(r).
		Complete()
}

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!

//+kubebuilder:webhook:path=/mutate-openstack-ospk8s-com-v1beta1-barbican,mutating=true,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=barbicans,verbs=create;update,versions=v1beta1,name=mbarbican.kb.io,admissionReviewVersions={v1,v1beta1}

var _ webhook.CustomDefaulter = &Barbican{}

// Default implements webhook.CustomDefaulter so a webhook will be registered for the type
func (r *Barbican) Default(ctx context.Context, obj runtime.Object) error {
	b, ok := obj.(*Barbican)
	if !ok {
		// not our type, nothing to do
		return nil
	}

	barbicanlog.Info("default", "name", b.Name)

	b.Spec.Broker = brokerDefault(b.Spec.Broker, b.Name, defaultVirtualHost)
	b.Spec.Cache = cacheDefault(b.Spec.Cache)
	b.Spec.Database = databaseDefault(b.Spec.Database, b.Name)

	b.Spec.API.Image = imageDefault(b.Spec.Image, DefaultBarbicanAPIImage)
	b.Spec.API.TLS = tlsServerDefault(b.Spec.API.TLS, b.Name, "api")

	b.Spec.Worker.Image = imageDefault(b.Spec.Image, DefaultBarbicanWorkerImage)

	return nil
}

// TODO(user): change verbs to "verbs=create;update;delete" if you want to enable deletion validation.
//+kubebuilder:webhook:path=/validate-openstack-ospk8s-com-v1beta1-barbican,mutating=false,failurePolicy=fail,sideEffects=None,groups=openstack.ospk8s.com,resources=barbicans,verbs=create;update,versions=v1beta1,name=vbarbican.kb.io,admissionReviewVersions={v1,v1beta1}

var _ webhook.CustomValidator = &Barbican{}

// ValidateCreate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *Barbican) ValidateCreate(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	barbicanlog.Info("validate create", "name", r.Name)

	// TODO(user): fill in your validation logic upon object creation.
	return admission.Warnings{}, nil
}

// ValidateUpdate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *Barbican) ValidateUpdate(ctx context.Context, oldObj, newObj runtime.Object) (admission.Warnings, error) {
	barbicanlog.Info("validate update", "name", r.Name)

	// TODO(user): fill in your validation logic upon object update.
	return admission.Warnings{}, nil
}

// ValidateDelete implements webhook.CustomValidator so a webhook will be registered for the type
func (r *Barbican) ValidateDelete(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	barbicanlog.Info("validate delete", "name", r.Name)

	// TODO(user): fill in your validation logic upon object deletion.
	return admission.Warnings{}, nil
}
