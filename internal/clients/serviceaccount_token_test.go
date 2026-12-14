// SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package clients

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/crossplane/crossplane-runtime/v2/pkg/test"
	"github.com/google/go-cmp/cmp"
	"github.com/pkg/errors"
	authenticationv1 "k8s.io/api/authentication/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	namespacedv1beta1 "github.com/upbound/provider-azure/v3/apis/namespaced/v1beta1"
)

const testAudience = "api://AzureADTokenExchange"

var errBoom = errors.New("boom")

type recordedTokenRequest struct {
	Namespace         string
	Name              string
	Audiences         []string
	ExpirationSeconds int64
}

// tokenIssuer stands in for the TokenRequest API. The n-th request, counted
// from zero, is answered with the token "token-n".
type tokenIssuer struct {
	mu sync.Mutex
	// now is the clock that the issued tokens' expiry is computed from.
	now func() time.Time
	// lifetime of the issued tokens. Zero leaves the expiry unset.
	lifetime time.Duration
	// errs maps a request's index to the error it fails with.
	errs map[int]error
	// emptyToken makes every request succeed without a token.
	emptyToken bool
	requests   []recordedTokenRequest
}

func (i *tokenIssuer) create(_ context.Context, _ client.Client, subResourceName string, obj client.Object, subResource client.Object, _ ...client.SubResourceCreateOption) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	tr, ok := subResource.(*authenticationv1.TokenRequest)
	if !ok || subResourceName != "token" {
		return errors.Errorf("unexpected subresource %q of type %T", subResourceName, subResource)
	}
	n := len(i.requests)
	recorded := recordedTokenRequest{
		Namespace: obj.GetNamespace(),
		Name:      obj.GetName(),
		Audiences: tr.Spec.Audiences,
	}
	if tr.Spec.ExpirationSeconds != nil {
		recorded.ExpirationSeconds = *tr.Spec.ExpirationSeconds
	}
	i.requests = append(i.requests, recorded)
	if err := i.errs[n]; err != nil {
		return err
	}
	if i.emptyToken {
		return nil
	}
	tr.Status.Token = fmt.Sprintf("token-%d", n)
	if i.lifetime > 0 {
		tr.Status.ExpirationTimestamp = metav1.NewTime(i.now().Add(i.lifetime))
	}
	return nil
}

func (i *tokenIssuer) client() client.Client {
	return fake.NewClientBuilder().WithInterceptorFuncs(interceptor.Funcs{SubResourceCreate: i.create}).Build()
}

