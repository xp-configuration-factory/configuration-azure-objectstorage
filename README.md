# Azure Object Storage Configuration

This repository contains an Upbound Configuration for Microsoft Azure Storage Containers that can be used to backup Upbound Spaces.

## Overview

The package offers one namespaced API, `StorageContainer`
(`azure.platform.upbound.io/v1`):

- **CompositeResourceDefinition (XRD):** [`apis/storagecontainers/definition.yaml`](apis/storagecontainers/definition.yaml)
  defines the API and describes every field.
- **Composition:** [`apis/storagecontainers/composition.yaml`](apis/storagecontainers/composition.yaml)
  runs the embedded function, then `function-auto-ready`.
- **Embedded function:** [`functions/compose-container/`](functions/compose-container/),
  written in Go, composes the Azure resources.

## What a StorageContainer creates

A `StorageContainer` creates a private blob container in a storage account of
its own (`StorageV2`, `Standard`, `LRS`). The account goes into a new resource
group, or into the existing one that `spec.parameters.resourceGroup` names.

The names in Azure come from the name of the `StorageContainer`; no field sets
them:

| Azure resource | Name | For a `StorageContainer` called `team-backups` |
|---|---|---|
| Resource group, unless `resourceGroup` names one | `<name>-rg` | `team-backups-rg` |
| Storage account | `<name>-account` in lower case, only its letters and digits, cut to 23 characters | `teambackupsaccount` |
| Blob container | `<name>-container` | `team-backups-container` |

Choose the name with that in mind:

- **Length and characters.** Azure's rules for container names leave at most 53
  characters for the name of the `StorageContainer`, without dots and without
  two hyphens in a row.
- **The account name is unique across Azure.** If an account in another
  subscription or resource group already has it, Azure refuses the new one, and
  the `StorageContainer` never becomes Ready.
- **Two names in one namespace can give the same account name**, if they begin
  with the same letters and digits and differ only in what is taken out or cut
  off: `team-backups` and `teambackups`, for example. Only one of the two
  `StorageContainer`s can own the account.
- **Two namespaces can share an account by accident.** If the account names are
  the same, and so are the subscription and the resource group, both
  `StorageContainer`s stand for the same account in Azure, and **deleting one
  deletes the data of the other**. The same name in two namespaces without
  `resourceGroup` is such a case, because the created group has the same name
  too.

## Prerequisites

- **Crossplane v2.0.3 or later.**
- **An Azure `ProviderConfig`** (`azure.m.upbound.io/v1beta1`) in the namespace
  of the `StorageContainer`, named `default` or as set in
  `spec.parameters.providerConfigName`. If it reads its credentials from a
  Secret, the Secret has to be in the same namespace. A `ClusterProviderConfig`
  can't be used.
- **The resource group**, if `spec.parameters.resourceGroup` names one. It has to
  be in the subscription of the `ProviderConfig`.

## Deployment

- Execute `up project run`
- Alternatively, install from the [Upbound Marketplace](https://marketplace.upbound.io/configurations/upbound/configuration-azure-objectstorage)
- Check [`examples/`](examples/) for example Composite Resources, and give them a
  name of your own before you apply them

## Deletion

**By default, deleting a `StorageContainer` deletes the storage account with
everything stored in it**, and the resource group if it was created for the
`StorageContainer`. An existing group that `resourceGroup` names stays.

For backups that have to outlive the `StorageContainer`, leave `Delete` out of
the management policies, whose default is `["*"]`, before you delete it:

```yaml
spec:
  parameters:
    managementPolicies: ["Create", "Observe", "Update"]
```

The storage account, the container and the resource group then stay in Azure.

## Testing

The configuration can be tested using:

- `up composition render --xrd=apis/storagecontainers/definition.yaml apis/storagecontainers/composition.yaml examples/storagecontainer/storagecontainer.yaml` to render the composition
- `up test run tests/*` to run the composition tests
- `up test run tests/* --e2e` to run the end-to-end test, which creates real
  resources in Azure and deletes them again. Its `ProviderConfig` and the name of
  its `StorageContainer` are fixed: to run it in your own subscription, change them in
  [`tests/e2etest-xstoragecontainer/main.go`](tests/e2etest-xstoragecontainer/main.go)

## Next steps

This repository serves as a foundational step. To enhance your configuration, consider:

1. Create new API definitions in this repo
2. Edit existing API definition to your needs

To learn more about building APIs for managed control planes in Upbound, read the [Upbound documentation](https://docs.upbound.io/).
