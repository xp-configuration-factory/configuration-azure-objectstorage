package main

import (
	"context"
	"encoding/json"
	"maps"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/crossplane/function-sdk-go/logging"
	fnv1 "github.com/crossplane/function-sdk-go/proto/v1"
	"github.com/crossplane/function-sdk-go/resource"
)

// requestFor is a request for a StorageContainer with this name and spec.
func requestFor(t *testing.T, name string, spec map[string]any) *fnv1.RunFunctionRequest {
	t.Helper()
	bs, err := json.Marshal(map[string]any{
		"apiVersion": "azure.platform.upbound.io/v1",
		"kind":       "StorageContainer",
		"metadata":   map[string]any{"name": name, "namespace": "team-a"},
		"spec":       spec,
	})
	if err != nil {
		t.Fatal(err)
	}
	return &fnv1.RunFunctionRequest{Observed: &fnv1.State{Composite: &fnv1.Resource{Resource: resource.MustStructJSON(string(bs))}}}
}

// withParameters is a spec with the API's defaults and these parameters.
func withParameters(parameters map[string]any) map[string]any {
	p := map[string]any{"region": "eastus", "providerConfigName": "default", "managementPolicies": []any{"*"}}
	maps.Copy(p, parameters)
	return map[string]any{"parameters": p}
}

func run(t *testing.T, req *fnv1.RunFunctionRequest) *fnv1.RunFunctionResponse {
	t.Helper()
	rsp, err := (&Function{log: logging.NewNopLogger()}).RunFunction(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	return rsp
}

func fatals(rsp *fnv1.RunFunctionResponse) []string {
	var msgs []string
	for _, r := range rsp.GetResults() {
		if r.GetSeverity() == fnv1.Severity_SEVERITY_FATAL {
			msgs = append(msgs, r.GetMessage())
		}
	}
	return msgs
}

// composedResources runs the function and returns what it composed, by
// composition resource name.
func composedResources(t *testing.T, req *fnv1.RunFunctionRequest) map[string]any {
	t.Helper()
	rsp := run(t, req)
	if f := fatals(rsp); len(f) != 0 {
		t.Fatalf("fatal results: %q", f)
	}
	out := map[string]any{}
	for name, r := range rsp.GetDesired().GetResources() {
		if r.GetReady() != fnv1.Ready_READY_UNSPECIFIED {
			t.Errorf("%s: ready is set, but function-auto-ready judges it", name)
		}
		out[name] = r.GetResource().AsMap()
	}
	return out
}

// Every resource is compared whole: a default that the function doesn't set, or
// an empty value that is dropped, is a change to live storage.
func TestComposedResources(t *testing.T) {
	const azure, storage = "azure.m.upbound.io/v1beta1", "storage.azure.m.upbound.io/v1beta1"
	all := []any{"*"}

	// storageOf is the storage of the StorageContainer shop.
	storageOf := func(region, resourceGroup, providerConfig string, policies []any) map[string]any {
		composed := func(apiVersion, kind, name string, forProvider map[string]any) map[string]any {
			return map[string]any{
				"apiVersion": apiVersion,
				"kind":       kind,
				"metadata":   map[string]any{"name": name},
				"spec": map[string]any{
					"managementPolicies": policies,
					"providerConfigRef":  map[string]any{"kind": "ProviderConfig", "name": providerConfig},
					"forProvider":        forProvider,
				},
			}
		}
		out := map[string]any{
			"shopaccount": composed(storage, "Account", "shopaccount", map[string]any{
				"accountKind": "StorageV2", "accountReplicationType": "LRS", "accountTier": "Standard",
				"location": region, "resourceGroupName": resourceGroup,
			}),
			"shop-container": composed(storage, "Container", "shop-container", map[string]any{
				"containerAccessType":        "private",
				"storageAccountNameSelector": map[string]any{"matchControllerRef": true},
			}),
		}
		if resourceGroup == "shop-rg" {
			out["shop-rg"] = composed(azure, "ResourceGroup", "shop-rg", map[string]any{"location": region})
		}
		return out
	}

	cases := map[string]struct {
		parameters map[string]any
		want       map[string]any
	}{
		"Defaults":              {nil, storageOf("eastus", "shop-rg", "default", all)},
		"ExistingResourceGroup": {map[string]any{"resourceGroup": "shared"}, storageOf("eastus", "shared", "default", all)},
		"EveryParameter": {
			map[string]any{
				"region": "westeurope", "resourceGroup": "shared", "providerConfigName": "other",
				"managementPolicies": []any{"Observe", "Create", "Update"},
			},
			storageOf("westeurope", "shared", "other", []any{"Observe", "Create", "Update"}),
		},
		"EmptyManagementPolicies": {map[string]any{"managementPolicies": []any{}}, storageOf("eastus", "shop-rg", "default", all)},
		"NoManagementPolicies":    {map[string]any{"managementPolicies": nil}, storageOf("eastus", "shop-rg", "default", all)},
		"EmptyStrings": {
			map[string]any{"region": "", "resourceGroup": "", "providerConfigName": ""},
			storageOf("", "shop-rg", "", all),
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if diff := cmp.Diff(tc.want, composedResources(t, requestFor(t, "shop", withParameters(tc.parameters)))); diff != "" {
				t.Errorf("composed resources (-want +got):\n%s", diff)
			}
		})
	}
}

