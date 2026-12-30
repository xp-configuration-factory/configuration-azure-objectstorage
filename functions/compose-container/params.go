package main

import (
	"k8s.io/utils/ptr"

	"github.com/crossplane/function-sdk-go/errors"

	platformazurev1 "dev.upbound.io/models/io/upbound/platform/azure/v1"
)

// parameters are the XR's spec.parameters. The API server has filled in the
// defaults; region and providerConfigName are passed on as they are, an empty
// string included.
type parameters struct {
	region             *string
	resourceGroup      string   // an existing one, or empty to compose one
	managementPolicies []string // never empty
	providerConfigName *string
}

func parseParameters(xr *platformazurev1.StorageContainer) (*parameters, error) {
	if xr.Spec == nil || xr.Spec.Parameters == nil {
		return nil, errors.New("required but not set: spec.parameters (set it to {} for the defaults)")
	}
	in := xr.Spec.Parameters
	p := &parameters{
		region:             in.Region,
		resourceGroup:      ptr.Deref(in.ResourceGroup, ""),
		providerConfigName: in.ProviderConfigName,
	}
	for _, m := range ptr.Deref(in.ManagementPolicies, nil) {
		p.managementPolicies = append(p.managementPolicies, string(m))
	}
	// An empty list would leave the provider nothing to do.
	if len(p.managementPolicies) == 0 {
		p.managementPolicies = []string{"*"}
	}
	return p, nil
}
