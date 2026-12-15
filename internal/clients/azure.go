// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package clients

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"sync/atomic"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfsdk "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"

	xpresource "github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	upjetmetrics "github.com/crossplane/upjet/v2/pkg/metrics"
	"github.com/crossplane/upjet/v2/pkg/terraform"
	tfazureclient "github.com/hashicorp/terraform-provider-azurerm/xpprovider"
	"github.com/pkg/errors"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	clusterv1beta1 "github.com/upbound/provider-azure/v3/apis/cluster/v1beta1"
	namespacedv1beta1 "github.com/upbound/provider-azure/v3/apis/namespaced/v1beta1"
)

const (
	// error messages
	errNoProviderConfig     = "no providerConfigRef provided"
	errGetProviderConfig    = "cannot get referenced ProviderConfig"
	errTrackUsage           = "cannot track ProviderConfig usage"
	errExtractCredentials   = "cannot extract credentials"
	errUnmarshalCredentials = "cannot unmarshal Azure credentials as JSON"
	errSubscriptionIDNotSet = "subscription ID must be set in ProviderConfig when credential source is InjectedIdentity, OIDCTokenFile, OIDCTokenRequest or Upbound"
	errTenantIDNotSet       = "tenant ID must be set in ProviderConfig when credential source is InjectedIdentity, OIDCTokenFile, OIDCTokenRequest or Upbound"
	errClientIDNotSet       = "client ID must be set in ProviderConfig when credential source is OIDCTokenFile, OIDCTokenRequest or Upbound"
	errTokenRequestNotSet   = "spec.credentials.oidcTokenRequest must be set in ProviderConfig when credential source is OIDCTokenRequest"
	errFmtTokenSource       = "unsupported OIDC token source %q"
	errGetOIDCToken         = "cannot get an OIDC token for the referenced ServiceAccount"
	// Azure service principal credentials file JSON keys
	keyAzureSubscriptionID = "subscriptionId"
	keyAzureClientID       = "clientId"
	keyAzureClientSecret   = "clientSecret"
	keyAzureClientCert     = "clientCertificate"
	keyAzureClientCertPass = "clientCertificatePassword"
	keyAzureTenantID       = "tenantId"
	// Terraform Provider configuration block keys
	keyTerraformFeatures                      = "features"
	keyResourceProviderRegistrations          = "resource_provider_registrations"
	resourceProviderRegistrationsNone         = "none"
	keyUseMSI                                 = "use_msi"
	keyClientID                               = "client_id"
	keySubscriptionID                         = "subscription_id"
	keyTenantID                               = "tenant_id"
	keyMSIEndpoint                            = "msi_endpoint"
	keyClientSecret                           = "client_secret"
	keyClientSecretFilePath                   = "client_secret_file_path"
	keyClientCert                             = "client_certificate"
	keyClientCertPath                         = "client_certificate_path"
	keyClientIDFilePath                       = "client_id_file_path"
	keyUseAKSWorkloadIdentity                 = "use_aks_workload_identity"
	keyClientCertPassword                     = "client_certificate_password"
	keyEnvironment                            = "environment"
	keyOidcTokenFilePath                      = "oidc_token_file_path"
	keyOidcToken                              = "oidc_token"
	keyUseOIDC                                = "use_oidc"
	keyStorageUseAzureAD                      = "storage_use_azuread"
	keyPostgreSQLFlexibleServer               = "postgresql_flexible_server"
	keyPSQLRestartServerOnConfigurationChange = "restart_server_on_configuration_value_change"
	// Default OidcTokenFilePath, used only if AZURE_FEDERATED_TOKEN_FILE is
	// not set and no explicit oidcTokenFilePath is configured. The azure
	// workload identity webhook owns this path and has changed it before
	// (see https://github.com/Azure/azure-workload-identity/releases/tag/v1.6.0),
	// so AZURE_FEDERATED_TOKEN_FILE is the source of truth whenever available.
	defaultOidcTokenFilePath = "/var/run/secrets/azure/tokens/azure-identity-token"
	// envAzureFederatedTokenFile is set by the azure workload identity
	// webhook to the current projected token path.
	envAzureFederatedTokenFile = "AZURE_FEDERATED_TOKEN_FILE"
)

