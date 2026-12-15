// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package clients

import (
	"context"
	"testing"
	"time"

	rtfake "github.com/crossplane/crossplane-runtime/v2/pkg/resource/fake"
	"github.com/crossplane/crossplane-runtime/v2/pkg/test"
	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/crossplane/upjet/v2/pkg/terraform"
	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfsdk "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfazureclient "github.com/hashicorp/terraform-provider-azurerm/xpprovider"
	"github.com/pkg/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	clusterv1beta1 "github.com/upbound/provider-azure/v3/apis/cluster/v1beta1"
	namespacedv1beta1 "github.com/upbound/provider-azure/v3/apis/namespaced/v1beta1"
)

func Test_armServiceFromPath(t *testing.T) {
	cases := map[string]struct {
		path string
		want string
	}{
		"arm_service_namespace_exists": {
			path: "/subscriptions/sub1/resourceGroups/rg/providers/Microsoft.Compute/virtualMachines/vm",
			want: "Microsoft.Compute",
		},
		"no_arm_service_resource_group": {
			path: "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/my-rg",
			want: "resourceGroups",
		},
		"no_arm_service_resource_group_collection": {
			path: "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups",
			want: "resourceGroups",
		},
		"no_arm_service_subscription": {
			path: "/subscriptions/00000000-0000-0000-0000-000000000000",
			want: "subscriptions",
		},
		"not_valid_arm_service": {
			path: "/some/random/path",
			want: "unknown",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got := armServiceFromPath(tc.path)
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("armServiceFromPath(%q) mismatch (-want +got):\n%s", tc.path, diff)
			}
		})
	}
}

