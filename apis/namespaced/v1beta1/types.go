// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package v1beta1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/crossplane/upjet/v2/apis/configuration/v1alpha1"
)

// A ProviderConfigSpec defines the desired state of a ProviderConfig.
// +kubebuilder:validation:XValidation:rule="self.credentials.source != 'OIDCTokenRequest' || (has(self.clientID) && size(self.clientID) > 0 && has(self.tenantID) && size(self.tenantID) > 0 && has(self.subscriptionID) && size(self.subscriptionID) > 0)",message="clientID, tenantID and subscriptionID must be set when credentials.source is 'OIDCTokenRequest'"
type ProviderConfigSpec struct {
	// +optional
	// +kubebuilder:validation:XValidation:rule="!has(self.exponentialFailureRateLimiter) || !has(self.exponentialFailureRateLimiter.baseDelay) || has(self.exponentialFailureRateLimiter.maxDelay) || duration(self.exponentialFailureRateLimiter.baseDelay) <= duration('60s')",message="when maxDelay is omitted it defaults to 60s; baseDelay must be <= 60s"
	ReconciliationPolicy *v1alpha1.ReconciliationPolicy `json:"reconciliationPolicy,omitempty"`

	// Credentials required to authenticate to this provider.
	Credentials ProviderCredentials `json:"credentials"`

	// ClientID is the user-assigned managed identity's ID
	// when Credentials.Source is `InjectedIdentity`. If unset and
	// Credentials.Source is `InjectedIdentity`, then a system-assigned
	// managed identity is used.
	// +optional
	ClientID *string `json:"clientID,omitempty"`

	// SubscriptionID is the Azure subscription ID to be used.
	// If unset, subscription ID from Credentials will be used.
	// Required if Credentials.Source is InjectedIdentity.
	// +kubebuilder:validation:Optional
	SubscriptionID *string `json:"subscriptionID,omitempty"`

	// TenantID is the Azure AD tenant ID to be used.
	// If unset, tenant ID from Credentials will be used.
	// Required if Credentials.Source is InjectedIdentity.
	// +kubebuilder:validation:Optional
	TenantID *string `json:"tenantID,omitempty"`

	// MSIEndpoint is the optional path to a custom endpoint for
	// Managed Service Identity.
	// +kubebuilder:validation:Optional
	MSIEndpoint *string `json:"msiEndpoint,omitempty"`

	// The Cloud Environment which should be used. Possible values are "public",
	// "usgovernment", "german", and "china". Defaults to "public".
	// +kubebuilder:validation:Optional
	Environment *string `json:"environment,omitempty"`

	// OIDCTokenFilePath is the optional path to a token file
	// that allows to access a managed identity.
	// +kubebuilder:validation:Optional
	OidcTokenFilePath *string `json:"oidcTokenFilePath,omitempty"`

	// StorageUseAzureAD configures Provider to use AzureAD
	// to connect to the Storage Blob & Queue APIs,
	// rather than the SharedKey from the Storage Account.
	// +kubebuilder:validation:Optional
	StorageUseAzureAD *bool `json:"storageUseAzureAD,omitempty"`

	// Features configures optional behaviors of the underlying Terraform
	// AzureRM provider, mirroring its `features` block.
	// +kubebuilder:validation:Optional
	Features *Features `json:"features,omitempty"`
}

// ProviderCredentials required to authenticate.
// +kubebuilder:validation:XValidation:rule="(self.source == 'OIDCTokenRequest') == has(self.oidcTokenRequest)",message="oidcTokenRequest must be set if and only if source is 'OIDCTokenRequest'"
type ProviderCredentials struct {
	// Source of the provider credentials.
	// +kubebuilder:validation:Enum=None;Secret;UserAssignedManagedIdentity;SystemAssignedManagedIdentity;OIDCTokenFile;OIDCTokenRequest;Upbound;Filesystem
	Source xpv2.CredentialsSource `json:"source"`

	xpv2.CommonCredentialSelectors `json:",inline"`

	// OIDCTokenRequest configures authentication with an OIDC token that the
	// provider requests on demand, instead of reading it from its own pod.
	// The token is exchanged for the identity in clientID and tenantID through
	// a federated identity credential.
	// Only consulted when source is "OIDCTokenRequest".
	// +optional
	OIDCTokenRequest *OIDCTokenRequestOptions `json:"oidcTokenRequest,omitempty"`
}

// OIDCTokenRequestOptions defines the options for authenticating with an OIDC
// token requested on demand.
type OIDCTokenRequestOptions struct {
	// TokenConfig is the configuration for the OIDC token.
	TokenConfig OIDCTokenConfig `json:"tokenConfig"`
}

// OIDCTokenConfig is for configuring the source of the OIDC token.
// +kubebuilder:validation:XValidation:rule="(self.source == 'ServiceAccount') == has(self.serviceAccountRef)",message="serviceAccountRef must be set if and only if source is 'ServiceAccount'"
type OIDCTokenConfig struct {
	// Source is the source of the OIDC token.
	// +kubebuilder:validation:Enum=ServiceAccount
	Source xpv2.CredentialsSource `json:"source"`

	// ServiceAccountRef references a Kubernetes ServiceAccount whose token,
	// obtained via the TokenRequest API, is used as the OIDC token.
	// Only consulted when source is "ServiceAccount".
	// +optional
	ServiceAccountRef *ServiceAccountReference `json:"serviceAccountRef,omitempty"`
}