func TestServiceAccountTokenCacheToken(t *testing.T) {
	teamA := &namespacedv1beta1.ServiceAccountReference{Name: "provider-azure", Namespace: "team-a", Audience: testAudience}
	teamB := &namespacedv1beta1.ServiceAccountReference{Name: "provider-azure", Namespace: "team-b", Audience: testAudience}
	teamAOther := &namespacedv1beta1.ServiceAccountReference{Name: "provider-azure", Namespace: "team-a", Audience: "api://another-audience"}
	teamARequest := recordedTokenRequest{Namespace: "team-a", Name: "provider-azure", Audiences: []string{testAudience}, ExpirationSeconds: 3600}
	teamBRequest := recordedTokenRequest{Namespace: "team-b", Name: "provider-azure", Audiences: []string{testAudience}, ExpirationSeconds: 3600}
	teamAOtherRequest := recordedTokenRequest{Namespace: "team-a", Name: "provider-azure", Audiences: []string{"api://another-audience"}, ExpirationSeconds: 3600}

	// call is one Token call, made after the clock has advanced by after.
	type call struct {
		after time.Duration
		ref   *namespacedv1beta1.ServiceAccountReference
	}
	type result struct {
		Token string
		Err   error
	}
	type args struct {
		lifetime   time.Duration
		errs       map[int]error
		emptyToken bool
		calls      []call
	}
	type want struct {
		results  []result
		requests []recordedTokenRequest
	}
	cases := map[string]struct {
		args args
		want want
	}{
		"first_call_requests_a_token": {
			args: args{
				lifetime: time.Hour,
				calls:    []call{{ref: teamA}},
			},
			want: want{
				results:  []result{{Token: "token-0"}},
				requests: []recordedTokenRequest{teamARequest},
			},
		},
		"token_is_reused_in_the_first_half_of_its_lifetime": {
			args: args{
				lifetime: time.Hour,
				calls:    []call{{ref: teamA}, {after: 29 * time.Minute, ref: teamA}},
			},
			want: want{
				results:  []result{{Token: "token-0"}, {Token: "token-0"}},
				requests: []recordedTokenRequest{teamARequest},
			},
		},
		"token_is_requested_again_after_half_of_its_lifetime": {
			args: args{
				lifetime: time.Hour,
				calls:    []call{{ref: teamA}, {after: 30 * time.Minute, ref: teamA}},
			},
			want: want{
				results:  []result{{Token: "token-0"}, {Token: "token-1"}},
				requests: []recordedTokenRequest{teamARequest, teamARequest},
			},
		},
		"shorter_lifetime_from_the_api_server_is_honoured": {
			args: args{
				lifetime: 10 * time.Minute,
				calls:    []call{{ref: teamA}, {after: 4 * time.Minute, ref: teamA}, {after: time.Minute, ref: teamA}},
			},
			want: want{
				results:  []result{{Token: "token-0"}, {Token: "token-0"}, {Token: "token-1"}},
				requests: []recordedTokenRequest{teamARequest, teamARequest},
			},
		},
		"missing_expiry_falls_back_to_the_requested_lifetime": {
			args: args{
				calls: []call{{ref: teamA}, {after: 29 * time.Minute, ref: teamA}, {after: time.Minute, ref: teamA}},
			},
			want: want{
				results:  []result{{Token: "token-0"}, {Token: "token-0"}, {Token: "token-1"}},
				requests: []recordedTokenRequest{teamARequest, teamARequest},
			},
		},
		"audience_defaults_when_the_reference_has_none": {
			args: args{
				lifetime: time.Hour,
				calls:    []call{{ref: &namespacedv1beta1.ServiceAccountReference{Name: "provider-azure", Namespace: "team-a"}}, {ref: teamA}},
			},
			want: want{
				results:  []result{{Token: "token-0"}, {Token: "token-0"}},
				requests: []recordedTokenRequest{teamARequest},
			},
		},
		"service_accounts_and_audiences_have_separate_tokens": {
			args: args{
				lifetime: time.Hour,
				calls:    []call{{ref: teamA}, {ref: teamB}, {ref: teamAOther}, {ref: teamA}, {ref: teamB}, {ref: teamAOther}},
			},
			want: want{
				results:  []result{{Token: "token-0"}, {Token: "token-1"}, {Token: "token-2"}, {Token: "token-0"}, {Token: "token-1"}, {Token: "token-2"}},
				requests: []recordedTokenRequest{teamARequest, teamBRequest, teamAOtherRequest},
			},
		},
		"failed_request_is_not_remembered": {
			args: args{
				lifetime: time.Hour,
				errs:     map[int]error{0: errBoom},
				calls:    []call{{ref: teamA}, {ref: teamA}},
			},
			want: want{
				results: []result{
					{Err: errors.Wrapf(errBoom, errFmtCreateTokenRequest, "team-a", "provider-azure")},
					{Token: "token-1"},
				},
				requests: []recordedTokenRequest{teamARequest, teamARequest},
			},
		},
		"failed_renewal_does_not_fall_back_to_the_still_valid_token": {
			args: args{
				lifetime: time.Hour,
				errs:     map[int]error{1: errBoom, 2: errBoom},
				calls:    []call{{ref: teamA}, {after: 30 * time.Minute, ref: teamA}, {ref: teamA}},
			},
			want: want{
				results: []result{
					{Token: "token-0"},
					{Err: errors.Wrapf(errBoom, errFmtCreateTokenRequest, "team-a", "provider-azure")},
					{Err: errors.Wrapf(errBoom, errFmtCreateTokenRequest, "team-a", "provider-azure")},
				},
				requests: []recordedTokenRequest{teamARequest, teamARequest, teamARequest},
			},
		},
		"empty_token_is_an_error": {
			args: args{
				emptyToken: true,
				calls:      []call{{ref: teamA}},
			},
			want: want{
				results:  []result{{Err: errors.Errorf(errFmtEmptyToken, "team-a", "provider-azure")}},
				requests: []recordedTokenRequest{teamARequest},
			},
		},
		"missing_reference_requests_nothing": {
			args: args{
				lifetime: time.Hour,
				calls:    []call{{}},
			},
			want: want{
				results: []result{{Err: errors.New(errServiceAccountRefNotSet)}},
			},
		},
		"unresolved_namespace_requests_nothing": {
			args: args{
				lifetime: time.Hour,
				calls:    []call{{ref: &namespacedv1beta1.ServiceAccountReference{Name: "provider-azure", Audience: testAudience}}},
			},
			want: want{
				results: []result{{Err: errors.New(errServiceAccountNamespaceNotSet)}},
			},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
			clock := func() time.Time { return now }
			issuer := &tokenIssuer{now: clock, lifetime: tc.args.lifetime, errs: tc.args.errs, emptyToken: tc.args.emptyToken}
			kube := issuer.client()
			cache := newServiceAccountTokenCache()
			cache.now = clock

			got := make([]result, 0, len(tc.args.calls))
			for _, c := range tc.args.calls {
				now = now.Add(c.after)
				token, err := cache.Token(context.Background(), kube, c.ref)
				got = append(got, result{Token: token, Err: err})
			}
			if diff := cmp.Diff(tc.want.results, got, test.EquateErrors()); diff != "" {
				t.Errorf("Token() results mismatch (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(tc.want.requests, issuer.requests); diff != "" {
				t.Errorf("token requests mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

// TestServiceAccountTokenCacheConcurrentCalls covers a provider start, when
// many managed resources that share a ProviderConfig are reconciled at once.
func TestServiceAccountTokenCacheConcurrentCalls(t *testing.T) {
	const callers = 32
	ref := &namespacedv1beta1.ServiceAccountReference{Name: "provider-azure", Namespace: "team-a", Audience: testAudience}
	issuer := &tokenIssuer{now: time.Now, lifetime: time.Hour}
	kube := issuer.client()
	cache := newServiceAccountTokenCache()

	tokens := make([]string, callers)
	errs := make([]error, callers)
	var wg sync.WaitGroup
	for i := range callers {
		wg.Go(func() {
			tokens[i], errs[i] = cache.Token(context.Background(), kube, ref)
		})
	}
	wg.Wait()

	wantTokens := make([]string, callers)
	for i := range wantTokens {
		wantTokens[i] = "token-0"
	}
	if diff := cmp.Diff(wantTokens, tokens); diff != "" {
		t.Errorf("Token() mismatch across concurrent callers (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(make([]error, callers), errs, test.EquateErrors()); diff != "" {
		t.Errorf("Token() errors mismatch across concurrent callers (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(1, len(issuer.requests)); diff != "" {
		t.Errorf("number of token requests mismatch (-want +got):\n%s", diff)
	}
}
