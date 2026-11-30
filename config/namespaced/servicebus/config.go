// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: CC0-1.0

package servicebus

import (
	"github.com/crossplane/upjet/v2/pkg/config"
)

// Configure configures security group
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("azurerm_servicebus_namespace", func(r *config.Resource) {
		// Issues on using Namespace as Kind in ServiceBus
		// https://github.com/crossplane/terrajet/issues/234
		// https://github.com/kubernetes/kubernetes/pull/108382
		r.Kind = "ServiceBusNamespace"
	})

	for _, name := range []string{"azurerm_servicebus_topic", "azurerm_servicebus_queue"} {
		p.AddResourceConfigurator(name, func(r *config.Resource) {
			// The Standard value of 256 is rejected by Premium namespaces,
			// which report 1024, and causes a perpetual update loop.
			r.LateInitializer = config.LateInitializer{
				IgnoredFields: []string{"max_message_size_in_kilobytes"},
			}
		})
	}
}