// ServiceAccountReference references a Kubernetes ServiceAccount whose token,
// obtained via the TokenRequest API, is exchanged for an Azure access token
// through a federated identity credential.
// For the namespace-scoped ProviderConfig the namespace must not be set: it is
// always the ProviderConfig's own namespace, which prevents cross-namespace
// ServiceAccount access. For the ClusterProviderConfig the namespace is
// required.
type ServiceAccountReference struct {
	// Name of the ServiceAccount.
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`

	// Namespace of the ServiceAccount.
	// Required for ClusterProviderConfig. Must not be set for the
	// namespace-scoped ProviderConfig, whose own namespace is always used.
	// +optional
	// +kubebuilder:validation:MinLength=1
	Namespace string `json:"namespace,omitempty"`

	// Audience is the intended audience of the requested ServiceAccount token.
	// It must match the audience of the federated identity credential, and is
	// "api://AzureADTokenExchange" by convention.
	// +optional
	// +kubebuilder:default="api://AzureADTokenExchange"
	Audience string `json:"audience,omitempty"`
}

// A ProviderConfigStatus reflects the observed state of a ProviderConfig.
type ProviderConfigStatus struct {
	xpv2.ProviderConfigStatus `json:",inline"`
}

// +kubebuilder:object:root=true

// A ProviderConfig configures the Azure provider.
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:printcolumn:name="SECRET-NAME",type="string",JSONPath=".spec.credentials.secretRef.name",priority=1
// +kubebuilder:resource:scope=Namespaced
// +kubebuilder:resource:scope=Namespaced,categories={crossplane,providerconfig,azure}
// +kubebuilder:storageversion
type ProviderConfig struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// +kubebuilder:validation:XValidation:rule="!has(self.credentials.oidcTokenRequest) || !has(self.credentials.oidcTokenRequest.tokenConfig.serviceAccountRef) || !has(self.credentials.oidcTokenRequest.tokenConfig.serviceAccountRef.__namespace__)",message="serviceAccountRef.namespace must not be set on a namespaced ProviderConfig; the ProviderConfig's own namespace is always used"
	Spec   ProviderConfigSpec   `json:"spec"`
	Status ProviderConfigStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// A ClusterProviderConfig configures the Azure provider.
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:printcolumn:name="SECRET-NAME",type="string",JSONPath=".spec.credentials.secretRef.name",priority=1
// +kubebuilder:resource:scope=Cluster
// +kubebuilder:resource:scope=Cluster,categories={crossplane,providerconfig,azure}
// +kubebuilder:storageversion
type ClusterProviderConfig struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// +kubebuilder:validation:XValidation:rule="!has(self.credentials.oidcTokenRequest) || !has(self.credentials.oidcTokenRequest.tokenConfig.serviceAccountRef) || has(self.credentials.oidcTokenRequest.tokenConfig.serviceAccountRef.__namespace__)",message="serviceAccountRef.namespace is required on a ClusterProviderConfig"
	Spec   ProviderConfigSpec   `json:"spec"`
	Status ProviderConfigStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// ProviderConfigList contains a list of ProviderConfig.
type ProviderConfigList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ProviderConfig `json:"items"`
}

// +kubebuilder:object:root=true

// ClusterProviderConfigList contains a list of ProviderConfig.
type ClusterProviderConfigList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ClusterProviderConfig `json:"items"`
}

// +kubebuilder:object:root=true

// A ProviderConfigUsage indicates that a resource is using a ProviderConfig.
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:printcolumn:name="CONFIG-NAME",type="string",JSONPath=".providerConfigRef.name"
// +kubebuilder:printcolumn:name="RESOURCE-KIND",type="string",JSONPath=".resourceRef.kind"
// +kubebuilder:printcolumn:name="RESOURCE-NAME",type="string",JSONPath=".resourceRef.name"
// Please replace `PROVIDER-NAME` with your actual provider name, like `aws`, `azure`, `gcp`, `alibaba`
// +kubebuilder:resource:scope=Namespaced,categories={crossplane,providerconfig,azure}
// +kubebuilder:storageversion
type ProviderConfigUsage struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	xpv2.TypedProviderConfigUsage `json:",inline"`
}

// +kubebuilder:object:root=true

// ProviderConfigUsageList contains a list of ProviderConfigUsage
type ProviderConfigUsageList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ProviderConfigUsage `json:"items"`
}

// Features mirrors the Terraform AzureRM provider `features` block
type Features struct {
	// +kubebuilder:validation:Optional
	PostgreSQLFlexibleServer *PostgreSQLFlexibleServer `json:"postgreSQLFlexibleServer,omitempty"`
}

// PostgreSQLFlexibleServer configures behaviors specific to Azure PostgreSQL Flexible Servers
type PostgreSQLFlexibleServer struct {
	// Should the PostgreSQL Flexible Server restart after static server parameter change or removal?
	// +kubebuilder:validation:Optional
	RestartServerOnConfigurationValueChange *bool `json:"restartServerOnConfigurationValueChange,omitempty"`
}
