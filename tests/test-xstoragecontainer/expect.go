package main

import (
	"encoding/json"
	"fmt"

	"k8s.io/utils/ptr"

	metav1alpha1 "dev.upbound.io/models/io/upbound/dev/meta/v1alpha1"
	storagev1beta1 "dev.upbound.io/models/io/upbound/m/azure/storage/v1beta1"
	azurev1beta1 "dev.upbound.io/models/io/upbound/m/azure/v1beta1"
)

// A storage is what a StorageContainer is expected to compose.
type storage struct {
	name               string // the StorageContainer's
	account            string // the account's name, spelled out: the function shortens it
	region             string
	resourceGroup      string // an existing one, or empty if one is composed
	managementPolicies []string
	providerConfigName string
}

// defaultStorage is a storage with the defaults of every parameter.
func defaultStorage(name, account string) storage {
	return storage{
		name:               name,
		account:            account,
		region:             "eastus",
		managementPolicies: []string{"*"},
		providerConfigName: "default",
	}
}

// resources are all resources the StorageContainer composes, in the order of its resourceRefs.
func (s storage) resources() []map[string]any {
	var out []map[string]any
	group := s.resourceGroup
	if group == "" {
		group = s.name + "-rg"
		out = append(out, composed(group, azurev1beta1.ResourceGroup{
			APIVersion: ptr.To(azurev1beta1.ResourceGroupAPIVersionazureMUpboundIoV1Beta1),
			Kind:       ptr.To(azurev1beta1.ResourceGroupKindResourceGroup),
			Spec: &azurev1beta1.ResourceGroupSpec{
				ForProvider:        &azurev1beta1.ResourceGroupSpecForProvider{Location: ptr.To(s.region)},
				ManagementPolicies: policies[azurev1beta1.ResourceGroupSpecManagementPoliciesItem](s),
				ProviderConfigRef: &azurev1beta1.ResourceGroupSpecProviderConfigRef{
					Kind: ptr.To("ProviderConfig"), Name: ptr.To(s.providerConfigName),
				},
			},
		}))
	}
	return append(out,
		composed(s.account, storagev1beta1.Account{
			APIVersion: ptr.To(storagev1beta1.AccountAPIVersionstorageAzureMUpboundIoV1Beta1),
			Kind:       ptr.To(storagev1beta1.AccountKindAccount),
			Spec: &storagev1beta1.AccountSpec{
				ForProvider: &storagev1beta1.AccountSpecForProvider{
					AccountKind:            ptr.To("StorageV2"),
					AccountReplicationType: ptr.To("LRS"),
					AccountTier:            ptr.To("Standard"),
					Location:               ptr.To(s.region),
					ResourceGroupName:      ptr.To(group),
				},
				ManagementPolicies: policies[storagev1beta1.AccountSpecManagementPoliciesItem](s),
				ProviderConfigRef: &storagev1beta1.AccountSpecProviderConfigRef{
					Kind: ptr.To("ProviderConfig"), Name: ptr.To(s.providerConfigName),
				},
			},
		}),
		composed(s.name+"-container", storagev1beta1.Container{
			APIVersion: ptr.To(storagev1beta1.ContainerAPIVersionstorageAzureMUpboundIoV1Beta1),
			Kind:       ptr.To(storagev1beta1.ContainerKindContainer),
			Spec: &storagev1beta1.ContainerSpec{
				ForProvider: &storagev1beta1.ContainerSpecForProvider{
					ContainerAccessType: ptr.To("private"),
					StorageAccountNameSelector: &storagev1beta1.ContainerSpecForProviderStorageAccountNameSelector{
						MatchControllerRef: ptr.To(true),
					},
				},
				ManagementPolicies: policies[storagev1beta1.ContainerSpecManagementPoliciesItem](s),
				ProviderConfigRef: &storagev1beta1.ContainerSpecProviderConfigRef{
					Kind: ptr.To("ProviderConfig"), Name: ptr.To(s.providerConfigName),
				},
			},
		}),
	)
}

// resourceRefs are the references to the resources in the StorageContainer. The
// list is compared as a whole, so it also fails on a surplus resource.
func (s storage) resourceRefs() []any {
	var out []any
	for _, r := range s.resources() {
		out = append(out, map[string]any{"apiVersion": r["apiVersion"], "kind": r["kind"], "name": nameOf(r)})
	}
	return out
}

// observedReady are the resources as they are on the control plane once Azure
// has created them. One counts as observed only if spec.crossplane.resourceRefs
// of the StorageContainer names it, it is in the same namespace, and no other
// composite resource owns it.
func (s storage) observedReady(namespace string) []metav1alpha1.CompositionTestSpecExtraResourcesItem {
	const since = "2026-01-01T00:00:00Z"
	var out []metav1alpha1.CompositionTestSpecExtraResourcesItem
	for _, r := range s.resources() {
		out = append(out, metav1alpha1.CompositionTestSpecExtraResourcesItem{
			"apiVersion": r["apiVersion"],
			"kind":       r["kind"],
			"metadata": map[string]any{
				"name":        nameOf(r),
				"namespace":   namespace,
				"annotations": map[string]any{"crossplane.io/composition-resource-name": nameOf(r)},
			},
			"status": map[string]any{"conditions": []any{
				map[string]any{"type": "Ready", "status": "True", "reason": "Available", "lastTransitionTime": since},
				map[string]any{"type": "Synced", "status": "True", "reason": "ReconcileSuccess", "lastTransitionTime": since},
			}},
		})
	}
	return out
}

// composed adds the identity of a composed resource to its model.
//
// The composition resource name equals the name: a change to it makes Crossplane
// replace the resource, with the data in it. No external name is set.
func composed(name string, model any) map[string]any {
	resource := toMap(model)
	resource["metadata"] = map[string]any{
		"name":        name,
		"annotations": map[string]any{"crossplane.io/composition-resource-name": name},
		// Not under annotations: an expression there turns off matching by annotation.
		`(annotations."crossplane.io/external-name" == null)`: true,
	}
	return resource
}

func nameOf(resource map[string]any) any {
	return resource["metadata"].(map[string]any)["name"]
}

// policies converts the management policies to a model's enum type.
func policies[T ~string](s storage) *[]T {
	out := make([]T, len(s.managementPolicies))
	for i, p := range s.managementPolicies {
		out[i] = T(p)
	}
	return &out
}

func toMap(model any) map[string]any {
	var out map[string]any
	bs, err := json.Marshal(model)
	if err == nil {
		err = json.Unmarshal(bs, &out)
	}
	if err != nil {
		panic(fmt.Sprintf("converting %T: %v", model, err))
	}
	return out
}
