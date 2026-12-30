package main

import (
	"regexp"
	"strings"

	"k8s.io/utils/ptr"

	"github.com/crossplane/function-sdk-go/resource"

	metav1 "dev.upbound.io/models/io/k8s/meta/v1"
)

// The composition resource names, which are also the resources' names and so
// their names in Azure. Changing one deletes the live resource, with the data
// in it, and creates an empty one.
func (in *input) resourceGroupName() resource.Name { return resource.Name(in.name + "-rg") }
func (in *input) containerName() resource.Name     { return resource.Name(in.name + "-container") }

// maxAccountName is where an account's name is cut. Azure allows 24 characters,
// but the accounts that exist were cut to 23.
const maxAccountName = 23

var notInAccountName = regexp.MustCompile(`[^a-z0-9_]`)

func (in *input) accountName() resource.Name {
	name := notInAccountName.ReplaceAllString(strings.ToLower(in.name+"-account"), "")
	return resource.Name(name[:min(len(name), maxAccountName)])
}

func metadata(name resource.Name) *metav1.ObjectMeta {
	return &metav1.ObjectMeta{Name: ptr.To(string(name))}
}

// policies converts the management policies to a model's enum type.
func policies[T ~string](p *parameters) *[]T {
	out := make([]T, len(p.managementPolicies))
	for i, m := range p.managementPolicies {
		out[i] = T(m)
	}
	return &out
}

// providerConfigRef refers to the XR's ProviderConfig, in the type of the model
// it is used in.
func providerConfigRef[T ~struct {
	Kind *string `json:"kind,omitempty"`
	Name *string `json:"name,omitempty"`
}](p *parameters) *T {
	return &T{Kind: ptr.To("ProviderConfig"), Name: p.providerConfigName}
}
