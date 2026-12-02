// SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: CC0-1.0

package network

import (
	"testing"

	"github.com/crossplane/crossplane-runtime/v2/pkg/fieldpath"
	"github.com/crossplane/upjet/v2/pkg/config"
	"github.com/google/go-cmp/cmp"
)

const (
	testOldVersion = "v1beta1"
	testNewVersion = "v1beta2"
	testGroup      = "network.azure.m.upbound.io"
)

func testSubnetObject(version string, forProvider, initProvider map[string]any) map[string]any {
	return map[string]any{
		"apiVersion": testGroup + "/" + version,
		"kind":       "Subnet",
		"spec": map[string]any{
			"forProvider":  forProvider,
			"initProvider": initProvider,
		},
	}
}

func TestServiceEndpointConversion(t *testing.T) {
	cases := map[string]struct {
		reason      string
		source      map[string]any
		target      map[string]any
		conversion  *serviceEndpointConversion
		wantConvert bool
		wantTarget  map[string]any
		wantErr     bool
	}{
		"ForProviderStringsToObjects": {
			reason: "Service names in forProvider must become service objects.",
			source: testSubnetObject(testOldVersion,
				map[string]any{"serviceEndpoints": []any{"Microsoft.Storage", "Microsoft.Sql"}},
				map[string]any{}),
			target: testSubnetObject(testNewVersion,
				map[string]any{},
				map[string]any{}),
			conversion: &serviceEndpointConversion{
				sourceVersion: testOldVersion, targetVersion: testNewVersion,
				sourceField: fieldServiceEndpoints, targetField: fieldServiceEndpoint,
				convert: servicesToEndpoints,
			},
			wantConvert: true,
			wantTarget: testSubnetObject(testNewVersion,
				map[string]any{"serviceEndpoint": []any{
					map[string]any{"service": "Microsoft.Storage"},
					map[string]any{"service": "Microsoft.Sql"},
				}},
				map[string]any{}),
		},
		"InitProviderEmptyListToEmptyList": {
			reason: "An empty initProvider list must survive as an empty list, not disappear.",
			source: testSubnetObject(testOldVersion,
				map[string]any{},
				map[string]any{"serviceEndpoints": []any{}}),
			target: testSubnetObject(testNewVersion,
				map[string]any{},
				map[string]any{}),
			conversion: &serviceEndpointConversion{
				sourceVersion: testOldVersion, targetVersion: testNewVersion,
				sourceField: fieldServiceEndpoints, targetField: fieldServiceEndpoint,
				convert: servicesToEndpoints,
			},
			wantConvert: true,
			wantTarget: testSubnetObject(testNewVersion,
				map[string]any{},
				map[string]any{"serviceEndpoint": []any{}}),
		},
		"ForProviderObjectsToStrings": {
			reason: "Service objects in forProvider must become service names, dropping networkIdentifier.",
			source: testSubnetObject(testNewVersion,
				map[string]any{"serviceEndpoint": []any{
					map[string]any{"service": "Microsoft.Storage", "networkIdentifier": "/subscriptions/0000/resourceGroups/rg/providers/Microsoft.Network/virtualNetworks/vnet/subnets/snet"},
					map[string]any{"service": "Microsoft.Sql"},
				}},
				map[string]any{}),
			target: testSubnetObject(testOldVersion,
				map[string]any{},
				map[string]any{}),
			conversion: &serviceEndpointConversion{
				sourceVersion: testNewVersion, targetVersion: testOldVersion,
				sourceField: fieldServiceEndpoint, targetField: fieldServiceEndpoints,
				convert: endpointsToServices,
			},
			wantConvert: true,
			wantTarget: testSubnetObject(testOldVersion,
				map[string]any{"serviceEndpoints": []any{"Microsoft.Storage", "Microsoft.Sql"}},
				map[string]any{}),
		},
		"InitProviderEmptyObjectsToEmptyStrings": {
			reason: "An empty initProvider object list must become an empty string list.",
			source: testSubnetObject(testNewVersion,
				map[string]any{},
				map[string]any{"serviceEndpoint": []any{}}),
			target: testSubnetObject(testOldVersion,
				map[string]any{},
				map[string]any{}),
			conversion: &serviceEndpointConversion{
				sourceVersion: testNewVersion, targetVersion: testOldVersion,
				sourceField: fieldServiceEndpoint, targetField: fieldServiceEndpoints,
				convert: endpointsToServices,
			},
			wantConvert: true,
			wantTarget: testSubnetObject(testOldVersion,
				map[string]any{},
				map[string]any{"serviceEndpoints": []any{}}),
		},
		"ObjectWithoutServiceKeepsPosition": {
			reason: "An endpoint without a service must still produce one entry, so annotation entries stay aligned.",
			source: testSubnetObject(testNewVersion,
				map[string]any{"serviceEndpoint": []any{
					map[string]any{"networkIdentifier": "/subscriptions/0000/id"},
					map[string]any{"service": "Microsoft.Sql"},
				}},
				map[string]any{}),
			target: testSubnetObject(testOldVersion,
				map[string]any{},
				map[string]any{}),
			conversion: &serviceEndpointConversion{
				sourceVersion: testNewVersion, targetVersion: testOldVersion,
				sourceField: fieldServiceEndpoint, targetField: fieldServiceEndpoints,
				convert: endpointsToServices,
			},
			wantConvert: true,
			wantTarget: testSubnetObject(testOldVersion,
				map[string]any{"serviceEndpoints": []any{"", "Microsoft.Sql"}},
				map[string]any{}),
		},
		"MissingFieldIsNoOp": {
			reason: "An object without the source field must convert nothing and report no conversion.",
			source: testSubnetObject(testOldVersion,
				map[string]any{},
				map[string]any{}),
			target: testSubnetObject(testNewVersion,
				map[string]any{},
				map[string]any{}),
			conversion: &serviceEndpointConversion{
				sourceVersion: testOldVersion, targetVersion: testNewVersion,
				sourceField: fieldServiceEndpoints, targetField: fieldServiceEndpoint,
				convert: servicesToEndpoints,
			},
			wantConvert: false,
			wantTarget: testSubnetObject(testNewVersion,
				map[string]any{},
				map[string]any{}),
		},
		"NilFieldIsNoOp": {
			reason: "A null source field must convert nothing, like the unset list fields the overrides keep.",
			source: testSubnetObject(testOldVersion,
				map[string]any{"serviceEndpoints": nil},
				map[string]any{}),
			target: testSubnetObject(testNewVersion,
				map[string]any{},
				map[string]any{}),
			conversion: &serviceEndpointConversion{
				sourceVersion: testOldVersion, targetVersion: testNewVersion,
				sourceField: fieldServiceEndpoints, targetField: fieldServiceEndpoint,
				convert: servicesToEndpoints,
			},
			wantConvert: false,
			wantTarget: testSubnetObject(testNewVersion,
				map[string]any{},
				map[string]any{}),
		},
		"WrongVersionPairIsNoOp": {
			reason: "The conversion must not run for a version pair it was not built for.",
			source: testSubnetObject(testNewVersion,
				map[string]any{"serviceEndpoints": []any{"Microsoft.Storage"}},
				map[string]any{}),
			target: testSubnetObject(testOldVersion,
				map[string]any{},
				map[string]any{}),
			conversion: &serviceEndpointConversion{
				sourceVersion: testOldVersion, targetVersion: testNewVersion,
				sourceField: fieldServiceEndpoints, targetField: fieldServiceEndpoint,
				convert: servicesToEndpoints,
			},
			wantConvert: false,
			wantTarget: testSubnetObject(testOldVersion,
				map[string]any{},
				map[string]any{}),
		},
		"NonListFieldErrors": {
			reason: "A source field that is not a list must fail instead of converting silently.",
			source: testSubnetObject(testOldVersion,
				map[string]any{"serviceEndpoints": "Microsoft.Storage"},
				map[string]any{}),
			target: testSubnetObject(testNewVersion,
				map[string]any{},
				map[string]any{}),
			conversion: &serviceEndpointConversion{
				sourceVersion: testOldVersion, targetVersion: testNewVersion,
				sourceField: fieldServiceEndpoints, targetField: fieldServiceEndpoint,
				convert: servicesToEndpoints,
			},
			wantErr: true,
		},
		"NonStringEntryErrors": {
			reason: "A service name that is not a string must fail instead of converting silently.",
			source: testSubnetObject(testOldVersion,
				map[string]any{"serviceEndpoints": []any{42}},
				map[string]any{}),
			target: testSubnetObject(testNewVersion,
				map[string]any{},
				map[string]any{}),
			conversion: &serviceEndpointConversion{
				sourceVersion: testOldVersion, targetVersion: testNewVersion,
				sourceField: fieldServiceEndpoints, targetField: fieldServiceEndpoint,
				convert: servicesToEndpoints,
			},
			wantErr: true,
		},
		"NonObjectEntryErrors": {
			reason: "A service endpoint that is not an object must fail instead of converting silently.",
			source: testSubnetObject(testNewVersion,
				map[string]any{"serviceEndpoint": []any{"Microsoft.Storage"}},
				map[string]any{}),
			target: testSubnetObject(testOldVersion,
				map[string]any{},
				map[string]any{}),
			conversion: &serviceEndpointConversion{
				sourceVersion: testNewVersion, targetVersion: testOldVersion,
				sourceField: fieldServiceEndpoint, targetField: fieldServiceEndpoints,
				convert: endpointsToServices,
			},
			wantErr: true,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			converted, err := tc.conversion.ConvertPaved(fieldpath.Pave(tc.source), fieldpath.Pave(tc.target))
			if tc.wantErr {
				if err == nil {
					t.Fatalf("ConvertPaved(%s): expected an error, got none", tc.reason)
				}
				return
			}
			if err != nil {
				t.Fatalf("ConvertPaved(%s): unexpected error: %s", tc.reason, err)
			}
			if converted != tc.wantConvert {
				t.Fatalf("ConvertPaved(%s): converted = %v, want %v", tc.reason, converted, tc.wantConvert)
			}
			if diff := cmp.Diff(tc.wantTarget, tc.target); diff != "" {
				t.Fatalf("ConvertPaved(%s): target mismatch (-want, +got):\n%s", tc.reason, diff)
			}
		})
	}
}

func TestConfigureSubnetServiceEndpointConversions(t *testing.T) {
	r := &config.Resource{}
	configureSubnetServiceEndpointConversions(r, testOldVersion, testNewVersion)
	if got, want := len(r.Conversions), 8; got != want {
		t.Fatalf("configureSubnetServiceEndpointConversions: registered %d conversions, want %d", got, want)
	}
	wantExclude := []string{
		"spec.forProvider.serviceEndpoints",
		"spec.forProvider.serviceEndpoint",
		"spec.initProvider.serviceEndpoints",
		"spec.initProvider.serviceEndpoint",
		"status.atProvider.serviceEndpoints",
		"status.atProvider.serviceEndpoint",
	}
	if diff := cmp.Diff(wantExclude, r.AutoConversionRegistrationOptions.AutoRegisterExcludePaths); diff != "" {
		t.Fatalf("configureSubnetServiceEndpointConversions: exclude paths mismatch (-want, +got):\n%s", diff)
	}
}