var (
	credentialsSourceUserAssignedManagedIdentity   xpv2.CredentialsSource = "UserAssignedManagedIdentity"
	credentialsSourceSystemAssignedManagedIdentity xpv2.CredentialsSource = "SystemAssignedManagedIdentity"
	credentialsSourceOIDCTokenFile                 xpv2.CredentialsSource = "OIDCTokenFile"
	credentialsSourceOIDCTokenRequest              xpv2.CredentialsSource = "OIDCTokenRequest"
	credentialsSourceUpbound                       xpv2.CredentialsSource = "Upbound"

	upboundProviderIdentityTokenFile = "/var/run/secrets/upbound.io/provider/token"

	// Round-robin counter for service principal selection
	servicePrincipalCounter uint64
)

// armServiceFromPath extracts a short service label from an ARM request path.
//
// Priority order:
//  1. Resource provider namespace after /providers/ (most specific):
//     .../providers/Microsoft.Compute/... → "Microsoft.Compute"
//  2. Collection name after /subscriptions/{sub}/:
//     /subscriptions/{sub}/resourceGroups/... → "resourceGroups"
//     /subscriptions/{sub}                    → "subscriptions"
//  3. "unknown" for anything else (e.g. data-plane endpoints)
func armServiceFromPath(path string) string {
	if _, after, ok := strings.Cut(path, "/providers/"); ok {
		if ns, _, _ := strings.Cut(after, "/"); ns != "" {
			return ns
		}
	}
	if _, after, ok := strings.Cut(path, "/subscriptions/"); ok {
		_, rest, found := strings.Cut(after, "/")
		if !found {
			return "subscriptions"
		}
		if seg, _, _ := strings.Cut(rest, "/"); seg != "" {
			return seg
		}
	}
	return "unknown"
}

// TerraformSetupBuilder returns Terraform setup with provider specific
// configuration like provider credentials used to connect to cloud APIs in the
// expected form of a Terraform provider.
func TerraformSetupBuilder(tfProvider *schema.Provider) terraform.SetupFn { //nolint:gocyclo
	serviceAccountTokens := newServiceAccountTokenCache()
	return func(ctx context.Context, client client.Client, mg xpresource.Managed) (terraform.Setup, error) {
		ps := terraform.Setup{}

		pcSpec, err := resolveProviderConfig(ctx, client, mg)
		if err != nil {
			return terraform.Setup{}, err
		}

		featuresBlock := map[string]interface{}{}
		ps.Configuration = map[string]interface{}{
			keyTerraformFeatures: []interface{}{featuresBlock}, // one features block
			// Registering resource providers needs the service principal to
			// have provider registration permissions, which are irrelevant in
			// most contexts, so the provider registers none. "none" is the
			// Terraform provider's default too, but that default can be
			// overridden with ARM_RESOURCE_PROVIDER_REGISTRATIONS.
			// For details, see https://github.com/upbound/provider-azure/issues/104
			keyResourceProviderRegistrations: resourceProviderRegistrationsNone,
		}

		if pcSpec.StorageUseAzureAD != nil {
			ps.Configuration[keyStorageUseAzureAD] = *pcSpec.StorageUseAzureAD
		}

		if pcSpec.Features != nil && pcSpec.Features.PostgreSQLFlexibleServer != nil && pcSpec.Features.PostgreSQLFlexibleServer.RestartServerOnConfigurationValueChange != nil {
			featuresBlock[keyPostgreSQLFlexibleServer] = []interface{}{
				map[string]interface{}{
					keyPSQLRestartServerOnConfigurationChange: *pcSpec.Features.PostgreSQLFlexibleServer.RestartServerOnConfigurationValueChange,
				},
			}
		}

		switch pcSpec.Credentials.Source { //nolint:exhaustive
		case credentialsSourceSystemAssignedManagedIdentity, credentialsSourceUserAssignedManagedIdentity:
			err = msiAuth(pcSpec, &ps)
		case credentialsSourceOIDCTokenFile:
			err = oidcAuth(pcSpec, &ps)
		case credentialsSourceOIDCTokenRequest:
			err = oidcTokenRequestAuth(ctx, pcSpec, &ps, client, serviceAccountTokens)
		case credentialsSourceUpbound:
			err = upboundAuth(pcSpec, &ps)
		default:
			err = spAuth(ctx, pcSpec, &ps, client)
		}
		if err != nil {
			return terraform.Setup{}, errors.Wrap(err, "failed to prepare terraform.Setup")
		}

		return ps, errors.Wrap(configureNoForkAzureClient(ctx, &ps, *tfProvider), "failed to configure the no-fork Azure client")
	}
}

