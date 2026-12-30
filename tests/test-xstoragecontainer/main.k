import models.io.upbound.dev.meta.v1alpha1 as metav1alpha1

_baseSpec = {
    compositionPath: "apis/storagecontainers/composition.yaml"
    xrdPath: "apis/storagecontainers/definition.yaml"
    timeoutSeconds: 120
    validate: False
}

_storageContainer = lambda name: str, namespace: str, parameters: {str:any} -> {str:any} {
    {
        apiVersion = "azure.platform.upbound.io/v1"
        kind = "StorageContainer"
        metadata = {name = name, namespace = namespace}
        spec.parameters = parameters
    }
}

# The expectations are plain dicts, not models, for two reasons. A key in parentheses is an expression on the rendered
# object, which is how a test asserts that a field is absent, and a model can't hold it. And a model adds its own
# defaults to an expectation, so what is asserted would not be what is written here.
_composed = lambda apiVersion: str, kind: str, name: str -> {str:any} {
    {
        apiVersion = apiVersion
        kind = kind
        metadata = {
            name = name
            annotations = {"crossplane.io/composition-resource-name" = name}
            "(annotations.\"crossplane.io/external-name\" == null)" = True
        }
    }
}
_resourceGroup = lambda name: str -> {str:any} {
    _composed("azure.m.upbound.io/v1beta1", "ResourceGroup", name)
}
_account = lambda name: str -> {str:any} {
    _composed("storage.azure.m.upbound.io/v1beta1", "Account", name)
}
_container = lambda name: str -> {str:any} {
    _composed("storage.azure.m.upbound.io/v1beta1", "Container", name)
}

_resourceGroupSpec = lambda region: str -> {str:any} {
    {spec.forProvider = {location = region}}
}
_accountSpec = lambda region: str, resourceGroup: str -> {str:any} {
    {
        spec.forProvider = {
            accountKind = "StorageV2"
            accountReplicationType = "LRS"
            accountTier = "Standard"
            location = region
            resourceGroupName = resourceGroup
        }
    }
}
_containerSpec = {
    spec.forProvider = {
        containerAccessType = "private"
        storageAccountNameSelector = {matchControllerRef = True}
    }
}

# What every composed resource gets from the StorageContainer.
_common = lambda managementPolicies: [str], providerConfigName: str -> {str:any} {
    {
        spec: {
            managementPolicies = managementPolicies
            providerConfigRef = {kind = "ProviderConfig", name = providerConfigName}
        }
    }
}
_commonDefaults = _common(["*"], "default")

# The list is compared as a whole, so it also fails on a resource that shouldn't be there.
_resourceRefs = lambda resources: [{str:any}] -> {str:any} {
    {
        spec: {
            crossplane.resourceRefs = [
                {apiVersion = r.apiVersion, kind = r.kind, name = r.metadata.name} for r in resources
            ]
        }
    }
}

_readiness = _storageContainer("readiness", "team-a", {region = "westeurope"})
_readinessResources = [
    _resourceGroup("readiness-rg")
    _account("readinessaccount")
    _container("readiness-container")
]

# A composed resource as it is on the control plane. It counts as observed only if spec.crossplane.resourceRefs of the
# StorageContainer names it, it is in the same namespace, and no other composite resource owns it.
_observedReady = lambda apiVersion: str, kind: str, name: str -> {str:any} {
    {
        apiVersion = apiVersion
        kind = kind
        metadata = {
            name = name
            namespace = "team-a"
            annotations = {"crossplane.io/composition-resource-name" = name}
        }
        status.conditions = [
            {type = "Ready", status = "True", reason = "Available", lastTransitionTime = "2026-01-01T00:00:00Z"}
            {type = "Synced", status = "True", reason = "ReconcileSuccess", lastTransitionTime = "2026-01-01T00:00:00Z"}
        ]
    }
}