// An account under another name is a new, empty one.
func TestAccountName(t *testing.T) {
	cases := map[string]struct{ xr, want string }{
		"Short":           {"shop", "shopaccount"},
		"HyphensAndDots":  {"my.long-name0", "mylongname0account"},
		"UpperCase":       {"Shop", "shopaccount"},
		"Underscore":      {"my_shop", "my_shopaccount"},
		"23Characters":    {"abcdefghijklmnop", "abcdefghijklmnopaccount"},
		"24Characters":    {"abcdefghijklmnopq", "abcdefghijklmnopqaccoun"},
		"CutAfterRemoval": {"ref-azure-storagecontainer", "refazurestoragecontaine"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got := composedResources(t, requestFor(t, tc.xr, withParameters(nil)))
			account, ok := got[tc.want].(map[string]any)
			if !ok {
				t.Fatalf("want an account %s, got %v", tc.want, got)
			}
			if diff := cmp.Diff(map[string]any{"name": tc.want}, account["metadata"]); diff != "" {
				t.Errorf("metadata (-want +got):\n%s", diff)
			}
		})
	}
}

// The API server accepts an XR without spec.parameters, so the function has to
// reject it.
func TestMissingParameters(t *testing.T) {
	rsp := run(t, requestFor(t, "shop", map[string]any{}))
	want := []string{"required but not set: spec.parameters (set it to {} for the defaults)"}
	if diff := cmp.Diff(want, fatals(rsp)); diff != "" {
		t.Errorf("fatal results (-want +got):\n%s", diff)
	}
	if n := len(rsp.GetDesired().GetResources()); n != 0 {
		t.Errorf("desired resources: want none, got %d", n)
	}
}

// What earlier pipeline steps desire stays.
func TestKeepsTheDesiredStateOfEarlierSteps(t *testing.T) {
	req := requestFor(t, "shop", withParameters(nil))
	req.Desired = &fnv1.State{
		Composite: &fnv1.Resource{Resource: resource.MustStructJSON(`{"status":{"earlier":"step"}}`)},
		Resources: map[string]*fnv1.Resource{"earlier": {Resource: resource.MustStructJSON(`{"apiVersion":"v1","kind":"ConfigMap"}`)}},
	}
	rsp := run(t, req)
	if f := fatals(rsp); len(f) != 0 {
		t.Fatalf("fatal results: %q", f)
	}
	if n := len(rsp.GetDesired().GetResources()); rsp.GetDesired().GetResources()["earlier"] == nil || n != 4 {
		t.Errorf("desired resources: want the earlier one and 3 more, got %d", n)
	}
	status := rsp.GetDesired().GetComposite().GetResource().AsMap()["status"]
	if diff := cmp.Diff(map[string]any{"earlier": "step"}, status); diff != "" {
		t.Errorf("status (-want +got):\n%s", diff)
	}
}

func TestTwoComponentsBuildTheSameResource(t *testing.T) {
	in, err := newInput(requestFor(t, "shop", withParameters(nil)))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := compose(in, []component{account{}, account{}}, nil); err == nil {
		t.Error("want an error, got none")
	}
}
