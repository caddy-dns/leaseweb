// Package leaseweb registers the Leaseweb DNS provider with Caddy.
package leaseweb

import (
	"fmt"

	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
	"github.com/libdns/leaseweb"
	"github.com/libdns/libdns"
)

// Provider manages DNS records with Leaseweb. The API key may contain
// Caddy environment placeholders such as {env.LEASEWEB_API_KEY}.
type Provider struct{ *leaseweb.Provider }

func init() { caddy.RegisterModule(Provider{}) }

// CaddyModule returns the Caddy module information.
func (Provider) CaddyModule() caddy.ModuleInfo {
	return caddy.ModuleInfo{
		ID:  "dns.providers.leaseweb",
		New: func() caddy.Module { return &Provider{new(leaseweb.Provider)} },
	}
}

// Provision fills in API key placeholders and checks that a key is set.
func (p *Provider) Provision(ctx caddy.Context) error {
	if p.Provider == nil {
		p.Provider = new(leaseweb.Provider)
	}
	key, err := caddy.NewReplacer().ReplaceOrErr(p.APIKey, true, true)
	if err != nil {
		return fmt.Errorf("leaseweb: API key contains an empty or unknown placeholder")
	}
	p.APIKey = key
	if p.APIKey == "" {
		return fmt.Errorf("leaseweb: missing API key")
	}
	return nil
}

// UnmarshalCaddyfile sets up the provider. Syntax:
//
//	leaseweb [<api_key>] {
//	    api_key <api_key>
//	}
//
// You can also use api_token in the block, which matches the JSON field name.
func (p *Provider) UnmarshalCaddyfile(d *caddyfile.Dispenser) error {
	if p.Provider == nil {
		p.Provider = new(leaseweb.Provider)
	}
	for d.Next() {
		args := d.RemainingArgs()
		if len(args) > 1 {
			return d.ArgErr()
		}
		if len(args) == 1 {
			if p.APIKey != "" {
				return d.Err("API key already set")
			}
			p.APIKey = args[0]
		}
		for d.NextBlock(0) {
			switch d.Val() {
			case "api_key", "api_token":
				if p.APIKey != "" {
					return d.Err("API key already set")
				}
				if !d.AllArgs(&p.APIKey) {
					return d.ArgErr()
				}
			default:
				return d.Errf("unrecognized subdirective %q", d.Val())
			}
		}
	}
	if p.APIKey == "" {
		return d.Err("missing API key")
	}
	return nil
}

var (
	_ caddy.Module          = (*Provider)(nil)
	_ caddyfile.Unmarshaler = (*Provider)(nil)
	_ caddy.Provisioner     = (*Provider)(nil)
	_ libdns.RecordGetter   = (*Provider)(nil)
	_ libdns.RecordAppender = (*Provider)(nil)
	_ libdns.RecordSetter   = (*Provider)(nil)
	_ libdns.RecordDeleter  = (*Provider)(nil)
)