_items = [
    metav1alpha1.CompositionTest {
        metadata.name = "test-storagecontainer-create-rg"
        spec = {
            **_baseSpec
            xrPath: "examples/storagecontainer/storagecontainer.yaml"
            assertResources: [
                _storageContainer("ref-azure-storagecontainer", "default", {
                    managementPolicies = ["*"]
                    providerConfigName = "default"
                    region = "eastus"
                }) | _resourceRefs([
                    _resourceGroup("ref-azure-storagecontainer-rg")
                    _account("refazurestoragecontaine")
                    _container("ref-azure-storagecontainer-container")
                ])
                _resourceGroup("ref-azure-storagecontainer-rg") | _resourceGroupSpec("eastus") | _commonDefaults
                _account("refazurestoragecontaine") | _accountSpec("eastus", "ref-azure-storagecontainer-rg") | _commonDefaults
                _container("ref-azure-storagecontainer-container") | _containerSpec | _commonDefaults
            ]
        }
    }
    metav1alpha1.CompositionTest {
        metadata.name = "test-storagecontainer-existing-rg"
        spec = {
            **_baseSpec
            xrPath: "examples/storagecontainer/storagecontainer-existing-rg.yaml"
            assertResources: [
                _storageContainer("ref-azure-storagecontainer-existing-rg", "default", {
                    managementPolicies = ["*"]
                    providerConfigName = "default"
                    region = "eastus"
                    resourceGroup = "existing-rg"
                }) | _resourceRefs([
                    _account("refazurestoragecontaine")
                    _container("ref-azure-storagecontainer-existing-rg-container")
                ])
                _account("refazurestoragecontaine") | _accountSpec("eastus", "existing-rg") | _commonDefaults
                _container("ref-azure-storagecontainer-existing-rg-container") | _containerSpec | _commonDefaults
            ]
        }
    }
    # Every parameter at a value that isn't the default, without and with a resource group.
    metav1alpha1.CompositionTest {
        metadata.name = "test-storagecontainer-parameters-create-rg"
        spec = {
            **_baseSpec
            xr: _storageContainer("storage-7", "team-a", {
                managementPolicies = ["Observe", "Create"]
                providerConfigName = "other"
                region = "westeurope"
            })
            assertResources: [
                _resourceGroup("storage-7-rg") | _resourceGroupSpec("westeurope") | _common(["Observe", "Create"], "other")
                _account("storage7account") | _accountSpec("westeurope", "storage-7-rg") | _common(["Observe", "Create"], "other")
                _container("storage-7-container") | _containerSpec | _common(["Observe", "Create"], "other")
            ]
        }
    }
    metav1alpha1.CompositionTest {
        metadata.name = "test-storagecontainer-parameters-existing-rg"
        spec = {
            **_baseSpec
            xr: _storageContainer("storage-7", "team-a", {
                managementPolicies = ["Observe", "Create"]
                providerConfigName = "other"
                region = "westeurope"
                resourceGroup = "shared"
            })
            assertResources: [
                _account("storage7account") | _accountSpec("westeurope", "shared") | _common(["Observe", "Create"], "other")
                _container("storage-7-container") | _containerSpec | _common(["Observe", "Create"], "other")
            ]
        }
    }
    # The defaults of the API, and a name short enough for the account to keep all of it.
    metav1alpha1.CompositionTest {
        metadata.name = "test-storagecontainer-defaults"
        spec = {
            **_baseSpec
            xr: _storageContainer("plain", "team-a", {})
            assertResources: [
                _resourceGroup("plain-rg") | _resourceGroupSpec("eastus") | _commonDefaults
                _account("plainaccount") | _accountSpec("eastus", "plain-rg") | _commonDefaults
                _container("plain-container") | _containerSpec | _commonDefaults
            ]
        }
    }
    # Only letters and digits are left in the name of the account; the other names keep the dot.
    metav1alpha1.CompositionTest {
        metadata.name = "test-storagecontainer-name-with-dot"
        spec = {
            **_baseSpec
            xr: _storageContainer("my.long-name0", "team-a", {})
            assertResources: [
                _resourceGroup("my.long-name0-rg")
                _account("mylongname0account") | _accountSpec("eastus", "my.long-name0-rg")
                _container("my.long-name0-container")
            ]
        }
    }
    # An empty resource group or list of policies counts as not set; the other empty strings are passed on.
    metav1alpha1.CompositionTest {
        metadata.name = "test-storagecontainer-empty-values"
        spec = {
            **_baseSpec
            xr: _storageContainer("empty", "team-a", {
                managementPolicies = []
                providerConfigName = ""
                region = ""
                resourceGroup = ""
            })
            assertResources: [
                _resourceGroup("empty-rg") | _resourceGroupSpec("") | _common(["*"], "")
                _account("emptyaccount") | _accountSpec("", "empty-rg") | _common(["*"], "")
                _container("empty-container") | _containerSpec | _common(["*"], "")
            ]
        }
    }
    metav1alpha1.CompositionTest {
        metadata.name = "test-storagecontainer-not-ready"
        spec = {
            **_baseSpec
            xr: _readiness
            assertResources: [
                _readiness | {
                    status = {
                        "(conditions[?type == 'Ready'] | [0].status)" = "False"
                        "(conditions[?type == 'Ready'] | [0].message)" = "Unready resources: readiness-container, readiness-rg, and readinessaccount"
                    }
                }
            ]
        }
    }
    metav1alpha1.CompositionTest {
        metadata.name = "test-storagecontainer-ready"
        spec = {
            **_baseSpec
            # Not observedResources: from those, up writes references with a namespace into the StorageContainer, a field that
            # they don't have in a namespaced API, and the function's typed model rejects it.
            xr: _readiness | _resourceRefs(_readinessResources)
            extraResources: [_observedReady(r.apiVersion, r.kind, r.metadata.name) for r in _readinessResources]
            assertResources: [
                _readiness | {
                    status = {"(conditions[?type == 'Ready'] | [0].status)" = "True"}
                }
            ]
        }
    }
]
items = _items
