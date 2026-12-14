<!--
SPDX-FileCopyrightText: 2023 The Crossplane Authors <https://crossplane.io>

SPDX-License-Identifier: CC-BY-4.0
-->

## Authentication mechanisms supported by provider-azure

`provider-azure` needs to authenticate itself to the Azure API. Like other
Crossplane providers, the credentials to be used during authentication can be
configured by means of `azure.upbound.io/v1beta1/ProviderConfig` resources.
`provider-azure` currently supports the following authentication mechanisms:
- Authentication with long-term service principal credentials
- Authentication using System-Assigned Managed Identities
- Authentication using User-Assigned Managed Identities
- Authentication using a ServiceAccount token

The authentication mechanism to be used can be selected by setting the
`spec.credentials.source` field of the `ProviderConfig` to one of the following
values: 
- `Secret`
- `SystemAssignedManagedIdentity`
- `UserAssignedManagedIdentity`
- `OIDCTokenRequest`

`Secret` is for configuring a set of long-term service principal credentials.
`SystemAssignedManagedIdentity` is for configuring authentication using the 
system-assigned managed identity of the AKS cluster.
And `UserAssignedManagedIdentity` is for configuring authentication using the
user-assigned managed identity of the AKS cluster. As it will be detailed below,
when `UserAssignedManagedIdentity` is used, the `spec.clientID` of the
`ProviderConfig` should also be set.
`OIDCTokenRequest` is for configuring authentication with a token that
`provider-azure` requests for a Kubernetes `ServiceAccount`.

If no authentication mechanism is specified, the default is to use the
`Secret` authentication mechanism. 

Each authentication mechanism may need further configuration specific to it, and
the configuration details of each mechanism will be detailed below together with some
example `ProviderConfig` manifests. 


### Authentication with long-term Service Principal credentials
This authentication method involves making a set of long-term service principal
credentials available to `provider-azure` by means of a Kubernetes `Secret`, and
thus is discouraged from a security perspective. Details can be found in [[1]]
under the ``Create a Kubernetes secret`` section. The
required configuration is a reference to a Kubernetes secret containing the
long-term credentials. And example `Secret` configuration is as follows:

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: example-azure-creds
  namespace: upbound-system
type: Opaque
data:
  creds: <base64-encoded service principal credentials document>
---
apiVersion: azure.upbound.io/v1beta1
kind: ProviderConfig
metadata:
  name: default
spec:
  credentials:
    source: Secret
    secretRef:
      name: example-azure-creds
      namespace: upbound-system
      key: creds
```
The service principal credentials document is a JSON document
and looks like the following:

```
{
  "clientId": "<client ID of the service principal>",
  "clientSecret": "<client secret of the service principal>",
  "subscriptionId": "<subscription ID containing the service principal>",
  "tenantId": "<tenant ID of the service principal>",
  "activeDirectoryEndpointUrl": "https://login.microsoftonline.com",
  "resourceManagerEndpointUrl": "https://management.azure.com/",
  "activeDirectoryGraphResourceId": "https://graph.windows.net/",
  "sqlManagementEndpointUrl": "https://management.core.windows.net:8443/",
  "galleryEndpointUrl": "https://gallery.azure.com/",
  "managementEndpointUrl": "https://management.core.windows.net/"
}
```

Alternatively, service principals credentials can also use a client certificate instead of
a client secret. Note that the client certificate must be converted to PKCS12 format
containing both the certificate and private key, then must be base64-encoded. Also,
if the PKCS12 certificate is protected with a password, `clientCertificatePassword` must be
set, it can be omitted if the certificate has no password.
The credentials document should look like the following:

```
{
  "clientId": "<client ID of the service principal>",
  "clientCertificate": "<base64-encoded pkcs12 client certificate of the service principal>",
  "clientCertificatePassword": "<password for the client certificate, can be omitted>",
  "subscriptionId": "<subscription ID containing the service principal>",
  "tenantId": "<tenant ID of the service principal>",
  "activeDirectoryEndpointUrl": "https://login.microsoftonline.com",
  "resourceManagerEndpointUrl": "https://management.azure.com/",
  "activeDirectoryGraphResourceId": "https://graph.windows.net/",
  "sqlManagementEndpointUrl": "https://management.core.windows.net:8443/",
  "galleryEndpointUrl": "https://gallery.azure.com/",
  "managementEndpointUrl": "https://management.core.windows.net/"
}
```

As mentioned above, this authentication method involves a service principal's
long-term credentials and is considered as less secure when compared to other
configurations.

### Authentication using System-Assigned Managed Identities
Authentication using system-assigned managed identities [[2]] is available
when `provider-azure` is running on an AKS cluster and managed identities
have been enabled for the cluster [[3]].

An example `ProviderConfig` is as follows:

```yaml
apiVersion: azure.upbound.io/v1beta1
kind: ProviderConfig
metadata:
  name: default
spec:
  credentials:
    source: SystemAssignedManagedIdentity
  subscriptionID: <subscription ID>
  tenantID: <tenant ID>
