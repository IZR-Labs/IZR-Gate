# IZR Gate Community

**Local DNS Filtering. Your Network. Your Rules.**

IZR Gate Community is an open-source DNS filtering tool with a local web dashboard.

Developed by **IZR Labs**.

## Current Status

Development build. Not yet production-ready.

## Features

- Local DNS filtering using UDP and TCP.
- Domain block and allow rules.
- Subdomain rule matching.
- Persistent local rule storage.
- Local web dashboard.
- DNS activity logging.
- Rule and activity search.
- JSON configuration.
- No mandatory cloud account.

## Not Included

- Gateway/firewall enforcement.
- Per-device policies.
- Cloud management.
- Advanced network traffic inspection.

## Requirements

- Windows, Linux, or macOS.
- Go 1.24 or a compatible release.
- Network access to an upstream DNS resolver.

## Default Addresses

Dashboard:
http://127.0.0.1:8080

DNS:
127.0.0.1:5353

## Quick Start

1. Download the appropriate release when available.
2. Keep config.json alongside the application.
3. Run the application.
4. Open http://127.0.0.1:8080.
5. Add domain filtering rules.

Example DNS test:

    nslookup example.com 127.0.0.1

Note: The default DNS port is 5353.

## Configuration

Example config.json:

    {
      "app_name": "IZR Gate Community",
      "dns_address": "127.0.0.1:5353",
      "upstream_dns": "1.1.1.1:53",
      "web_address": "127.0.0.1:8080",
      "data_directory": "./data",
      "log_level": "info"
    }

Keep the dashboard bound to localhost unless appropriate authentication and access controls are implemented.

## Data Storage

- data/rules.json
- data/queries.jsonl

Back up your data directory before upgrading.

## DNS Limitations

DNS filtering does not prevent all VPN, proxy, or encrypted DNS bypasses.

Blocked domains receive NXDOMAIN responses.

Allowed requests are forwarded to the configured upstream resolver.

## Security

Use IZR Gate only on systems and networks you own or are authorized to administer.

Never expose the management dashboard to the public internet.

See SECURITY.md.

## Development

Run tests:

    go test -race ./...

Run static analysis:

    go vet ./...

Build:

    go build ./...

## Project Structure

    cmd/izrgate/
    internal/api/
    internal/config/
    internal/dashboard/
    internal/dns/
    internal/filtering/
    internal/gateway/
    internal/logs/
    internal/rules/
    web/
    docs/

## Contributing

See CONTRIBUTING.md.

## License

A license has not yet been selected.

Do not assume unrestricted reuse or redistribution until a license is added.

## Project

IZR Labs

Control your network. Your rules.
