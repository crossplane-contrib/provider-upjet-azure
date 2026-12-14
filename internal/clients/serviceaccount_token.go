// SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package clients

import (
	"context"
	"sync"
	"time"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/pkg/errors"
	authenticationv1 "k8s.io/api/authentication/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	namespacedv1beta1 "github.com/upbound/provider-azure/v3/apis/namespaced/v1beta1"
)

const (
	// tokenSourceServiceAccount is the OIDC token source that requests the
	// token for a referenced ServiceAccount via the TokenRequest API.
	tokenSourceServiceAccount xpv2.CredentialsSource = "ServiceAccount"

	// serviceAccountTokenExpirationSeconds is the requested lifetime of a
	// ServiceAccount token. The Terraform provider reads the token once when
	// it's configured and presents it again for every access token it requests
	// afterwards: one per Azure API on first use, and a new one when an access
	// token is about to expire. The token therefore has to outlive the
	// reconciliation that it was requested for, an asynchronous create or
	// update included. One hour is what the Azure workload identity webhook
	// projects into a pod by default.
	serviceAccountTokenExpirationSeconds int64 = 3600

	// defaultServiceAccountTokenAudience is the audience requested when the
	// ServiceAccountReference doesn't set one. The API server also defaults
	// the field, so this is only a backstop for objects that predate the
	// default.
	defaultServiceAccountTokenAudience = "api://AzureADTokenExchange"

	errServiceAccountRefNotSet       = `spec.credentials.oidcTokenRequest.tokenConfig.serviceAccountRef must be set when the token source is "ServiceAccount"`
	errServiceAccountNamespaceNotSet = "serviceAccountRef.namespace is not resolved"
	errFmtCreateTokenRequest         = "cannot create a token request for ServiceAccount %s/%s"
	errFmtEmptyToken                 = "received an empty token for ServiceAccount %s/%s"
)

// serviceAccountTokenKey identifies the tokens that are interchangeable: the
// ServiceAccount and the audience determine the subject and the audience
// claims, which are what a federated identity credential matches.
type serviceAccountTokenKey struct {
	namespace string
	name      string
	audience  string
}

type serviceAccountTokenEntry struct {
	mu        sync.Mutex
	token     string
	refreshAt time.Time
}

// serviceAccountTokenCache requests ServiceAccount tokens via the TokenRequest
// API and reuses each one for the first half of its lifetime. The Terraform
// provider is configured on every reconciliation, so without the cache every
// reconciliation of every managed resource would request a token of its own.
// A token handed out is valid for at least the second half of its lifetime.
type serviceAccountTokenCache struct {
	mu      sync.Mutex
	entries map[serviceAccountTokenKey]*serviceAccountTokenEntry
	now     func() time.Time
}

func newServiceAccountTokenCache() *serviceAccountTokenCache {
	return &serviceAccountTokenCache{
		entries: map[serviceAccountTokenKey]*serviceAccountTokenEntry{},
		now:     time.Now,
	}
}

func (c *serviceAccountTokenCache) entry(key serviceAccountTokenKey) *serviceAccountTokenEntry {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[key]
	if !ok {
		e = &serviceAccountTokenEntry{}
		c.entries[key] = e
	}
	return e
}

// Token returns a token for the referenced ServiceAccount. The reference's
// namespace must already be resolved: the API rejects a ClusterProviderConfig
// without one, and the namespaced ProviderConfig has its own namespace
// enforced in enrichLocalSecretRefs.
func (c *serviceAccountTokenCache) Token(ctx context.Context, kube client.Client, ref *namespacedv1beta1.ServiceAccountReference) (string, error) {
	if ref == nil {
		return "", errors.New(errServiceAccountRefNotSet)
	}
	if ref.Namespace == "" {
		return "", errors.New(errServiceAccountNamespaceNotSet)
	}
	key := serviceAccountTokenKey{namespace: ref.Namespace, name: ref.Name, audience: ref.Audience}
	if key.audience == "" {
		key.audience = defaultServiceAccountTokenAudience
	}

	// Requests for one ServiceAccount wait for each other, so that concurrent
	// reconciliations share a single token request. Requests for different
	// ServiceAccounts don't.
	e := c.entry(key)
	e.mu.Lock()
	defer e.mu.Unlock()

	now := c.now()
	if e.token != "" && now.Before(e.refreshAt) {
		return e.token, nil
	}
	// The previous token is dropped before a new one is requested. It may
	// still be valid, but a failing request means that the ServiceAccount is
	// gone or that the provider may no longer request tokens for it, and
	// that must not be hidden until the token expires.
	e.token = ""
	token, expiry, err := requestServiceAccountToken(ctx, kube, key)
	if err != nil {
		return "", err
	}
	if expiry.IsZero() {
		expiry = now.Add(time.Duration(serviceAccountTokenExpirationSeconds) * time.Second)
	}
	e.token = token
	e.refreshAt = now.Add(expiry.Sub(now) / 2)
	return token, nil
}

func requestServiceAccountToken(ctx context.Context, kube client.Client, key serviceAccountTokenKey) (string, time.Time, error) {
	tokenRequest := &authenticationv1.TokenRequest{
		Spec: authenticationv1.TokenRequestSpec{
			Audiences:         []string{key.audience},
			ExpirationSeconds: new(serviceAccountTokenExpirationSeconds),
		},
	}
	sa := &corev1.ServiceAccount{
		ObjectMeta: metav1.ObjectMeta{
			Name:      key.name,
			Namespace: key.namespace,
		},
	}
	if err := kube.SubResource("token").Create(ctx, sa, tokenRequest); err != nil {
		return "", time.Time{}, errors.Wrapf(err, errFmtCreateTokenRequest, key.namespace, key.name)
	}
	if tokenRequest.Status.Token == "" {
		return "", time.Time{}, errors.Errorf(errFmtEmptyToken, key.namespace, key.name)
	}
	// The API server may issue a token with a shorter lifetime than
	// requested, so the expiry is the one it reports.
	return tokenRequest.Status.Token, tokenRequest.Status.ExpirationTimestamp.Time, nil
}