```

One important point to note here is that the AKS cluster's **kubelet
identity** must have the necessary role assignments [[3]] so that
the cloud API calls made by provider-azure will be authorized.
The set of roles required by provider-azure depends on the resources
being managed by it.

As it can be seen in the example `ProviderConfig` above, no explicit credentials
need to be referred by the `ProviderConfig`. This authentication
method, thus, is considered as more secure when compared to the `Secret` method
discussed above. 


### Authentication using User-Assigned Managed Identities
This method is similar to authentication using system-assigned managed
identities and requires that the AKS cluster is using a user-assigned
managed identity as its kubelet identity [[3]]. An example `ProviderConfig`
is as follows:

```yaml
apiVersion: azure.upbound.io/v1beta1
kind: ProviderConfig
metadata:
  name: default
spec:
  credentials:
    source: UserAssignedManagedIdentity
  clientID: <clientId of the user-assigned managed identity used as the kubelet identity>
  subscriptionID: <subscription ID>
  tenantID: <tenant ID>
```

Again, this `ProviderConfig` requires no long-term service principle credentials,
and is thus considered as more secure when compared to the `Secret` method.

When using authentication with the user-assigned managed identity, you should ensure
that the managed identity being used as the **kubelet identity** in the AKS cluster has
the required role assignments. The set of roles required by provider-azure depends
on the resources being managed by it.Please refer to [[3]] for details.

### Authentication using a ServiceAccount token
With the `OIDCTokenRequest` source, `provider-azure` requests a short-lived
token for a Kubernetes `ServiceAccount` via the TokenRequest API and exchanges
it for an access token of the identity in `spec.clientID`, using a federated
identity credential [[4]]. Each `ProviderConfig` references its own
`ServiceAccount`, so every team or namespace can have its own Azure identity
while one provider pod reconciles the resources of all of them. Unlike the
managed identity methods above, this one doesn't depend on the identity of the
AKS nodes: it works on any cluster whose OIDC issuer Microsoft Entra ID can
reach.

The identity is a user-assigned managed identity or an app registration. It
needs a federated identity credential with the cluster's OIDC issuer URL, the
subject `system:serviceaccount:<namespace>:<name>` and the audience
`api://AzureADTokenExchange`. An identity can have at most 20 federated identity
credentials [[5]]. The `ServiceAccount` needs no annotations, and the Azure
workload identity webhook isn't involved.

An example for the namespace-scoped `ProviderConfig` is as follows:

```yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: provider-azure
  namespace: team-a
---
apiVersion: azure.m.upbound.io/v1beta1
kind: ProviderConfig
metadata:
  name: default
  namespace: team-a
spec:
  credentials:
    source: OIDCTokenRequest
    oidcTokenRequest:
      tokenConfig:
        source: ServiceAccount
        serviceAccountRef:
          name: provider-azure
  clientID: <clientId of the identity with the federated identity credential>
  subscriptionID: <subscription ID>
  tenantID: <tenant ID>
```

`serviceAccountRef.audience` is optional and defaults to
`api://AzureADTokenExchange`. It must match the audience of the federated
identity credential.

For the namespace-scoped `ProviderConfig`, the `ServiceAccount` is always the
one in the `ProviderConfig`'s own namespace, and validation rejects a
`serviceAccountRef.namespace`. A `ProviderConfig` in one namespace therefore
can't use an identity that is federated with another namespace's
`ServiceAccount`. For the cluster-scoped `ClusterProviderConfig` and the legacy
cluster-scoped `ProviderConfig`, `serviceAccountRef.namespace` is required and
may name any namespace. Anyone who can create one of the cluster-scoped kinds
can use every `ServiceAccount` that the provider may request tokens for, and
with it every identity federated with one of them. Grant that permission as
carefully as access to the identities themselves, and use the namespace-scoped
`ProviderConfig` for tenants.

The provider's own `ServiceAccount` needs the `create` verb on
`serviceaccounts/token`, which Crossplane doesn't grant.
`examples/deploymentruntimeconfig-oidc-token-request.yaml` grants it for the
`ServiceAccount` name `provider-azure` in one tenant namespace. Keep the
`resourceNames` of that role: without them the provider could request a token
for any `ServiceAccount` in the namespaces it's bound in, and act as it.
`examples/validatingadmissionpolicy-oidc-token-request.yaml` is an optional
policy that allows no other credential source in a namespace-scoped
`ProviderConfig`.

The provider requests tokens that are valid for one hour and reuses each one
for the first half of its lifetime. After the `ServiceAccount` is deleted, or
the provider's permission to request tokens for it is revoked, no
reconciliation that starts more than half an hour later authenticates as the
identity. Operations that are already running keep the token they started
with, and access tokens that Microsoft Entra ID has issued remain valid until
they expire. To cut access off sooner, remove the identity's role assignments
in Azure.

[1]: https://marketplace.upbound.io/providers/upbound/provider-azure/v0.17.0

[2]: https://learn.microsoft.com/en-us/azure/active-directory/managed-identities-azure-resources/overview

[3]: https://learn.microsoft.com/en-us/azure/aks/use-managed-identity

[4]: https://learn.microsoft.com/en-us/entra/workload-id/workload-identity-federation-create-trust

[5]: https://learn.microsoft.com/en-us/entra/workload-id/workload-identity-federation-considerations

