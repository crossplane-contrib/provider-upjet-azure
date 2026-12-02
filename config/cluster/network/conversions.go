// SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: CC0-1.0

package network

import (
	"fmt"

	"github.com/crossplane/crossplane-runtime/v2/pkg/fieldpath"
	"github.com/crossplane/upjet/v2/pkg/config"
	"github.com/crossplane/upjet/v2/pkg/config/conversion"
	"github.com/pkg/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
)

const (
	fieldServiceEndpoints  = "serviceEndpoints"
	fieldServiceEndpoint   = "serviceEndpoint"
	fieldService           = "service"
	fieldNetworkIdentifier = "networkIdentifier"
)

type serviceEndpointConversion struct {
	sourceVersion string
	targetVersion string
	sourceField   string
	targetField   string
	convert       func(endpoints []any) ([]any, error)
}

func (c *serviceEndpointConversion) Applicable(src, dst runtime.Object) bool {
	return src.GetObjectKind().GroupVersionKind().Version == c.sourceVersion &&
		dst.GetObjectKind().GroupVersionKind().Version == c.targetVersion
}

func (c *serviceEndpointConversion) ConvertPaved(src, target *fieldpath.Paved) (bool, error) {
	if !c.Applicable(&unstructured.Unstructured{Object: src.UnstructuredContent()},
		&unstructured.Unstructured{Object: target.UnstructuredContent()}) {
		return false, nil
	}
	converted := false
	for _, prefix := range conversion.DefaultPathPrefixes() {
		sourcePath := fmt.Sprintf("%s.%s", prefix, c.sourceField)
		v, err := src.GetValue(sourcePath)
		if fieldpath.IsNotFound(err) {
			continue
		}
		if err != nil {
			return false, errors.Wrapf(err, "cannot get %q from the conversion source object", sourcePath)
		}
		if v == nil {
			continue
		}
		endpoints, ok := v.([]any)
		if !ok {
			return false, errors.Errorf("%q of the conversion source object must be a list, got %T", sourcePath, v)
		}
		out, err := c.convert(endpoints)
		if err != nil {
			return false, errors.Wrapf(err, "cannot convert %q", sourcePath)
		}
		targetPath := fmt.Sprintf("%s.%s", prefix, c.targetField)
		if err := target.SetValue(targetPath, out); err != nil {
			return false, errors.Wrapf(err, "cannot set %q on the conversion target object", targetPath)
		}
		converted = true
	}
	return converted, nil
}

func servicesToEndpoints(services []any) ([]any, error) {
	out := make([]any, 0, len(services))
	for _, s := range services {
		service, ok := s.(string)
		if !ok {
			return nil, errors.Errorf("service endpoint must be a string, got %T", s)
		}
		out = append(out, map[string]any{fieldService: service})
	}
	return out, nil
}

func endpointsToServices(endpoints []any) ([]any, error) {
	out := make([]any, 0, len(endpoints))
	for _, e := range endpoints {
		m, ok := e.(map[string]any)
		if !ok {
			return nil, errors.Errorf("service endpoint must be an object, got %T", e)
		}
		service, _ := m[fieldService].(string)
		out = append(out, service)
	}
	return out, nil
}

func configureSubnetServiceEndpointConversions(r *config.Resource, oldVersion, newVersion string) {
	r.Conversions = append(r.Conversions,
		&serviceEndpointConversion{sourceVersion: oldVersion, targetVersion: newVersion, sourceField: fieldServiceEndpoints, targetField: fieldServiceEndpoint, convert: servicesToEndpoints},
		&serviceEndpointConversion{sourceVersion: newVersion, targetVersion: oldVersion, sourceField: fieldServiceEndpoint, targetField: fieldServiceEndpoints, convert: endpointsToServices},
	)
	for _, prefix := range conversion.DefaultPathPrefixes() {
		path := fmt.Sprintf("%s.%s[*].%s", prefix, fieldServiceEndpoint, fieldNetworkIdentifier)
		r.Conversions = append(r.Conversions,
			conversion.NewNewlyIntroducedFieldConversion(oldVersion, newVersion, path, conversion.FromAnnotation),
			conversion.NewNewlyIntroducedFieldConversion(newVersion, oldVersion, path, conversion.ToAnnotation),
		)
		r.AutoConversionRegistrationOptions.AutoRegisterExcludePaths = append(r.AutoConversionRegistrationOptions.AutoRegisterExcludePaths,
			fmt.Sprintf("%s.%s", prefix, fieldServiceEndpoints),
			fmt.Sprintf("%s.%s", prefix, fieldServiceEndpoint),
		)
	}
}
