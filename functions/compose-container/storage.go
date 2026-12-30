package main

import (
	"k8s.io/utils/ptr"

	"github.com/crossplane/function-sdk-go/resource"

	storagev1beta1 "dev.upbound.io/models/io/upbound/m/azure/storage/v1beta1"
	azurev1beta1 "dev.upbound.io/models/io/upbound/m/azure/v1beta1"
)

// resourceGroup is the resource group of the account, composed only if the XR
// names no existing one.
type resourceGroup struct{ noValidate }

func (resourceGroup) Build(in *input) (built, error) {
	if in.resourceGroup != "" {
		return built{}, nil
	}
	name := in.resourceGroupName()
	resources, err := toComposedResources(map[resource.Name]any{
		name: &azurev1beta1.ResourceGroup{
			APIVersion: ptr.To(azurev1beta1.ResourceGroupAPIVersionazureMUpboundIoV1Beta1),
			Kind:       ptr.To(azurev1beta1.ResourceGroupKindResourceGroup),
			Metadata:   metadata(name),
			Spec: &azurev1beta1.ResourceGroupSpec{
				ManagementPolicies: policies[azurev1beta1.ResourceGroupSpecManagementPoliciesItem](in.parameters),
				ProviderConfigRef:  providerConfigRef[azurev1beta1.ResourceGroupSpecProviderConfigRef](in.parameters),
				ForProvider:        &azurev1beta1.ResourceGroupSpecForProvider{Location: in.region},
			},
		},
	})
	return built{resources: resources}, err
}

// account is the storage account that holds the container.
type account struct{ noValidate }

func (account) Build(in *input) (built, error) {
	group := in.resourceGroup
	if group == "" {
		group = string(in.resourceGroupName())
	}
	name := in.accountName()
	resources, err := toComposedResources(map[resource.Name]any{
		name: &storagev1beta1.Account{
			APIVersion: ptr.To(storagev1beta1.AccountAPIVersionstorageAzureMUpboundIoV1Beta1),
			Kind:       ptr.To(storagev1beta1.AccountKindAccount),
			Metadata:   metadata(name),
			Spec: &storagev1beta1.AccountSpec{
				ManagementPolicies: policies[storagev1beta1.AccountSpecManagementPoliciesItem](in.parameters),
				ProviderConfigRef:  providerConfigRef[storagev1beta1.AccountSpecProviderConfigRef](in.parameters),
				ForProvider: &storagev1beta1.AccountSpecForProvider{
					AccountKind:            ptr.To("StorageV2"),
					AccountReplicationType: ptr.To("LRS"),
					AccountTier:            ptr.To("Standard"),
					Location:               in.region,
					ResourceGroupName:      ptr.To(group),
				},
			},
		},
	})
	return built{resources: resources}, err
}

// container is the private blob container. It finds its account by their common
// owner, the XR.
type container struct{ noValidate }

func (container) Build(in *input) (built, error) {
	name := in.containerName()
	resources, err := toComposedResources(map[resource.Name]any{
		name: &storagev1beta1.Container{
			APIVersion: ptr.To(storagev1beta1.ContainerAPIVersionstorageAzureMUpboundIoV1Beta1),
			Kind:       ptr.To(storagev1beta1.ContainerKindContainer),
			Metadata:   metadata(name),
			Spec: &storagev1beta1.ContainerSpec{
				ManagementPolicies: policies[storagev1beta1.ContainerSpecManagementPoliciesItem](in.parameters),
				ProviderConfigRef:  providerConfigRef[storagev1beta1.ContainerSpecProviderConfigRef](in.parameters),
				ForProvider: &storagev1beta1.ContainerSpecForProvider{
					ContainerAccessType:        ptr.To("private"),
					StorageAccountNameSelector: &storagev1beta1.ContainerSpecForProviderStorageAccountNameSelector{MatchControllerRef: ptr.To(true)},
				},
			},
		},
	})
	return built{resources: resources}, err
}
