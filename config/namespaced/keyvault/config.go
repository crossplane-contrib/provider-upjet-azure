// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: CC0-1.0

package keyvault

import (
	"github.com/crossplane/upjet/v2/pkg/config"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"

	"github.com/upbound/provider-azure/v3/apis/namespaced/rconfig"
	"github.com/upbound/provider-azure/v3/config/namespaced/common"
)

// Configure configures keyvault group
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("azurerm_key_vault", func(r *config.Resource) {
		r.Version = "v1beta2"
		r.PreviousVersions = []string{"v1beta1"}
		r.ControllerReconcileVersion = r.Version //nolint:staticcheck // upjet does not default it at runtime
		common.DeprecateVersionForAzureRMV5(r, "v1beta1")
		// Mutually exclusive with azurerm_key_vault_access_policy
		config.MoveToStatus(r.TerraformResource, "access_policy")
	})

	p.AddResourceConfigurator("azurerm_key_vault_secret", func(r *config.Resource) {
		r.References["key_vault_id"] = config.Reference{
			TerraformName: "azurerm_key_vault",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_key_vault_key", func(r *config.Resource) {
		r.References["key_vault_id"] = config.Reference{
			TerraformName: "azurerm_key_vault",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
		r.LateInitializer = config.LateInitializer{
			IgnoredFields: []string{"rotation_policy"},
		}
	})

	p.AddResourceConfigurator("azurerm_key_vault_certificate", func(r *config.Resource) {
		r.References["key_vault_id"] = config.Reference{
			TerraformName: "azurerm_key_vault",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_key_vault_certificate_issuer", func(r *config.Resource) {
		r.References["key_vault_id"] = config.Reference{
			TerraformName: "azurerm_key_vault",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_key_vault_managed_storage_account", func(r *config.Resource) {
		r.References["key_vault_id"] = config.Reference{
			TerraformName: "azurerm_key_vault",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
		r.References["storage_account_id"] = config.Reference{
			TerraformName: "azurerm_storage_account",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_key_vault_access_policy", func(r *config.Resource) {
		r.References["key_vault_id"] = config.Reference{
			TerraformName: "azurerm_key_vault",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_key_vault_managed_storage_account_sas_token_definition", func(r *config.Resource) {
		r.References["managed_storage_account_id"] = config.Reference{
			TerraformName: "azurerm_key_vault_managed_storage_account",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_key_vault_certificate_contacts", func(r *config.Resource) {
		r.Version = "v1beta2"
		r.PreviousVersions = []string{"v1beta1"}
		r.ControllerReconcileVersion = r.Version //nolint:staticcheck // upjet does not default it at runtime
		common.DeprecateVersionForAzureRMV5(r, "v1beta1")
	})

	p.AddResourceConfigurator("azurerm_key_vault_managed_hardware_security_module", func(r *config.Resource) {
		r.References["security_domain_key_vault_certificate_ids"] = config.Reference{
			TerraformName: "azurerm_key_vault_certificate",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_key_vault_managed_hardware_security_module_key", func(r *config.Resource) {
		r.References["managed_hsm_id"] = config.Reference{
			TerraformName: "azurerm_key_vault_managed_hardware_security_module",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
		r.TerraformCustomDiff = ignoreUnreadOctHSMKeySize
	})

	p.AddResourceConfigurator("azurerm_key_vault_managed_hardware_security_module_key_rotation_policy", func(r *config.Resource) {
		r.References["managed_hsm_key_id"] = config.Reference{
			TerraformName: "azurerm_key_vault_managed_hardware_security_module_key",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_key_vault_managed_hardware_security_module_role_definition", func(r *config.Resource) {
		r.References["managed_hsm_id"] = config.Reference{
			TerraformName: "azurerm_key_vault_managed_hardware_security_module",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
	})

	p.AddResourceConfigurator("azurerm_key_vault_managed_hardware_security_module_role_assignment", func(r *config.Resource) {
		r.References["managed_hsm_id"] = config.Reference{
			TerraformName: "azurerm_key_vault_managed_hardware_security_module",
			Extractor:     rconfig.ExtractResourceIDFuncPath,
		}
		r.References["role_definition_id"] = config.Reference{
			TerraformName: "azurerm_key_vault_managed_hardware_security_module_role_definition",
			Extractor:     `github.com/crossplane/upjet/v2/pkg/resource.ExtractParamPath("resource_manager_id",true)`,
		}
		r.References["principal_id"] = config.Reference{
			TerraformName: "azurerm_user_assigned_identity",
			Extractor:     `github.com/crossplane/upjet/v2/pkg/resource.ExtractParamPath("principal_id",true)`,
		}
	})
}

// ignoreUnreadOctHSMKeySize drops the key_size diff of an oct-HSM key: the
// Terraform provider reads key_size back only from the RSA modulus, so the
// observed value of an oct-HSM key is always 0, and key_size is ForceNew.
func ignoreUnreadOctHSMKeySize(diff *terraform.InstanceDiff, state *terraform.InstanceState, _ *terraform.ResourceConfig) (*terraform.InstanceDiff, error) {
	if diff == nil || diff.Empty() || diff.Destroy || diff.Attributes == nil || state == nil || state.Empty() || state.Attributes["key_type"] != "oct-HSM" {
		return diff, nil
	}
	if keySize, ok := diff.Attributes["key_size"]; ok && keySize.Old == "0" {
		delete(diff.Attributes, "key_size")
	}
	return diff, nil
}
