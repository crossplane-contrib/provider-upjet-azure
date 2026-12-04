// SPDX-FileCopyrightText: 2025 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: CC0-1.0

package network

import (
	"github.com/crossplane/upjet/v2/pkg/types/markers/kubebuilder"
	"github.com/crossplane/upjet/v2/pkg/types/structtag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"k8s.io/utils/ptr"

	"github.com/crossplane/upjet/v2/pkg/config"

	"github.com/upbound/provider-azure/v3/apis/namespaced/rconfig"
	"github.com/upbound/provider-azure/v3/config/namespaced/common"
)

// Configure configures virtual group
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("azurerm_ip_group", func(r *config.Resource) {
		r.Kind = "IPGroup"
	})

	p.AddResourceConfigurator("azurerm_network_interface", func(r *config.Resource) {
		r.Kind = "NetworkInterface"

		r.References["ip_configuration.public_ip_address_id"] = config.Reference{
			TerraformName: "azurerm_public_ip",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_lb", func(r *config.Resource) {
		r.Version = "v1beta2"
		r.PreviousVersions = []string{"v1beta1"}
		r.ControllerReconcileVersion = r.Version //nolint:staticcheck // upjet does not default it at runtime
		common.DeprecateVersionForAzureRMV5(r, "v1beta1")
		r.Kind = "LoadBalancer"

		r.References["frontend_ip_configuration.public_ip_address_id"] = config.Reference{
			TerraformName: "azurerm_public_ip",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_lb_backend_address_pool", func(r *config.Resource) {
		r.Kind = "LoadBalancerBackendAddressPool"
		r.References["loadbalancer_id"] = config.Reference{
			TerraformName: "azurerm_lb",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_lb_backend_address_pool_address", func(r *config.Resource) {
		r.Kind = "LoadBalancerBackendAddressPoolAddress"
		r.References["backend_address_pool_id"] = config.Reference{
			TerraformName: "azurerm_lb_backend_address_pool",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
		r.References["virtual_network_id"] = config.Reference{
			TerraformName: "azurerm_virtual_network",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_lb_nat_pool", func(r *config.Resource) {
		r.Kind = "LoadBalancerNatPool"
		r.References["loadbalancer_id"] = config.Reference{
			TerraformName: "azurerm_lb",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_lb_nat_rule", func(r *config.Resource) {
		r.Version = "v1beta2"
		r.PreviousVersions = []string{"v1beta1"}
		r.ControllerReconcileVersion = r.Version //nolint:staticcheck // upjet does not default it at runtime
		common.DeprecateVersionForAzureRMV5(r, "v1beta1")
		r.Kind = "LoadBalancerNatRule"
		r.References["loadbalancer_id"] = config.Reference{
			TerraformName: "azurerm_lb",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_lb_outbound_rule", func(r *config.Resource) {
		r.Version = "v1beta2"
		r.PreviousVersions = []string{"v1beta1"}
		r.ControllerReconcileVersion = r.Version //nolint:staticcheck // upjet does not default it at runtime
		common.DeprecateVersionForAzureRMV5(r, "v1beta1")
		r.Kind = "LoadBalancerOutboundRule"
		r.References["backend_address_pool_id"] = config.Reference{
			TerraformName: "azurerm_lb_backend_address_pool",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
		r.References["loadbalancer_id"] = config.Reference{
			TerraformName: "azurerm_lb",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_lb_probe", func(r *config.Resource) {
		r.Kind = "LoadBalancerProbe"
		r.References["loadbalancer_id"] = config.Reference{
			TerraformName: "azurerm_lb",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_lb_rule", func(r *config.Resource) {
		r.Version = "v1beta2"
		r.PreviousVersions = []string{"v1beta1"}
		r.ControllerReconcileVersion = r.Version //nolint:staticcheck // upjet does not default it at runtime
		common.DeprecateVersionForAzureRMV5(r, "v1beta1")
		r.Kind = "LoadBalancerRule"
		r.References["loadbalancer_id"] = config.Reference{
			TerraformName: "azurerm_lb",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_nat_gateway_public_ip_association", func(r *config.Resource) {
		r.References["nat_gateway_id"] = config.Reference{
			TerraformName: "azurerm_nat_gateway",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
		r.References["public_ip_address_id"] = config.Reference{
			TerraformName: "azurerm_public_ip",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_nat_gateway_public_ip_prefix_association", func(r *config.Resource) {
		r.References["nat_gateway_id"] = config.Reference{
			TerraformName: "azurerm_nat_gateway",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
		r.References["public_ip_prefix_id"] = config.Reference{
			TerraformName: "azurerm_public_ip_prefix",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_network_watcher", func(r *config.Resource) {
		r.Kind = "Watcher"
	})

	p.AddResourceConfigurator("azurerm_network_watcher_flow_log", func(r *config.Resource) {
		r.Version = "v1beta2"
		r.PreviousVersions = []string{"v1beta1"}
		r.ControllerReconcileVersion = r.Version //nolint:staticcheck // upjet does not default it at runtime
		common.DeprecateVersionForAzureRMV5(r, "v1beta1")
		r.References["network_watcher_name"] = config.Reference{
			TerraformName: "azurerm_network_watcher",
		}
		// Azure accepts new flow logs only on virtual networks: NSG flow
		// logs can no longer be created since June 30, 2025.
		r.References["target_resource_id"] = config.Reference{
			TerraformName: "azurerm_virtual_network",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
		r.References["storage_account_id"] = config.Reference{
			TerraformName: "azurerm_storage_account",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
		delete(r.References, "traffic_analytics.workspace_region")
	})

	p.AddResourceConfigurator("azurerm_network_connection_monitor", func(r *config.Resource) {
		r.Kind = "ConnectionMonitor"
		r.References["network_watcher_id"] = config.Reference{
			TerraformName: "azurerm_network_watcher",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_network_ddos_protection_plan", func(r *config.Resource) {
		r.Kind = "DDoSProtectionPlan"
	})

	p.AddResourceConfigurator("azurerm_network_security_rule", func(r *config.Resource) {
		r.References["network_security_group_name"] = config.Reference{
			TerraformName: "azurerm_network_security_group",
		}
	})

	p.AddResourceConfigurator("azurerm_network_interface_application_security_group_association", func(r *config.Resource) {
		r.Kind = "NetworkInterfaceApplicationSecurityGroupAssociation"
		r.References["network_interface_id"] = config.Reference{
			TerraformName: "azurerm_network_interface",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
		r.References["application_security_group_id"] = config.Reference{
			TerraformName: "azurerm_application_security_group",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_network_interface_backend_address_pool_association", func(r *config.Resource) {
		r.Kind = "NetworkInterfaceBackendAddressPoolAssociation"
		r.References["network_interface_id"] = config.Reference{
			TerraformName: "azurerm_network_interface",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
		r.References["backend_address_pool_id"] = config.Reference{
			TerraformName: "azurerm_lb_backend_address_pool",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_network_interface_nat_rule_association", func(r *config.Resource) {
		r.Kind = "NetworkInterfaceNatRuleAssociation"
		r.References["network_interface_id"] = config.Reference{
			TerraformName: "azurerm_network_interface",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
		r.References["nat_rule_id"] = config.Reference{
			TerraformName: "azurerm_lb_nat_rule",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_network_interface_security_group_association", func(r *config.Resource) {
		r.Kind = "NetworkInterfaceSecurityGroupAssociation"
		r.References["network_interface_id"] = config.Reference{
			TerraformName: "azurerm_network_interface",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
		r.References["network_security_group_id"] = config.Reference{
			TerraformName: "azurerm_network_security_group",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_virtual_network", func(r *config.Resource) {
		r.Version = "v1beta2"
		r.PreviousVersions = []string{"v1beta1"}
		r.ControllerReconcileVersion = r.Version //nolint:staticcheck // upjet does not default it at runtime
		common.DeprecateVersionForAzureRMV5(r, "v1beta1")
		r.Kind = "VirtualNetwork"
		r.LateInitializer = config.LateInitializer{
			IgnoredFields: []string{"subnet"},
		}
		config.MoveToStatus(r.TerraformResource, "subnet", "dns_servers")
	})

	p.AddResourceConfigurator("azurerm_virtual_network_gateway", func(r *config.Resource) {
		r.Version = "v1beta2"
		r.PreviousVersions = []string{"v1beta1"}
		r.ControllerReconcileVersion = r.Version //nolint:staticcheck // upjet does not default it at runtime
		common.DeprecateVersionForAzureRMV5(r, "v1beta1")
		r.Kind = "VirtualNetworkGateway"
		r.References["ip_configuration.subnet_id"] = config.Reference{
			TerraformName: "azurerm_subnet",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_virtual_network_peering", func(r *config.Resource) {
		r.Kind = "VirtualNetworkPeering"
		r.References["virtual_network_name"] = config.Reference{
			TerraformName: "azurerm_virtual_network",
		}
		r.References["remote_virtual_network_id"] = config.Reference{
			TerraformName: "azurerm_virtual_network",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_network_profile", func(r *config.Resource) {
		r.References["container_network_interface.ip_configuration.subnet_id"] = config.Reference{
			TerraformName: "azurerm_subnet",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_private_dns_a_record", func(r *config.Resource) {
		r.Version = "v1beta2"
		r.PreviousVersions = []string{"v1beta1"}
		r.ControllerReconcileVersion = r.Version //nolint:staticcheck // upjet does not default it at runtime
		common.DeprecateVersionForAzureRMV5(r, "v1beta1")
		r.References["private_dns_zone_id"] = config.Reference{
			TerraformName: "azurerm_private_dns_zone",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_private_dns_aaaa_record", func(r *config.Resource) {
		r.Version = "v1beta2"
		r.PreviousVersions = []string{"v1beta1"}
		r.ControllerReconcileVersion = r.Version //nolint:staticcheck // upjet does not default it at runtime
		common.DeprecateVersionForAzureRMV5(r, "v1beta1")
		r.References["private_dns_zone_id"] = config.Reference{
			TerraformName: "azurerm_private_dns_zone",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_private_dns_cname_record", func(r *config.Resource) {
		r.Version = "v1beta2"
		r.PreviousVersions = []string{"v1beta1"}
		r.ControllerReconcileVersion = r.Version //nolint:staticcheck // upjet does not default it at runtime
		common.DeprecateVersionForAzureRMV5(r, "v1beta1")
		r.References["private_dns_zone_id"] = config.Reference{
			TerraformName: "azurerm_private_dns_zone",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_private_dns_mx_record", func(r *config.Resource) {
		r.Version = "v1beta2"
		r.PreviousVersions = []string{"v1beta1"}
		r.ControllerReconcileVersion = r.Version //nolint:staticcheck // upjet does not default it at runtime
		common.DeprecateVersionForAzureRMV5(r, "v1beta1")
		r.References["private_dns_zone_id"] = config.Reference{
			TerraformName: "azurerm_private_dns_zone",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_private_dns_ptr_record", func(r *config.Resource) {
		r.Version = "v1beta2"
		r.PreviousVersions = []string{"v1beta1"}
		r.ControllerReconcileVersion = r.Version //nolint:staticcheck // upjet does not default it at runtime
		common.DeprecateVersionForAzureRMV5(r, "v1beta1")
		r.References["private_dns_zone_id"] = config.Reference{
			TerraformName: "azurerm_private_dns_zone",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_private_dns_srv_record", func(r *config.Resource) {
		r.Version = "v1beta2"
		r.PreviousVersions = []string{"v1beta1"}
		r.ControllerReconcileVersion = r.Version //nolint:staticcheck // upjet does not default it at runtime
		common.DeprecateVersionForAzureRMV5(r, "v1beta1")
		r.References["private_dns_zone_id"] = config.Reference{
			TerraformName: "azurerm_private_dns_zone",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_private_dns_txt_record", func(r *config.Resource) {
		r.Version = "v1beta2"
		r.PreviousVersions = []string{"v1beta1"}
		r.ControllerReconcileVersion = r.Version //nolint:staticcheck // upjet does not default it at runtime
		common.DeprecateVersionForAzureRMV5(r, "v1beta1")
		r.References["private_dns_zone_id"] = config.Reference{
			TerraformName: "azurerm_private_dns_zone",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_private_dns_zone_virtual_network_link", func(r *config.Resource) {
		r.Version = "v1beta2"
		r.PreviousVersions = []string{"v1beta1"}
		r.ControllerReconcileVersion = r.Version //nolint:staticcheck // upjet does not default it at runtime
		common.DeprecateVersionForAzureRMV5(r, "v1beta1")
		r.References["private_dns_zone_id"] = config.Reference{
			TerraformName: "azurerm_private_dns_zone",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
		r.References["virtual_network_id"] = config.Reference{
			TerraformName: "azurerm_virtual_network",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_dns_a_record", func(r *config.Resource) {
		r.References["zone_name"] = config.Reference{
			TerraformName: "azurerm_dns_zone",
		}
	})

	p.AddResourceConfigurator("azurerm_dns_aaaa_record", func(r *config.Resource) {
		r.References["zone_name"] = config.Reference{
			TerraformName: "azurerm_dns_zone",
		}
	})

	p.AddResourceConfigurator("azurerm_dns_caa_record", func(r *config.Resource) {
		r.References["zone_name"] = config.Reference{
			TerraformName: "azurerm_dns_zone",
		}
	})

	p.AddResourceConfigurator("azurerm_dns_cname_record", func(r *config.Resource) {
		r.References["zone_name"] = config.Reference{
			TerraformName: "azurerm_dns_zone",
		}
	})

	p.AddResourceConfigurator("azurerm_dns_mx_record", func(r *config.Resource) {
		r.References["zone_name"] = config.Reference{
			TerraformName: "azurerm_dns_zone",
		}
	})

	p.AddResourceConfigurator("azurerm_dns_ns_record", func(r *config.Resource) {
		r.References["zone_name"] = config.Reference{
			TerraformName: "azurerm_dns_zone",
		}
	})

	p.AddResourceConfigurator("azurerm_dns_ptr_record", func(r *config.Resource) {
		r.References["zone_name"] = config.Reference{
			TerraformName: "azurerm_dns_zone",
		}
	})

	p.AddResourceConfigurator("azurerm_dns_srv_record", func(r *config.Resource) {
		r.References["zone_name"] = config.Reference{
			TerraformName: "azurerm_dns_zone",
		}
	})

	p.AddResourceConfigurator("azurerm_dns_txt_record", func(r *config.Resource) {
		r.References["zone_name"] = config.Reference{
			TerraformName: "azurerm_dns_zone",
		}
	})

	p.AddResourceConfigurator("azurerm_private_link_service", func(r *config.Resource) {
		r.Version = "v1beta2"
		r.PreviousVersions = []string{"v1beta1"}
		r.ControllerReconcileVersion = r.Version //nolint:staticcheck // upjet does not default it at runtime
		common.DeprecateVersionForAzureRMV5(r, "v1beta1")
		r.References["nat_ip_configuration.subnet_id"] = config.Reference{
			TerraformName: "azurerm_subnet",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_private_endpoint", func(r *config.Resource) {
		r.References["private_dns_zone_group.private_dns_zone_ids"] = config.Reference{
			TerraformName: "azurerm_private_dns_zone",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
		delete(r.References, "private_service_connection.private_connection_resource_id")
	})

	p.AddResourceConfigurator("azurerm_point_to_site_vpn_gateway", func(r *config.Resource) {
		r.References["virtual_hub_id"] = config.Reference{
			TerraformName: "azurerm_virtual_hub",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
		r.References["vpn_server_configuration_id"] = config.Reference{
			TerraformName: "azurerm_vpn_server_configuration",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_express_route_circuit_authorization", func(r *config.Resource) {
		r.References["express_route_circuit_name"] = config.Reference{
			TerraformName: "azurerm_express_route_circuit",
		}
	})

	p.AddResourceConfigurator("azurerm_express_route_circuit_peering", func(r *config.Resource) {
		r.References["express_route_circuit_name"] = config.Reference{
			TerraformName: "azurerm_express_route_circuit",
		}
	})

	p.AddResourceConfigurator("azurerm_express_route_circuit_connection", func(r *config.Resource) {
		r.References["peering_id"] = config.Reference{
			TerraformName: "azurerm_express_route_circuit_peering",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
		r.References["peer_peering_id"] = config.Reference{
			TerraformName: "azurerm_express_route_circuit_peering",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_express_route_gateway", func(r *config.Resource) {
		r.References["virtual_hub_id"] = config.Reference{
			TerraformName: "azurerm_virtual_hub",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_express_route_connection", func(r *config.Resource) {
		r.Version = "v1beta2"
		r.PreviousVersions = []string{"v1beta1"}
		r.ControllerReconcileVersion = r.Version //nolint:staticcheck // upjet does not default it at runtime
		common.DeprecateVersionForAzureRMV5(r, "v1beta1")
		r.References["express_route_gateway_id"] = config.Reference{
			TerraformName: "azurerm_express_route_gateway",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
		r.References["express_route_circuit_peering_id"] = config.Reference{
			TerraformName: "azurerm_express_route_circuit_peering",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_firewall", func(r *config.Resource) {
		r.References["ip_configuration.subnet_id"] = config.Reference{
			TerraformName: "azurerm_subnet",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
		r.References["ip_configuration.public_ip_address_id"] = config.Reference{
			TerraformName: "azurerm_public_ip",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_firewall_application_rule_collection", func(r *config.Resource) {
		r.References["azure_firewall_name"] = config.Reference{
			TerraformName: "azurerm_firewall",
		}
	})

	p.AddResourceConfigurator("azurerm_firewall_nat_rule_collection", func(r *config.Resource) {
		r.References["azure_firewall_name"] = config.Reference{
			TerraformName: "azurerm_firewall",
		}
	})

	p.AddResourceConfigurator("azurerm_firewall_network_rule_collection", func(r *config.Resource) {
		r.References["azure_firewall_name"] = config.Reference{
			TerraformName: "azurerm_firewall",
		}
	})

	p.AddResourceConfigurator("azurerm_firewall_policy_rule_collection_group", func(r *config.Resource) {
		r.References["firewall_policy_id"] = config.Reference{
			TerraformName: "azurerm_firewall_policy",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_frontdoor_custom_https_configuration", func(r *config.Resource) {
		r.References["custom_https_configuration.azure_key_vault_certificate_vault_id"] = config.Reference{
			TerraformName: "azurerm_key_vault_key",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_frontdoor_rules_engine", func(r *config.Resource) {
		r.References["frontdoor_name"] = config.Reference{
			TerraformName: "azurerm_frontdoor",
		}
	})

	p.AddResourceConfigurator("azurerm_application_gateway", func(r *config.Resource) {
		r.Version = "v1beta2"
		r.PreviousVersions = []string{"v1beta1"}
		r.ControllerReconcileVersion = r.Version //nolint:staticcheck // upjet does not default it at runtime
		common.DeprecateVersionForAzureRMV5(r, "v1beta1")
		r.References["frontend_ip_configuration.public_ip_address_id"] = config.Reference{
			TerraformName: "azurerm_public_ip",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
		r.ServerSideApplyMergeStrategies["frontend_ip_configuration"] = config.MergeStrategy{
			ListMergeStrategy: config.ListMergeStrategy{
				ListMapKeys: config.ListMapKeys{
					InjectedKey: config.InjectedKey{
						Key:          "index",
						DefaultValue: "default",
					},
				},
				MergeStrategy: config.ListTypeMap,
			},
		}
		r.ServerSideApplyMergeStrategies["gateway_ip_configuration"] = config.MergeStrategy{
			ListMergeStrategy: config.ListMergeStrategy{
				ListMapKeys: config.ListMapKeys{
					InjectedKey: config.InjectedKey{
						Key:          "index",
						DefaultValue: "default",
					},
				},
				MergeStrategy: config.ListTypeMap,
			},
		}
	})

	p.AddResourceConfigurator("azurerm_virtual_network_gateway_connection", func(r *config.Resource) {
		r.Version = "v1beta2"
		r.PreviousVersions = []string{"v1beta1"}
		r.ControllerReconcileVersion = r.Version //nolint:staticcheck // upjet does not default it at runtime
		common.DeprecateVersionForAzureRMV5(r, "v1beta1")
		r.Kind = "VirtualNetworkGatewayConnection"
		r.References["virtual_network_gateway_id"] = config.Reference{
			TerraformName: "azurerm_virtual_network_gateway",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
		r.References["peer_virtual_network_gateway_id"] = config.Reference{
			TerraformName: "azurerm_virtual_network_gateway",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_virtual_wan", func(r *config.Resource) {
		r.Kind = "VirtualWAN"
	})

	p.AddResourceConfigurator("azurerm_virtual_hub", func(r *config.Resource) {
		r.References["virtual_wan_id"] = config.Reference{
			TerraformName: "azurerm_virtual_wan",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
		r.UseAsync = true
	})

	p.AddResourceConfigurator("azurerm_frontdoor", func(r *config.Resource) {
		r.Kind = "FrontDoor"
	})

	p.AddResourceConfigurator("azurerm_subnet", func(r *config.Resource) {
		r.Version = "v1beta2"
		r.PreviousVersions = []string{"v1beta1"}
		r.ControllerReconcileVersion = r.Version //nolint:staticcheck // upjet does not default it at runtime
		common.DeprecateVersionForAzureRMV5(r, "v1beta1")
		r.Kind = "Subnet"
		r.LateInitializer = config.LateInitializer{
			IgnoredFields: []string{"address_prefix",
				"enforce_private_link_endpoint_network_policies",
				"private_endpoint_network_policies_enabled",
				"enforce_private_link_service_network_policies"},
		}
		r.References["virtual_network_name"] = config.Reference{
			TerraformName: "azurerm_virtual_network",
		}

		// delegation schema element options.
		r.SchemaElementOptions.SetInitProviderOverrides("delegation", &config.InitProviderOverrides{
			// remove `,omitempty` from spec.initProvider.delegation struct tags.
			TagOverrides: config.TagOverrides{
				TFTag:   structtag.MustParseTF(``),
				JSONTag: structtag.MustParseTF(``),
			},
			// mark spec.initProvider.delegation as optional.
			KubebuilderOptions: &kubebuilder.Options{
				Required: ptr.To(false),
			},
		})
		// service_endpoint schema element options.
		r.SchemaElementOptions.SetInitProviderOverrides("service_endpoint", &config.InitProviderOverrides{
			// remove `,omitempty` from spec.initProvider.serviceEndpoint
			// struct tags.
			TagOverrides: config.TagOverrides{
				TFTag:   structtag.MustParseTF(``),
				JSONTag: structtag.MustParseTF(``),
			},
			// mark spec.initProvider.serviceEndpoint as optional.
			KubebuilderOptions: &kubebuilder.Options{
				Required: ptr.To(false),
			},
		})
		// service_endpoint_policy_ids schema element options.
		r.SchemaElementOptions.SetInitProviderOverrides("service_endpoint_policy_ids", &config.InitProviderOverrides{
			// remove `,omitempty` from spec.initProvider.serviceEndpointPolicyIds
			// struct tags.
			TagOverrides: config.TagOverrides{
				TFTag:   structtag.MustParseTF(``),
				JSONTag: structtag.MustParseTF(``),
			},
			// mark spec.initProvider.serviceEndpointPolicyIds as optional.
			KubebuilderOptions: &kubebuilder.Options{
				Required: ptr.To(false),
			},
		})
		configureSubnetServiceEndpointConversions(r, "v1beta1", "v1beta2")
	})

	p.AddResourceConfigurator("azurerm_subnet_nat_gateway_association", func(r *config.Resource) {
		r.Kind = "SubnetNATGatewayAssociation"
		r.References["subnet_id"] = config.Reference{
			TerraformName: "azurerm_subnet",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_subnet_network_security_group_association", func(r *config.Resource) {
		r.Kind = "SubnetNetworkSecurityGroupAssociation"
		r.References["subnet_id"] = config.Reference{
			TerraformName: "azurerm_subnet",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
		r.References["network_security_group_id"] = config.Reference{
			TerraformName: "azurerm_network_security_group",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_vpn_gateway", func(r *config.Resource) {
		r.LateInitializer = config.LateInitializer{
			IgnoredFields: []string{"bgp_settings"},
		}
	})

	p.AddResourceConfigurator("azurerm_subnet_service_endpoint_storage_policy", func(r *config.Resource) {
		r.Kind = "SubnetServiceEndpointStoragePolicy"
	})

	p.AddResourceConfigurator("azurerm_subnet_route_table_association", func(r *config.Resource) {
		r.Kind = "SubnetRouteTableAssociation"
		r.References["subnet_id"] = config.Reference{
			TerraformName: "azurerm_subnet",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
		r.References["route_table_id"] = config.Reference{
			TerraformName: "azurerm_route_table",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_virtual_hub_connection", func(r *config.Resource) {
		r.References["routing.associated_route_table_id"] = config.Reference{
			TerraformName: "azurerm_virtual_hub_route_table",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_virtual_hub_routing_intent", func(r *config.Resource) {
		r.References["virtual_hub_id"] = config.Reference{
			TerraformName: "azurerm_virtual_hub",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_network_manager_static_member", func(r *config.Resource) {
		r.References["target_virtual_network_id"] = config.Reference{
			TerraformName: "azurerm_virtual_network",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_network_manager_management_group_connection", func(r *config.Resource) {
		r.TerraformCustomDiff = func(diff *terraform.InstanceDiff, _ *terraform.InstanceState, _ *terraform.ResourceConfig) (*terraform.InstanceDiff, error) {
			if diff != nil && diff.Attributes != nil {
				delete(diff.Attributes, "network_manager_id")
			}
			return diff, nil
		}
	})

	p.AddResourceConfigurator("azurerm_virtual_network_dns_servers", func(r *config.Resource) {
		r.References["virtual_network_id"] = config.Reference{
			TerraformName: "azurerm_virtual_network",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_network_manager_ipam_pool", func(r *config.Resource) {
		r.References["network_manager_id"] = config.Reference{
			TerraformName: "azurerm_network_manager",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
		r.References["parent_pool_name"] = config.Reference{
			TerraformName: "azurerm_network_manager_ipam_pool",
		}
	})

	p.AddResourceConfigurator("azurerm_network_manager_routing_configuration", func(r *config.Resource) {
		r.References["network_manager_id"] = config.Reference{
			TerraformName: "azurerm_network_manager",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_network_manager_verifier_workspace", func(r *config.Resource) {
		r.References["network_manager_id"] = config.Reference{
			TerraformName: "azurerm_network_manager",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_private_dns_resolver_virtual_network_link", func(r *config.Resource) {
		r.References["virtual_network_id"] = config.Reference{
			TerraformName: "azurerm_virtual_network",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
		r.References["dns_forwarding_ruleset_id"] = config.Reference{
			TerraformName: "azurerm_private_dns_resolver_dns_forwarding_ruleset",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_network_security_perimeter_profile", func(r *config.Resource) {
		r.References["network_security_perimeter_id"] = config.Reference{
			TerraformName: "azurerm_network_security_perimeter",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_network_security_perimeter_access_rule", func(r *config.Resource) {
		r.References["network_security_perimeter_profile_id"] = config.Reference{
			TerraformName: "azurerm_network_security_perimeter_profile",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_network_security_perimeter_association", func(r *config.Resource) {
		r.References["network_security_perimeter_profile_id"] = config.Reference{
			TerraformName: "azurerm_network_security_perimeter_profile",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
		// Any PaaS resource can be associated, so there is no single kind to reference.
		delete(r.References, "resource_id")
	})
}
