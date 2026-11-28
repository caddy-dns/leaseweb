Leaseweb module for Caddy
===========================

This package contains a DNS provider module for [Caddy](https://github.com/caddyserver/caddy). It can be used to manage DNS records with Leaseweb.

Tested with Caddy v2.11.9 and libdns v1.1.1. Building requires Go 1.26 or newer.

## Caddy module name

```
dns.providers.leaseweb
```

## Building

Once the updated provider and adapter are released, build Caddy with [xcaddy](https://github.com/caddyserver/xcaddy):

```sh
xcaddy build --with github.com/caddy-dns/leaseweb
```

This uses the published module. To test the changes before release, use the local build instructions under **Contributing / developing** below.

## Config examples

Generate an API key in the Leaseweb customer portal under Administration -> API Key. Set `LEASEWEB_API_KEY` in the environment where Caddy runs.

To use this module for the ACME DNS challenge, [configure the ACME issuer in your Caddy JSON](https://caddyserver.com/docs/json/apps/tls/automation/policies/issuer/acme/) like so:

```json
{
	"module": "acme",
	"challenges": {
		"dns": {
			"provider": {
				"name": "leaseweb",
				"api_token": "{env.LEASEWEB_API_KEY}"
			}
		}
	}
}
```

or with the Caddyfile:

```
# globally
{
	acme_dns leaseweb {env.LEASEWEB_API_KEY}
}
```

```
example.com {
	tls {
		dns leaseweb {env.LEASEWEB_API_KEY}
	}
	respond "Hello from Caddy"
}
```

You can also use a block inside `tls`:

```caddyfile
dns leaseweb {
    api_key {env.LEASEWEB_API_KEY}
}
```

`api_token` is accepted as an alias in the Caddyfile block. Set the key only once. Empty or unknown placeholders return an error without including your key. In JSON, use `api_token`.

## Contributing / developing

Extensive documentation can be found [here](https://caddyserver.com/docs/extending-caddy).

The quickest way to test this library is [xcaddy](https://github.com/caddyserver/xcaddy).

The updated libdns provider hasn't been released yet. The v0.4.0 dependency in `go.mod` uses the old API, so both local replacements below are required until that dependency is updated.

For example, using Docker could look like this:

1. Make sure to clone both this repo and [libdns/leaseweb](https://github.com/libdns/leaseweb) into your current folder as `./caddy-dns-leaseweb` and `./libdns-leaseweb` respectively.

2. Make a Dockerfile with the following contents:

```Dockerfile
FROM caddy:builder-alpine AS builder

RUN mkdir -p /tmp/caddy-dns-leaseweb
RUN mkdir -p /tmp/libdns-leaseweb
COPY ./caddy-dns-leaseweb /tmp/caddy-dns-leaseweb/
COPY ./libdns-leaseweb /tmp/libdns-leaseweb/

RUN xcaddy build \
    --with github.com/caddy-dns/leaseweb=/tmp/caddy-dns-leaseweb \
    --with github.com/libdns/leaseweb=/tmp/libdns-leaseweb

FROM caddy:alpine

RUN apk add --no-cache nss-tools

COPY --from=builder /usr/bin/caddy /usr/bin/caddy
```

3. Run `docker build --no-cache . -t caddy-debug`.

You can then use the `caddy-debug` docker container for testing.

If you want to change/develop code, just edit the code in the local `./caddy-dns-leaseweb` and/or `./libdns-leaseweb` folders.

For iterative development you can also `docker run --rm -it -v ./caddy-dns-leaseweb:/tmp/caddy-dns-leaseweb -v ./libdns-leaseweb:/tmp/libdns-leaseweb caddy:builder-alpine` and then use

```shell
xcaddy build \
    --with github.com/caddy-dns/leaseweb=/tmp/caddy-dns-leaseweb \
    --with github.com/libdns/leaseweb=/tmp/libdns-leaseweb
```

To run the tests from `caddy-dns-leaseweb`, create a local workspace:

```sh
go work init . ../libdns-leaseweb
go test ./...
go vet ./...
```

GitHub Actions runs tests with race detection and `go vet` on Go 1.26 and the latest stable Go release. CI uses `GOWORK=off` to check the dependencies in `go.mod`, so the updated libdns dependency must be published and selected before CI can pass. No API key is needed.

If `go.work` already exists, use `go work use . ../libdns-leaseweb` instead. Workspace files are ignored by Git. The tests do not issue real certificates.

Check the built module and your configuration with:

```sh
./caddy list-modules | grep dns.providers.leaseweb
./caddy adapt --config Caddyfile --adapter caddyfile --validate
```

Set `LEASEWEB_API_KEY` before validating a configuration that uses it.

## Before releasing

1. Release the updated libdns provider first.
2. Point this module's `github.com/libdns/leaseweb` dependency at that release.
3. Run `GOWORK=off go mod tidy` and `GOWORK=off go test ./...`, then build Caddy
   without the local replacements.
4. Release this module.

If the Caddy module documentation page is still empty after that, ask the Caddy
website maintainers to regenerate it.