func configureNoForkAzureClient(ctx context.Context, ps *terraform.Setup, p schema.Provider) error {
	diag := p.Configure(context.WithoutCancel(ctx), &tfsdk.ResourceConfig{
		Config: ps.Configuration,
	})
	if diag != nil && diag.HasError() {
		return errors.Errorf("failed to configure the provider: %v", diag)
	}
	ps.Meta = p.Meta()
	// RegisterResponseMiddleware will increment the `external_api_calls_total` metric multiple times if the request is retried e.g. as a result of HTTP 429
	// It will NOT increment the metric if we do not receive a response back e.g. connection failure
	tfazureclient.RegisterResponseMiddleware(ps.Meta, func(req *http.Request, resp *http.Response) (*http.Response, error) {
		if req == nil || req.URL == nil || resp == nil {
			return resp, nil
		}
		upjetmetrics.ExternalAPICalls.WithLabelValues(armServiceFromPath(req.URL.Path), req.Method).Inc()
		return resp, nil
	})
	return nil
}

func spAuth(ctx context.Context, pcSpec *namespacedv1beta1.ProviderConfigSpec, ps *terraform.Setup, client client.Client) error {
	data, err := xpresource.CommonCredentialExtractor(ctx, pcSpec.Credentials.Source, client, pcSpec.Credentials.CommonCredentialSelectors)
	if err != nil {
		return errors.Wrap(err, errExtractCredentials)
	}
	data = []byte(strings.TrimSpace(string(data)))

	// Try to unmarshal as array of service principals first
	var servicePrincipals []map[string]string
	if err := json.Unmarshal(data, &servicePrincipals); err == nil && len(servicePrincipals) > 0 {
		// Round-robin selection
		index := atomic.AddUint64(&servicePrincipalCounter, 1) % uint64(len(servicePrincipals))
		azureCreds := servicePrincipals[index]
		return configureSpCredentials(azureCreds, pcSpec, ps)
	}

	// Fallback to single service principal format
	azureCreds := map[string]string{}
	if err := json.Unmarshal(data, &azureCreds); err != nil {
		return errors.Wrap(err, errUnmarshalCredentials)
	}
	return configureSpCredentials(azureCreds, pcSpec, ps)
}

func configureSpCredentials(azureCreds map[string]string, pcSpec *namespacedv1beta1.ProviderConfigSpec, ps *terraform.Setup) error {
	ps.Configuration[keySubscriptionID] = azureCreds[keyAzureSubscriptionID]
	ps.Configuration[keyTenantID] = azureCreds[keyAzureTenantID]
	ps.Configuration[keyClientID] = azureCreds[keyAzureClientID]
	ps.Configuration[keyClientSecret] = azureCreds[keyAzureClientSecret]
	if clientCert, ok := azureCreds[keyAzureClientCert]; ok {
		ps.Configuration[keyClientCert] = clientCert
		if clientCertPass, passwordOk := azureCreds[keyAzureClientCertPass]; passwordOk {
			ps.Configuration[keyClientCertPassword] = clientCertPass
		}
	}
	if pcSpec.SubscriptionID != nil {
		ps.Configuration[keySubscriptionID] = *pcSpec.SubscriptionID
	}
	if pcSpec.TenantID != nil {
		ps.Configuration[keyTenantID] = *pcSpec.TenantID
	}
	if pcSpec.ClientID != nil {
		ps.Configuration[keyClientID] = *pcSpec.ClientID
	}
	if pcSpec.Environment != nil {
		ps.Configuration[keyEnvironment] = *pcSpec.Environment
	}
	return nil
}

