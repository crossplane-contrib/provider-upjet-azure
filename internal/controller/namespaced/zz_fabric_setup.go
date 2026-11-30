// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/crossplane/upjet/v2/pkg/controller"

	capacity "github.com/upbound/provider-azure/v3/internal/controller/namespaced/fabric/capacity"
)

// Setup_fabric creates all controllers with the supplied logger and adds them to
// the supplied manager.
func Setup_fabric(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		capacity.Setup,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupGated_fabric creates all controllers with the supplied logger and adds them to
// the supplied manager gated.
func SetupGated_fabric(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		capacity.SetupGated,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupWebhookWithManager_fabric registers conversion webhooks for all resource kinds in the group.
func SetupWebhookWithManager_fabric(mgr ctrl.Manager) error {
	for _, setup := range []func(ctrl.Manager) error{
		capacity.SetupWebhookWithManager,
	} {
		if err := setup(mgr); err != nil {
			return err
		}
	}
	return nil
}
