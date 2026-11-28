package leaseweb

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
	"github.com/libdns/libdns"
)

func TestCaddyfile(t *testing.T) {
	for _, tc := range []struct {
		input, want string
		invalid     bool
	}{
		{"leaseweb secret", "secret", false},
		{"leaseweb {\n api_key secret\n}", "secret", false},
		{"leaseweb {\n api_token secret\n}", "secret", false},
		{"leaseweb {\n api_key {env.LEASEWEB_API_KEY}\n}", "{env.LEASEWEB_API_KEY}", false},
		{"leaseweb", "", true},
		{"leaseweb one two", "", true},
		{"leaseweb {\n api_key\n}", "", true},
		{"leaseweb {\n api_key one two\n}", "", true},
		{"leaseweb one {\n api_key two\n}", "", true},
		{"leaseweb {\n api_key one\n api_token two\n}", "", true},
		{"leaseweb {\n unknown value\n}", "", true},
	} {
		t.Run(tc.input, func(t *testing.T) {
			var p Provider
			err := p.UnmarshalCaddyfile(caddyfile.NewTestDispenser(tc.input))
			if (err != nil) != tc.invalid {
				t.Fatalf("error = %v, invalid = %v", err, tc.invalid)
			}
			if !tc.invalid && p.APIKey != tc.want {
				t.Fatalf("key = %q, want %q", p.APIKey, tc.want)
			}
		})
	}
}

func TestRegistrationAndProvision(t *testing.T) {
	t.Setenv("LEASEWEB_API_KEY", "test-secret")
	info, err := caddy.GetModule("dns.providers.leaseweb")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		config  string
		invalid bool
	}{
		{`{"api_token":"{env.LEASEWEB_API_KEY}"}`, false},
		{`{"api_token":"{env.LEASEWEB_MISSING_KEY}"}`, true},
		{`{}`, true},
	} {
		p := info.New().(*Provider)
		if err := json.Unmarshal([]byte(tc.config), p); err != nil {
			t.Fatal(err)
		}
		err := p.Provision(caddy.Context{})
		if (err != nil) != tc.invalid {
			t.Fatalf("error = %v for %s", err, tc.config)
		}
		if !tc.invalid && p.APIKey != "test-secret" {
			t.Fatalf("key = %q", p.APIKey)
		}
		if _, ok := interface{}(p).(libdns.RecordAppender); !ok {
			t.Fatal("missing libdns interface")
		}
	}
	// An unconfigured provider should return an error without panicking.
	if err := (&Provider{}).Provision(caddy.Context{}); err == nil {
		t.Fatal("expected missing key error")
	}
}

func TestProviderUsesCurrentLibdns(t *testing.T) {
	p := Provider{}.CaddyModule().New().(*Provider)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := p.AppendRecords(ctx, "example.com.", []libdns.Record{libdns.TXT{Name: "_acme-challenge", Text: "test"}})
	if err == nil {
		t.Fatal("expected cancellation")
	}
}

func TestStrictCredentialPlaceholders(t *testing.T) {
	t.Setenv("LEASEWEB_EMPTY_TEST_KEY", "")
	for _, key := range []string{
		"test-secret{env.LEASEWEB_EMPTY_TEST_KEY}",
		"test-secret{unknown.placeholder}",
		"{test-secret}",
	} {
		p := Provider{}.CaddyModule().New().(*Provider)
		p.APIKey = key
		err := p.Provision(caddy.Context{})
		if err == nil {
			t.Fatal("accepted missing credential placeholder")
		}
		if strings.Contains(err.Error(), "test-secret") {
			t.Fatal("credential leaked in error")
		}
	}
}