func msiAuth(pcSpec *namespacedv1beta1.ProviderConfigSpec, ps *terraform.Setup) error {
	if pcSpec.SubscriptionID == nil || len(*pcSpec.SubscriptionID) == 0 {
		return errors.New(errSubscriptionIDNotSet)
	}
	if pcSpec.TenantID == nil || len(*pcSpec.TenantID) == 0 {
		return errors.New(errTenantIDNotSet)
	}
	ps.Configuration[keySubscriptionID] = *pcSpec.SubscriptionID
	ps.Configuration[keyTenantID] = *pcSpec.TenantID
	ps.Configuration[keyUseMSI] = "true"
	if pcSpec.MSIEndpoint != nil {
		ps.Configuration[keyMSIEndpoint] = *pcSpec.MSIEndpoint
	}
	if pcSpec.ClientID != nil {
		ps.Configuration[keyClientID] = *pcSpec.ClientID
	}
	if pcSpec.Environment != nil {
		ps.Configuration[keyEnvironment] = *pcSpec.Environment
	}
	return nil
}

func oidcAuth(pcSpec *namespacedv1beta1.ProviderConfigSpec, ps *terraform.Setup) error {
	if pcSpec.SubscriptionID == nil || len(*pcSpec.SubscriptionID) == 0 {
		return errors.New(errSubscriptionIDNotSet)
	}
	if pcSpec.TenantID == nil || len(*pcSpec.TenantID) == 0 {
		return errors.New(errTenantIDNotSet)
	}
	if pcSpec.ClientID == nil || len(*pcSpec.ClientID) == 0 {
		return errors.New(errClientIDNotSet)
	}
	// OIDC Token File Path: an explicit oidcTokenFilePath always wins. Otherwise
	// prefer AZURE_FEDERATED_TOKEN_FILE, which the azure workload identity webhook
	// sets to wherever it actually projected the token, falling back to the
	// historical hardcoded default only if that env var isn't set.
	ps.Configuration[keyOidcTokenFilePath] = defaultOidcTokenFilePath
	if tokenFile := os.Getenv(envAzureFederatedTokenFile); tokenFile != "" {
		ps.Configuration[keyOidcTokenFilePath] = tokenFile
	}
	if pcSpec.OidcTokenFilePath != nil {
		ps.Configuration[keyOidcTokenFilePath] = *pcSpec.OidcTokenFilePath
	}
	ps.Configuration[keySubscriptionID] = *pcSpec.SubscriptionID
	ps.Configuration[keyTenantID] = *pcSpec.TenantID
	ps.Configuration[keyClientID] = *pcSpec.ClientID
	ps.Configuration[keyUseOIDC] = "true"
	if pcSpec.Environment != nil {
		ps.Configuration[keyEnvironment] = *pcSpec.Environment
	}
	return nil
}

func oidcTokenRequestAuth(ctx context.Context, pcSpec *namespacedv1beta1.ProviderConfigSpec, ps *terraform.Setup, kube client.Client, tokens *serviceAccountTokenCache) error {
	if pcSpec.SubscriptionID == nil || len(*pcSpec.SubscriptionID) == 0 {
		return errors.New(errSubscriptionIDNotSet)
	}
	if pcSpec.TenantID == nil || len(*pcSpec.TenantID) == 0 {
		return errors.New(errTenantIDNotSet)
	}
	if pcSpec.ClientID == nil || len(*pcSpec.ClientID) == 0 {
		return errors.New(errClientIDNotSet)
	}
	token, err := requestOIDCToken(ctx, pcSpec.Credentials.OIDCTokenRequest, kube, tokens)
	if err != nil {
		return err
	}
	ps.Configuration[keyOidcToken] = token
	ps.Configuration[keySubscriptionID] = *pcSpec.SubscriptionID
	ps.Configuration[keyTenantID] = *pcSpec.TenantID
	ps.Configuration[keyClientID] = *pcSpec.ClientID
	ps.Configuration[keyUseOIDC] = "true"
	ignoreAmbientCredentials(ps)
	if pcSpec.Environment != nil {
		ps.Configuration[keyEnvironment] = *pcSpec.Environment
	}
	return nil
}

