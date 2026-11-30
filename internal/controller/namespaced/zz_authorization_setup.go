// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/crossplane/upjet/v2/pkg/controller"

	managementgrouppolicyassignment "github.com/upbound/provider-azure/v3/internal/controller/namespaced/authorization/managementgrouppolicyassignment"
	managementgrouppolicyexemption "github.com/upbound/provider-azure/v3/internal/controller/namespaced/authorization/managementgrouppolicyexemption"
	managementgrouppolicysetdefinition "github.com/upbound/provider-azure/v3/internal/controller/namespaced/authorization/managementgrouppolicysetdefinition"
	managementlock "github.com/upbound/provider-azure/v3/internal/controller/namespaced/authorization/managementlock"
	pimactiveroleassignment "github.com/upbound/provider-azure/v3/internal/controller/namespaced/authorization/pimactiveroleassignment"
	pimeligibleroleassignment "github.com/upbound/provider-azure/v3/internal/controller/namespaced/authorization/pimeligibleroleassignment"
	policydefinition "github.com/upbound/provider-azure/v3/internal/controller/namespaced/authorization/policydefinition"
	policysetdefinition "github.com/upbound/provider-azure/v3/internal/controller/namespaced/authorization/policysetdefinition"
	resourcegrouppolicyassignment "github.com/upbound/provider-azure/v3/internal/controller/namespaced/authorization/resourcegrouppolicyassignment"
	resourcegrouppolicyexemption "github.com/upbound/provider-azure/v3/internal/controller/namespaced/authorization/resourcegrouppolicyexemption"
	resourcepolicyassignment "github.com/upbound/provider-azure/v3/internal/controller/namespaced/authorization/resourcepolicyassignment"
	resourcepolicyexemption "github.com/upbound/provider-azure/v3/internal/controller/namespaced/authorization/resourcepolicyexemption"
	roleassignment "github.com/upbound/provider-azure/v3/internal/controller/namespaced/authorization/roleassignment"
	roledefinition "github.com/upbound/provider-azure/v3/internal/controller/namespaced/authorization/roledefinition"
	rolemanagementpolicy "github.com/upbound/provider-azure/v3/internal/controller/namespaced/authorization/rolemanagementpolicy"
	subscriptionpolicyassignment "github.com/upbound/provider-azure/v3/internal/controller/namespaced/authorization/subscriptionpolicyassignment"
	subscriptionpolicyexemption "github.com/upbound/provider-azure/v3/internal/controller/namespaced/authorization/subscriptionpolicyexemption"
	trustedaccessrolebinding "github.com/upbound/provider-azure/v3/internal/controller/namespaced/authorization/trustedaccessrolebinding"
)

// Setup_authorization creates all controllers with the supplied logger and adds them to
// the supplied manager.
func Setup_authorization(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		managementgrouppolicyassignment.Setup,
		managementgrouppolicyexemption.Setup,
		managementgrouppolicysetdefinition.Setup,
		managementlock.Setup,
		pimactiveroleassignment.Setup,
		pimeligibleroleassignment.Setup,
		policydefinition.Setup,
		policysetdefinition.Setup,
		resourcegrouppolicyassignment.Setup,
		resourcegrouppolicyexemption.Setup,
		resourcepolicyassignment.Setup,
		resourcepolicyexemption.Setup,
		roleassignment.Setup,
		roledefinition.Setup,
		rolemanagementpolicy.Setup,
		subscriptionpolicyassignment.Setup,
		subscriptionpolicyexemption.Setup,
		trustedaccessrolebinding.Setup,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupGated_authorization creates all controllers with the supplied logger and adds them to
// the supplied manager gated.
func SetupGated_authorization(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		managementgrouppolicyassignment.SetupGated,
		managementgrouppolicyexemption.SetupGated,
		managementgrouppolicysetdefinition.SetupGated,
		managementlock.SetupGated,
		pimactiveroleassignment.SetupGated,
		pimeligibleroleassignment.SetupGated,
		policydefinition.SetupGated,
		policysetdefinition.SetupGated,
		resourcegrouppolicyassignment.SetupGated,
		resourcegrouppolicyexemption.SetupGated,
		resourcepolicyassignment.SetupGated,
		resourcepolicyexemption.SetupGated,
		roleassignment.SetupGated,
		roledefinition.SetupGated,
		rolemanagementpolicy.SetupGated,
		subscriptionpolicyassignment.SetupGated,
		subscriptionpolicyexemption.SetupGated,
		trustedaccessrolebinding.SetupGated,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupWebhookWithManager_authorization registers conversion webhooks for all resource kinds in the group.
func SetupWebhookWithManager_authorization(mgr ctrl.Manager) error {
	for _, setup := range []func(ctrl.Manager) error{
		managementgrouppolicyassignment.SetupWebhookWithManager,
		managementgrouppolicyexemption.SetupWebhookWithManager,
		managementgrouppolicysetdefinition.SetupWebhookWithManager,
		managementlock.SetupWebhookWithManager,
		pimactiveroleassignment.SetupWebhookWithManager,
		pimeligibleroleassignment.SetupWebhookWithManager,
		policydefinition.SetupWebhookWithManager,
		policysetdefinition.SetupWebhookWithManager,
		resourcegrouppolicyassignment.SetupWebhookWithManager,
		resourcegrouppolicyexemption.SetupWebhookWithManager,
		resourcepolicyassignment.SetupWebhookWithManager,
		resourcepolicyexemption.SetupWebhookWithManager,
		roleassignment.SetupWebhookWithManager,
		roledefinition.SetupWebhookWithManager,
		rolemanagementpolicy.SetupWebhookWithManager,
		subscriptionpolicyassignment.SetupWebhookWithManager,
		subscriptionpolicyexemption.SetupWebhookWithManager,
		trustedaccessrolebinding.SetupWebhookWithManager,
	} {
		if err := setup(mgr); err != nil {
			return err
		}
	}
	return nil
}