func Test_oidcAuth_tokenFilePath(t *testing.T) {
	subID, tenantID, clientID := "sub", "tenant", "client"
	explicitPath := "/explicit/path/azure-identity-token"
	envPath := "/var/run/secrets/azure/wi/token/azure-identity-token"

	cases := map[string]struct {
		oidcTokenFilePath *string
		envValue          string
		envSet            bool
		want              string
	}{
		"explicit_path_wins_over_env": {
			oidcTokenFilePath: &explicitPath,
			envValue:          envPath,
			envSet:            true,
			want:              explicitPath,
		},
		"env_used_when_no_explicit_path": {
			envValue: envPath,
			envSet:   true,
			want:     envPath,
		},
		"falls_back_to_default_when_env_unset": {
			want: defaultOidcTokenFilePath,
		},
		"falls_back_to_default_when_env_empty": {
			envValue: "",
			envSet:   true,
			want:     defaultOidcTokenFilePath,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if tc.envSet {
				t.Setenv(envAzureFederatedTokenFile, tc.envValue)
			}
			pcSpec := &namespacedv1beta1.ProviderConfigSpec{
				SubscriptionID:    &subID,
				TenantID:          &tenantID,
				ClientID:          &clientID,
				OidcTokenFilePath: tc.oidcTokenFilePath,
			}
			ps := &terraform.Setup{Configuration: terraform.ProviderConfiguration{}}
			if err := oidcAuth(pcSpec, ps); err != nil {
				t.Fatalf("oidcAuth() returned unexpected error: %v", err)
			}
			got, _ := ps.Configuration[keyOidcTokenFilePath].(string)
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("oidc_token_file_path mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func Test_oidcTokenRequestAuth(t *testing.T) {
	subID, tenantID, clientID, environment, empty := "sub", "tenant", "client", "usgovernment", ""
	tokenRequest := func(ref *namespacedv1beta1.ServiceAccountReference) *namespacedv1beta1.OIDCTokenRequestOptions {
		return &namespacedv1beta1.OIDCTokenRequestOptions{
			TokenConfig: namespacedv1beta1.OIDCTokenConfig{Source: tokenSourceServiceAccount, ServiceAccountRef: ref},
		}
	}
	teamA := &namespacedv1beta1.ServiceAccountReference{Name: "provider-azure", Namespace: "team-a", Audience: testAudience}

	type args struct {
		pcSpec     *namespacedv1beta1.ProviderConfigSpec
		requestErr error
	}
	type want struct {
		configuration terraform.ProviderConfiguration
		err           error
	}
	cases := map[string]struct {
		args args
		want want
	}{
		"service_account_token_is_passed_as_the_oidc_token": {
			args: args{
				pcSpec: &namespacedv1beta1.ProviderConfigSpec{
					SubscriptionID: &subID,
					TenantID:       &tenantID,
					ClientID:       &clientID,
					Credentials:    namespacedv1beta1.ProviderCredentials{Source: credentialsSourceOIDCTokenRequest, OIDCTokenRequest: tokenRequest(teamA)},
				},
			},
			want: want{
				configuration: terraform.ProviderConfiguration{
					keyOidcToken:              "token-0",
					keyUseOIDC:                "true",
					keySubscriptionID:         subID,
					keyTenantID:               tenantID,
					keyClientID:               clientID,
					keyClientSecret:           "",
					keyClientSecretFilePath:   "",
					keyClientCert:             "",
					keyClientCertPath:         "",
					keyClientIDFilePath:       "",
					keyOidcTokenFilePath:      "",
					keyUseAKSWorkloadIdentity: "false",
				},
			},
		},
		"environment_is_forwarded": {
			args: args{
				pcSpec: &namespacedv1beta1.ProviderConfigSpec{
					SubscriptionID: &subID,
					TenantID:       &tenantID,
					ClientID:       &clientID,
					Environment:    &environment,
					Credentials:    namespacedv1beta1.ProviderCredentials{Source: credentialsSourceOIDCTokenRequest, OIDCTokenRequest: tokenRequest(teamA)},
				},
			},
			want: want{
				configuration: terraform.ProviderConfiguration{
					keyOidcToken:              "token-0",
					keyUseOIDC:                "true",
					keySubscriptionID:         subID,
					keyTenantID:               tenantID,
					keyClientID:               clientID,
					keyEnvironment:            environment,
					keyClientSecret:           "",
					keyClientSecretFilePath:   "",
					keyClientCert:             "",
					keyClientCertPath:         "",
					keyClientIDFilePath:       "",
					keyOidcTokenFilePath:      "",
					keyUseAKSWorkloadIdentity: "false",
				},
			},
		},
		"subscription_id_is_required": {
			args: args{
				pcSpec: &namespacedv1beta1.ProviderConfigSpec{
					TenantID:    &tenantID,
					ClientID:    &clientID,
					Credentials: namespacedv1beta1.ProviderCredentials{Source: credentialsSourceOIDCTokenRequest, OIDCTokenRequest: tokenRequest(teamA)},
				},
			},
			want: want{
				configuration: terraform.ProviderConfiguration{},
				err:           errors.New(errSubscriptionIDNotSet),
			},
		},
		"tenant_id_is_required": {
			args: args{
				pcSpec: &namespacedv1beta1.ProviderConfigSpec{
					SubscriptionID: &subID,
					TenantID:       &empty,
					ClientID:       &clientID,
					Credentials:    namespacedv1beta1.ProviderCredentials{Source: credentialsSourceOIDCTokenRequest, OIDCTokenRequest: tokenRequest(teamA)},
				},
			},
			want: want{
				configuration: terraform.ProviderConfiguration{},
				err:           errors.New(errTenantIDNotSet),
			},
		},
		"client_id_is_required": {
			args: args{
				pcSpec: &namespacedv1beta1.ProviderConfigSpec{
					SubscriptionID: &subID,
					TenantID:       &tenantID,
					Credentials:    namespacedv1beta1.ProviderCredentials{Source: credentialsSourceOIDCTokenRequest, OIDCTokenRequest: tokenRequest(teamA)},
				},
			},
			want: want{
				configuration: terraform.ProviderConfiguration{},
				err:           errors.New(errClientIDNotSet),
			},
		},
		"token_request_options_are_required": {
			args: args{
				pcSpec: &namespacedv1beta1.ProviderConfigSpec{
					SubscriptionID: &subID,
					TenantID:       &tenantID,
					ClientID:       &clientID,
					Credentials:    namespacedv1beta1.ProviderCredentials{Source: credentialsSourceOIDCTokenRequest},
				},
			},
			want: want{
				configuration: terraform.ProviderConfiguration{},
				err:           errors.New(errTokenRequestNotSet),
			},
		},
		"unknown_token_source_is_rejected": {
			args: args{
				pcSpec: &namespacedv1beta1.ProviderConfigSpec{
					SubscriptionID: &subID,
					TenantID:       &tenantID,
					ClientID:       &clientID,
					Credentials: namespacedv1beta1.ProviderCredentials{
						Source: credentialsSourceOIDCTokenRequest,
						OIDCTokenRequest: &namespacedv1beta1.OIDCTokenRequestOptions{
							TokenConfig: namespacedv1beta1.OIDCTokenConfig{Source: xpv2.CredentialsSourceSecret},
						},
					},
				},
			},
			want: want{
				configuration: terraform.ProviderConfiguration{},
				err:           errors.Errorf(errFmtTokenSource, xpv2.CredentialsSourceSecret),
			},
		},
		"failed_token_request_configures_nothing": {
			args: args{
				pcSpec: &namespacedv1beta1.ProviderConfigSpec{
					SubscriptionID: &subID,
					TenantID:       &tenantID,
					ClientID:       &clientID,
					Credentials:    namespacedv1beta1.ProviderCredentials{Source: credentialsSourceOIDCTokenRequest, OIDCTokenRequest: tokenRequest(teamA)},
				},
				requestErr: errBoom,
			},
			want: want{
				configuration: terraform.ProviderConfiguration{},
				err:           errors.Wrap(errors.Wrapf(errBoom, errFmtCreateTokenRequest, "team-a", "provider-azure"), errGetOIDCToken),
			},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			issuer := &tokenIssuer{now: time.Now, lifetime: time.Hour}
			if tc.args.requestErr != nil {
				issuer.errs = map[int]error{0: tc.args.requestErr}
			}
			ps := &terraform.Setup{Configuration: terraform.ProviderConfiguration{}}

			err := oidcTokenRequestAuth(context.Background(), tc.args.pcSpec, ps, issuer.client(), newServiceAccountTokenCache())
			if diff := cmp.Diff(tc.want.err, err, test.EquateErrors()); diff != "" {
				t.Errorf("oidcTokenRequestAuth() error mismatch (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(tc.want.configuration, ps.Configuration); diff != "" {
				t.Errorf("provider configuration mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

// Test_oidcTokenRequestAuth_ambientCredentials covers the arguments that the
// Terraform provider reads from the provider pod's environment when its
// configuration doesn't set them. A client secret or certificate found there
// would be used instead of the ServiceAccount token, and a token or client ID
// file would be compared with the configured values.
func Test_oidcTokenRequestAuth_ambientCredentials(t *testing.T) {
	t.Setenv("ARM_CLIENT_SECRET", "ambient-secret")
	t.Setenv("ARM_CLIENT_SECRET_FILE_PATH", "/ambient/client-secret")
	t.Setenv("ARM_CLIENT_CERTIFICATE", "YW1iaWVudA==")
	t.Setenv("ARM_CLIENT_CERTIFICATE_PATH", "/ambient/client-certificate.pfx")
	t.Setenv("ARM_CLIENT_ID_FILE_PATH", "/ambient/client-id")
	t.Setenv("ARM_OIDC_TOKEN_FILE_PATH", "/ambient/token")
	t.Setenv("ARM_USE_AKS_WORKLOAD_IDENTITY", "true")

	p, err := tfazureclient.GetProviderSchema(context.Background())
	if err != nil {
		t.Fatalf("cannot get the Terraform provider schema: %v", err)
	}
	subID, tenantID, clientID := "sub", "tenant", "client"
	pcSpec := &namespacedv1beta1.ProviderConfigSpec{
		SubscriptionID: &subID,
		TenantID:       &tenantID,
		ClientID:       &clientID,
		Credentials: namespacedv1beta1.ProviderCredentials{
			Source: credentialsSourceOIDCTokenRequest,
			OIDCTokenRequest: &namespacedv1beta1.OIDCTokenRequestOptions{
				TokenConfig: namespacedv1beta1.OIDCTokenConfig{
					Source:            tokenSourceServiceAccount,
					ServiceAccountRef: &namespacedv1beta1.ServiceAccountReference{Name: "provider-azure", Namespace: "team-a", Audience: testAudience},
				},
			},
		},
	}

	type args struct {
		configure func(ps *terraform.Setup) error
	}
	type want struct {
		arguments map[string]any
	}
	cases := map[string]struct {
		args args
		want want
	}{
		"unset_arguments_default_from_the_environment": {
			args: args{configure: func(*terraform.Setup) error { return nil }},
			want: want{arguments: map[string]any{
				keyClientSecret:           "ambient-secret",
				keyClientSecretFilePath:   "/ambient/client-secret",
				keyClientCert:             "YW1iaWVudA==",
				keyClientCertPath:         "/ambient/client-certificate.pfx",
				keyClientIDFilePath:       "/ambient/client-id",
				keyOidcTokenFilePath:      "/ambient/token",
				keyUseAKSWorkloadIdentity: true,
			}},
		},
		"oidc_token_request_ignores_the_environment": {
			args: args{configure: func(ps *terraform.Setup) error {
				issuer := &tokenIssuer{now: time.Now, lifetime: time.Hour}
				return oidcTokenRequestAuth(context.Background(), pcSpec, ps, issuer.client(), newServiceAccountTokenCache())
			}},
			want: want{arguments: map[string]any{
				keyClientSecret:           "",
				keyClientSecretFilePath:   "",
				keyClientCert:             "",
				keyClientCertPath:         "",
				keyClientIDFilePath:       "",
				keyOidcTokenFilePath:      "",
				keyUseAKSWorkloadIdentity: false,
			}},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			ps := &terraform.Setup{Configuration: terraform.ProviderConfiguration{}}
			if err := tc.args.configure(ps); err != nil {
				t.Fatalf("cannot prepare the provider configuration: %v", err)
			}

			// The same steps schema.Provider.Configure takes to read its
			// arguments, without building the Azure clients.
			sm := schema.InternalMap(p.Schema)
			diff, err := sm.Diff(context.Background(), nil, &tfsdk.ResourceConfig{Config: ps.Configuration}, nil, nil, true)
			if err != nil {
				t.Fatalf("cannot diff the provider configuration: %v", err)
			}
			data, err := sm.Data(nil, diff)
			if err != nil {
				t.Fatalf("cannot read the provider configuration: %v", err)
			}
			got := map[string]any{}
			for key := range tc.want.arguments {
				got[key] = data.Get(key)
			}
			if diff := cmp.Diff(tc.want.arguments, got); diff != "" {
				t.Errorf("provider arguments mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

// TestResolveProviderConfigServiceAccountNamespace covers the namespace that a
// ServiceAccount token is requested in. The fake client doesn't run the CRD
// validation, so the namespaced ProviderConfig below can carry a namespace
// that the API server would reject.
func TestResolveProviderConfigServiceAccountNamespace(t *testing.T) {
	const mrNamespace = "team-a"

	scheme := runtime.NewScheme()
	if err := namespacedv1beta1.SchemeBuilder.AddToScheme(scheme); err != nil {
		t.Fatalf("cannot build the test scheme: %v", err)
	}
	credentials := func(saNamespace string) namespacedv1beta1.ProviderCredentials {
		return namespacedv1beta1.ProviderCredentials{
			Source: credentialsSourceOIDCTokenRequest,
			OIDCTokenRequest: &namespacedv1beta1.OIDCTokenRequestOptions{
				TokenConfig: namespacedv1beta1.OIDCTokenConfig{
					Source:            tokenSourceServiceAccount,
					ServiceAccountRef: &namespacedv1beta1.ServiceAccountReference{Name: "provider-azure", Namespace: saNamespace, Audience: testAudience},
				},
			},
		}
	}

	type args struct {
		kind        string
		saNamespace string
	}
	type want struct {
		ref *namespacedv1beta1.ServiceAccountReference
	}
	cases := map[string]struct {
		args args
		want want
	}{
		"namespaced_provider_config_uses_the_resource_namespace": {
			args: args{kind: namespacedv1beta1.ProviderConfigKind},
			want: want{ref: &namespacedv1beta1.ServiceAccountReference{Name: "provider-azure", Namespace: mrNamespace, Audience: testAudience}},
		},
		"namespaced_provider_config_overrides_another_namespace": {
			args: args{kind: namespacedv1beta1.ProviderConfigKind, saNamespace: "team-b"},
			want: want{ref: &namespacedv1beta1.ServiceAccountReference{Name: "provider-azure", Namespace: mrNamespace, Audience: testAudience}},
		},
		"cluster_provider_config_keeps_its_namespace": {
			args: args{kind: namespacedv1beta1.ClusterProviderConfigKind, saNamespace: "identities"},
			want: want{ref: &namespacedv1beta1.ServiceAccountReference{Name: "provider-azure", Namespace: "identities", Audience: testAudience}},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			crClient := fake.NewClientBuilder().WithScheme(scheme).WithObjects(
				&namespacedv1beta1.ClusterProviderConfig{
					ObjectMeta: metav1.ObjectMeta{Name: "default"},
					Spec:       namespacedv1beta1.ProviderConfigSpec{Credentials: credentials(tc.args.saNamespace)},
				},
				&namespacedv1beta1.ProviderConfig{
					ObjectMeta: metav1.ObjectMeta{Name: "default", Namespace: mrNamespace},
					Spec:       namespacedv1beta1.ProviderConfigSpec{Credentials: credentials(tc.args.saNamespace)},
				},
			).Build()
			mg := &rtfake.ModernManaged{
				ObjectMeta: metav1.ObjectMeta{Name: "example", Namespace: mrNamespace, UID: "test-uid"},
			}
			mg.SetProviderConfigReference(&xpv2.ProviderConfigReference{Kind: tc.args.kind, Name: "default"})

			got, err := resolveProviderConfigModern(context.Background(), crClient, mg)
			if err != nil {
				t.Fatalf("resolveProviderConfigModern() returned unexpected error: %v", err)
			}
			if got.Credentials.OIDCTokenRequest == nil {
				t.Fatal("resolved provider config has no oidcTokenRequest")
			}
			if diff := cmp.Diff(tc.want.ref, got.Credentials.OIDCTokenRequest.TokenConfig.ServiceAccountRef); diff != "" {
				t.Errorf("resolved ServiceAccount reference mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

// Test_legacyToModernProviderConfigSpec covers the conversion that lets the
// legacy cluster-scoped ProviderConfig use the credential sources of the
// modern kinds.
func Test_legacyToModernProviderConfigSpec(t *testing.T) {
	subID, tenantID, clientID := "sub", "tenant", "client"

	type args struct {
		pc *clusterv1beta1.ProviderConfig
	}
	type want struct {
		spec *namespacedv1beta1.ProviderConfigSpec
	}
	cases := map[string]struct {
		args args
		want want
	}{
		"oidc_token_request_is_preserved": {
			args: args{
				pc: &clusterv1beta1.ProviderConfig{
					Spec: clusterv1beta1.ProviderConfigSpec{
						SubscriptionID: &subID,
						TenantID:       &tenantID,
						ClientID:       &clientID,
						Credentials: clusterv1beta1.ProviderCredentials{
							Source: credentialsSourceOIDCTokenRequest,
							OIDCTokenRequest: &clusterv1beta1.OIDCTokenRequestOptions{
								TokenConfig: clusterv1beta1.OIDCTokenConfig{
									Source:            tokenSourceServiceAccount,
									ServiceAccountRef: &clusterv1beta1.ServiceAccountReference{Name: "provider-azure", Namespace: "team-a", Audience: testAudience},
								},
							},
						},
					},
				},
			},
			want: want{
				spec: &namespacedv1beta1.ProviderConfigSpec{
					SubscriptionID: &subID,
					TenantID:       &tenantID,
					ClientID:       &clientID,
					Credentials: namespacedv1beta1.ProviderCredentials{
						Source: credentialsSourceOIDCTokenRequest,
						OIDCTokenRequest: &namespacedv1beta1.OIDCTokenRequestOptions{
							TokenConfig: namespacedv1beta1.OIDCTokenConfig{
								Source:            tokenSourceServiceAccount,
								ServiceAccountRef: &namespacedv1beta1.ServiceAccountReference{Name: "provider-azure", Namespace: "team-a", Audience: testAudience},
							},
						},
					},
				},
			},
		},
		"nil_provider_config_converts_to_nil": {},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := legacyToModernProviderConfigSpec(tc.args.pc)
			if err != nil {
				t.Fatalf("legacyToModernProviderConfigSpec() returned unexpected error: %v", err)
			}
			if diff := cmp.Diff(tc.want.spec, got); diff != "" {
				t.Errorf("converted spec mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

// TestResolveProviderConfigModern covers which namespace a modern managed
// resource's ProviderConfig is looked up in.
//
// The ClusterProviderConfig case is the one that matters. It is the default
// when a managed resource sets no providerConfigRef, and it is cluster scoped,
// so it must resolve from a namespaced managed resource in any namespace. That
// is not automatic for the diff server: its in-memory client keys its store by
// an *exact* (GVK, namespace, name) match and holds the cluster-scoped object
// under an empty namespace. A real API server's RESTMapper-aware client hides
// this, which is why it needs a test here.
//
// rtfake.ModernManaged stands in for a generated managed resource on purpose:
// internal/clients is compiled into every one of the provider's per-family
// binaries, so importing a specific resource family's API package here would
// point the dependency the wrong way. For the same reason the scheme is built
// from the shared ProviderConfig API group alone.
func TestResolveProviderConfigModern(t *testing.T) {
	const (
		mrNamespace     = "team-a"
		clusterSubID    = "cluster-sub"
		namespacedSubID = "namespaced-sub"
	)

	scheme := runtime.NewScheme()
	if err := namespacedv1beta1.SchemeBuilder.AddToScheme(scheme); err != nil {
		t.Fatalf("cannot build the test scheme: %v", err)
	}

	cases := map[string]struct {
		kind    string
		wantSub string
		wantErr bool
	}{
		"cluster_scoped_resolves_from_a_namespaced_resource": {
			kind:    namespacedv1beta1.ClusterProviderConfigKind,
			wantSub: clusterSubID,
		},
		"namespaced_resolves_from_the_resource_own_namespace": {
			kind:    namespacedv1beta1.ProviderConfigKind,
			wantSub: namespacedSubID,
		},
		"unknown_kind_is_rejected": {
			kind:    "NoSuchProviderConfig",
			wantErr: true,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			clusterSub, namespacedSub := clusterSubID, namespacedSubID
			crClient := fake.NewClientBuilder().WithScheme(scheme).WithObjects(
				&namespacedv1beta1.ClusterProviderConfig{
					ObjectMeta: metav1.ObjectMeta{Name: "default"},
					Spec:       namespacedv1beta1.ProviderConfigSpec{SubscriptionID: &clusterSub},
				},
				&namespacedv1beta1.ProviderConfig{
					ObjectMeta: metav1.ObjectMeta{Name: "default", Namespace: mrNamespace},
					Spec:       namespacedv1beta1.ProviderConfigSpec{SubscriptionID: &namespacedSub},
				},
			).Build()

			mg := &rtfake.ModernManaged{
				ObjectMeta: metav1.ObjectMeta{Name: "example", Namespace: mrNamespace, UID: "test-uid"},
			}
			mg.SetProviderConfigReference(&xpv2.ProviderConfigReference{Kind: tc.kind, Name: "default"})

			got, err := resolveProviderConfigModern(context.Background(), crClient, mg)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected resolving provider config kind %q to fail", tc.kind)
				}
				return
			}
			if err != nil {
				t.Fatalf("resolveProviderConfigModern() returned unexpected error: %v", err)
			}
			if got.SubscriptionID == nil {
				t.Fatal("resolved provider config has no subscription ID, the wrong object was fetched")
			}
			if diff := cmp.Diff(tc.wantSub, *got.SubscriptionID); diff != "" {
				t.Errorf("resolved the wrong provider config (-want +got):\n%s", diff)
			}
		})
	}
}