func requestOIDCToken(ctx context.Context, opts *namespacedv1beta1.OIDCTokenRequestOptions, kube client.Client, tokens *serviceAccountTokenCache) (string, error) {
	if opts == nil {
		return "", errors.New(errTokenRequestNotSet)
	}
	if opts.TokenConfig.Source != tokenSourceServiceAccount {
		return "", errors.Errorf(errFmtTokenSource, opts.TokenConfig.Source)
	}
	token, err := tokens.Token(ctx, kube, opts.TokenConfig.ServiceAccountRef)
	return token, errors.Wrap(err, errGetOIDCToken)
}

// ignoreAmbientCredentials makes the configured OIDC token the only proof of
// identity. The Terraform provider defaults these arguments from environment
// variables of the provider pod. It prefers a client secret or certificate
// over an OIDC token, and refuses a token or client ID that differs from the
// one in a file it finds there, so they're all set explicitly.
func ignoreAmbientCredentials(ps *terraform.Setup) {
	for _, key := range []string{keyClientSecret, keyClientSecretFilePath, keyClientCert, keyClientCertPath, keyClientIDFilePath, keyOidcTokenFilePath} {
		ps.Configuration[key] = ""
	}
	ps.Configuration[keyUseAKSWorkloadIdentity] = "false"
}

func upboundAuth(pcSpec *namespacedv1beta1.ProviderConfigSpec, ps *terraform.Setup) error {
	if pcSpec.SubscriptionID == nil || len(*pcSpec.SubscriptionID) == 0 {
		return errors.New(errSubscriptionIDNotSet)
	}
	if pcSpec.TenantID == nil || len(*pcSpec.TenantID) == 0 {
		return errors.New(errTenantIDNotSet)
	}
	if pcSpec.ClientID == nil || len(*pcSpec.ClientID) == 0 {
		return errors.New(errClientIDNotSet)
	}
	ps.Configuration[keyOidcTokenFilePath] = upboundProviderIdentityTokenFile
	ps.Configuration[keySubscriptionID] = *pcSpec.SubscriptionID
	ps.Configuration[keyTenantID] = *pcSpec.TenantID
	ps.Configuration[keyClientID] = *pcSpec.ClientID
	ps.Configuration[keyUseOIDC] = "true"
	if pcSpec.Environment != nil {
		ps.Configuration[keyEnvironment] = *pcSpec.Environment
	}
	return nil
}

func legacyToModernProviderConfigSpec(pc *clusterv1beta1.ProviderConfig) (*namespacedv1beta1.ProviderConfigSpec, error) {
	// TODO(erhan): this is hacky and potentially lossy, generate or manually implement
	if pc == nil {
		return nil, nil
	}
	data, err := json.Marshal(pc.Spec)
	if err != nil {
		return nil, err
	}

	var mSpec namespacedv1beta1.ProviderConfigSpec
	err = json.Unmarshal(data, &mSpec)
	return &mSpec, err
}

func enrichLocalSecretRefs(pc *namespacedv1beta1.ProviderConfig, mg xpresource.Managed) {
	if pc == nil {
		return
	}
	if pc.Spec.Credentials.SecretRef != nil {
		pc.Spec.Credentials.SecretRef.Namespace = mg.GetNamespace()
	}
	// The namespaced ProviderConfig may only ever request tokens for
	// ServiceAccounts in its own namespace, which is the namespace of the
	// managed resource referencing it. The API rejects a user-supplied
	// namespace, and overriding it here means that the boundary doesn't rest
	// on the CRD validation alone.
	if tr := pc.Spec.Credentials.OIDCTokenRequest; tr != nil && tr.TokenConfig.ServiceAccountRef != nil {
		tr.TokenConfig.ServiceAccountRef.Namespace = mg.GetNamespace()
	}
}

