// Package main generates the composition tests for the StorageContainer composition.
package main

import (
	"fmt"
	"maps"
	"os"

	"k8s.io/utils/ptr"
	"sigs.k8s.io/yaml"

	metav1 "dev.upbound.io/models/io/k8s/meta/v1"
	metav1alpha1 "dev.upbound.io/models/io/upbound/dev/meta/v1alpha1"
)

const (
	compositionPath = "apis/storagecontainers/composition.yaml"
	xrdPath         = "apis/storagecontainers/definition.yaml"
)

func main() {
	existingGroup := defaultStorage("ref-azure-storagecontainer-existing-rg", "refazurestoragecontaine")
	existingGroup.resourceGroup = "existing-rg"

	// Every parameter at a value that isn't the default.
	custom := storage{
		name:               "storage-7",
		account:            "storage7account",
		region:             "westeurope",
		managementPolicies: []string{"Observe", "Create"},
		providerConfigName: "other",
	}
	customExistingGroup := custom
	customExistingGroup.resourceGroup = "shared"

	tests := []metav1alpha1.CompositionTest{
		// The shipped examples. The XRD adds the management policies.
		exampleTest("test-storagecontainer-create-rg", "examples/storagecontainer/storagecontainer.yaml",
			map[string]any{
				"managementPolicies": []any{"*"},
				"providerConfigName": "default",
				"region":             "eastus",
			},
			defaultStorage("ref-azure-storagecontainer", "refazurestoragecontaine")),
		exampleTest("test-storagecontainer-existing-rg", "examples/storagecontainer/storagecontainer-existing-rg.yaml",
			map[string]any{
				"managementPolicies": []any{"*"},
				"providerConfigName": "default",
				"region":             "eastus",
				"resourceGroup":      "existing-rg",
			},
			existingGroup),

		inlineTest("test-storagecontainer-parameters-create-rg",
			map[string]any{
				"managementPolicies": []any{"Observe", "Create"},
				"providerConfigName": "other",
				"region":             "westeurope",
			},
			custom),
		inlineTest("test-storagecontainer-parameters-existing-rg",
			map[string]any{
				"managementPolicies": []any{"Observe", "Create"},
				"providerConfigName": "other",
				"region":             "westeurope",
				"resourceGroup":      "shared",
			},
			customExistingGroup),

		// The defaults of the API, and a name short enough for the account to keep all of it.
		inlineTest("test-storagecontainer-defaults", map[string]any{}, defaultStorage("plain", "plainaccount")),

		// Only letters and digits are left in the name of the account; the other names keep the dot.
		inlineTest("test-storagecontainer-name-with-dot", map[string]any{},
			defaultStorage("my.long-name0", "mylongname0account")),

		// An empty resource group or list of policies counts as not set; the other empty strings are passed on.
		inlineTest("test-storagecontainer-empty-values",
			map[string]any{
				"managementPolicies": []any{},
				"providerConfigName": "",
				"region":             "",
				"resourceGroup":      "",
			},
			storage{name: "empty", account: "emptyaccount", managementPolicies: []string{"*"}}),

		notReadyTest("test-storagecontainer-not-ready"),
		readyTest("test-storagecontainer-ready"),
	}
	out, err := yaml.Marshal(map[string]any{"items": tests})
	if err != nil {
		fmt.Fprintf(os.Stderr, "encoding YAML: %v\n", err)
		os.Exit(1)
	}
	fmt.Print(string(out))
}

// exampleTest renders a shipped example. parameters are the ones of the example
// with the defaults the XRD adds.
func exampleTest(name, xrPath string, parameters map[string]any, want storage) metav1alpha1.CompositionTest {
	test := compositionTest(name, xr(want.name, "default", parameters), nil, want)
	test.Spec.XrPath = ptr.To(xrPath)
	return test
}

// inlineTest renders a StorageContainer with these parameters and nothing else set.
func inlineTest(name string, parameters map[string]any, want storage) metav1alpha1.CompositionTest {
	in := xr(want.name, "team-a", parameters)
	test := compositionTest(name, in, nil, want)
	test.Spec.Xr = ptr.To(metav1alpha1.CompositionTestSpecXr(in))
	return test
}

func readinessStorage() (map[string]any, storage) {
	want := defaultStorage("readiness", "readinessaccount")
	want.region = "westeurope"
	return xr(want.name, "team-a", map[string]any{"region": want.region}), want
}

// notReadyTest renders a StorageContainer whose resources don't exist yet.
func notReadyTest(name string) metav1alpha1.CompositionTest {
	in, want := readinessStorage()
	test := compositionTest(name, in, map[string]any{
		"(conditions[?type == 'Ready'] | [0].status)":  "False",
		"(conditions[?type == 'Ready'] | [0].message)": "Unready resources: readiness-container, readiness-rg, and readinessaccount",
	}, want)
	test.Spec.Xr = ptr.To(metav1alpha1.CompositionTestSpecXr(in))
	return test
}

// readyTest renders a StorageContainer whose resources are all ready.
func readyTest(name string) metav1alpha1.CompositionTest {
	in, want := readinessStorage()
	test := compositionTest(name, in, map[string]any{
		"(conditions[?type == 'Ready'] | [0].status)": "True",
	}, want)
	// Not observedResources: from those, up writes references with a namespace into the StorageContainer, a field that
	// they don't have in a namespaced API, and the function's typed model rejects it.
	test.Spec.Xr = ptr.To(metav1alpha1.CompositionTestSpecXr(withResourceRefs(in, want)))
	test.Spec.ExtraResources = ptr.To(want.observedReady("team-a"))
	return test
}

// compositionTest expects the StorageContainer rendered, with this status, and
// exactly the resources of want. The caller sets the one that is rendered.
func compositionTest(name string, rendered, status map[string]any, want storage) metav1alpha1.CompositionTest {
	composite := withResourceRefs(rendered, want)
	if status != nil {
		composite["status"] = status
	}
	assert := []metav1alpha1.CompositionTestSpecAssertResourcesItem{composite}
	for _, r := range want.resources() {
		assert = append(assert, r)
	}
	return metav1alpha1.CompositionTest{
		APIVersion: ptr.To(metav1alpha1.CompositionTestAPIVersionmetaDevUpboundIoV1Alpha1),
		Kind:       ptr.To(metav1alpha1.CompositionTestKindCompositionTest),
		Metadata:   &metav1.ObjectMeta{Name: ptr.To(name)},
		Spec: &metav1alpha1.CompositionTestSpec{
			AssertResources: &assert,
			CompositionPath: ptr.To(compositionPath),
			XrdPath:         ptr.To(xrdPath),
			TimeoutSeconds:  ptr.To(120),
			Validate:        ptr.To(false),
		},
	}
}

func xr(name, namespace string, parameters map[string]any) map[string]any {
	return map[string]any{
		"apiVersion": "azure.platform.upbound.io/v1",
		"kind":       "StorageContainer",
		"metadata":   map[string]any{"name": name, "namespace": namespace},
		"spec":       map[string]any{"parameters": parameters},
	}
}

// withResourceRefs is a copy of the StorageContainer that refers to the resources of s.
func withResourceRefs(xr map[string]any, s storage) map[string]any {
	spec := maps.Clone(xr["spec"].(map[string]any))
	spec["crossplane"] = map[string]any{"resourceRefs": s.resourceRefs()}
	out := maps.Clone(xr)
	out["spec"] = spec
	return out
}