func resolveProviderConfig(ctx context.Context, crClient client.Client, mg xpresource.Managed) (*namespacedv1beta1.ProviderConfigSpec, error) {
	switch managed := mg.(type) {
	case xpresource.LegacyManaged: //nolint:staticcheck // still need to support LegacyManaged resources
		return resolveProviderConfigLegacy(ctx, crClient, managed)
	case xpresource.ModernManaged:
		return resolveProviderConfigModern(ctx, crClient, managed)
	default:
		return nil, errors.New("resource is not a managed")
	}
}

func resolveProviderConfigLegacy(ctx context.Context, client client.Client, mg xpresource.LegacyManaged) (*namespacedv1beta1.ProviderConfigSpec, error) { //nolint:staticcheck // still need to support LegacyManaged resources
	configRef := mg.GetProviderConfigReference()
	if configRef == nil {
		return nil, errors.New(errNoProviderConfig)
	}
	pc := &clusterv1beta1.ProviderConfig{}
	if err := client.Get(ctx, types.NamespacedName{Name: configRef.Name}, pc); err != nil {
		return nil, errors.Wrap(err, errGetProviderConfig)
	}

	t := xpresource.NewLegacyProviderConfigUsageTracker(client, &clusterv1beta1.ProviderConfigUsage{})
	if err := t.Track(ctx, mg); err != nil {
		return nil, errors.Wrap(err, errTrackUsage)
	}

	return legacyToModernProviderConfigSpec(pc)
}

func resolveProviderConfigModern(ctx context.Context, crClient client.Client, mg xpresource.ModernManaged) (*namespacedv1beta1.ProviderConfigSpec, error) {
	configRef := mg.GetProviderConfigReference()
	if configRef == nil {
		return nil, errors.New(errNoProviderConfig)
	}

	pcRuntimeObj, err := crClient.Scheme().New(namespacedv1beta1.SchemeGroupVersion.WithKind(configRef.Kind))
	if err != nil {
		return nil, errors.Wrapf(err, "referenced provider config kind %q is invalid for %s/%s", configRef.Kind, mg.GetNamespace(), mg.GetName())
	}
	pcObj, ok := pcRuntimeObj.(xpresource.ProviderConfig)
	if !ok {
		return nil, errors.Errorf("referenced provider config kind %q is not a provider config type %s/%s", configRef.Kind, mg.GetNamespace(), mg.GetName())
	}

	// A real API server's RESTMapper-aware client ignores the namespace for a
	// cluster-scoped kind on its own; the diff server's in-memory client has
	// no RESTMapper and keys its store by an exact (GVK, namespace, name)
	// match, holding a ClusterProviderConfig under an empty namespace. So a
	// namespaced managed resource referencing a ClusterProviderConfig (the
	// default when providerConfigRef is unset) must clear the namespace here
	// itself to resolve it, regardless of the managed resource's own
	// namespace.
	ns := mg.GetNamespace()
	if configRef.Kind == namespacedv1beta1.ClusterProviderConfigKind {
		ns = ""
	}
	if err := crClient.Get(ctx, types.NamespacedName{Name: configRef.Name, Namespace: ns}, pcObj); err != nil {
		return nil, errors.Wrap(err, errGetProviderConfig)
	}

	var pcSpec namespacedv1beta1.ProviderConfigSpec
	switch pc := pcObj.(type) {
	case *namespacedv1beta1.ProviderConfig:
		enrichLocalSecretRefs(pc, mg)
		pcSpec = pc.Spec
	case *namespacedv1beta1.ClusterProviderConfig:
		pcSpec = pc.Spec
	default:
		// TODO(erhan)
		return nil, errors.New("unknown")
	}
	t := xpresource.NewProviderConfigUsageTracker(crClient, &namespacedv1beta1.ProviderConfigUsage{})
	if err := t.Track(ctx, mg); err != nil {
		return nil, errors.Wrap(err, errTrackUsage)
	}
	return &pcSpec, nil
}
