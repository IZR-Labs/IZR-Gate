
# IZR Gate Community

**Local DNS Filtering. Your Network. Your Rules.**

IZR Gate is an open-source DNS filtering tool written in Go. It provides domain-level block and allow rules, DNS activity logging, a local management API, and a local web dashboard.

Developed by **IZR Labs**.

---

## Project Status

**Community Preview — pre-release**

IZR Gate Community is intended for testing, evaluation, and development.

It is not yet recommended for production-critical environments. Real-world network testing and additional security validation are still required.

## Features

- DNS query handling over UDP and TCP.
- Domain block and allow rules.
- Parent-domain rule matching for subdomains.
- Persistent local rule storage.
- DNS activity logging.
- Local HTTP management API.
- Local web dashboard.
- Runtime rule updates without restarting the DNS server.
- JSON configuration.
- Cross-platform build support.
- No mandatory cloud account.

## Not Included

The Community edition does not currently provide:

- Per-device filtering policies.
- Advanced device identification.
- Gateway or firewall enforcement.
- Cloud management.
- Authenticated remote dashboard access.
- Enterprise policy management.

These capabilities may be considered for future IZR Gate Pro development.

## Architecture

```text
                 Client
                   |
                   v
              IZR Gate DNS
                   |
          +--------+--------+
          |                 |
          v                 v
      Rule Engine       DNS Upstream
          |                 |
          v                 v
     Block / Allow      DNS Response
          |
          v
       Query Logs

       Local HTTP API
              |
              v
       Web Dashboard
```

## Requirements

- Go 1.24 or newer.
- Linux, Windows, or macOS.
- Network access to the configured upstream DNS resolver.

## Default Configuration

| Component | Default |
|---|---|
| DNS listener | `127.0.0.1:5353` |
| Upstream DNS | `1.1.1.1:53` |
| Web dashboard | `127.0.0.1:8080` |
| Data directory | `./data` |

The dashboard is restricted to a loopback address.

Do not expose the management API or dashboard to public networks.

## Build From Source

Clone the repository:

```bash
git clone https://github.com/IZR-Labs/IZR-Gate.git
cd IZR-Gate
```

Download dependencies:

```bash
go mod download
```

Build:

```bash
go build -o izrgate ./cmd/izrgate
```

Run:

```bash
./izrgate
```

On Windows:

```powershell
go build -o izrgate.exe ./cmd/izrgate
.\izrgate.exe
```

Keep `config.json` and the `web/` directory available alongside the application.

## Dashboard

After starting IZR Gate, open:

```text
http://127.0.0.1:8080
```

The dashboard communicates with the local management API.

## DNS Usage

The default DNS listener is:

```text
127.0.0.1:5353
```

Test a DNS query using:

```bash
dig @127.0.0.1 -p 5353 example.com
```

Or:

```bash
nslookup example.com 127.0.0.1
```

The default DNS port is `5353`, not the standard system DNS port `53`.

## Configuration

Example `config.json`:

```json
{
  "app_name": "IZR Gate Community",
  "dns_address": "127.0.0.1:5353",
  "upstream_dns": "1.1.1.1:53",
  "web_address": "127.0.0.1:8080",
  "data_directory": "./data",
  "log_level": "info"
}
```

The web dashboard must use `localhost` or a loopback IP address.

Remote dashboard access is not supported by this Community configuration.

## Data Storage

IZR Gate stores its local data in the configured data directory.

Default files:

```text
data/
├── rules.json
└── queries.jsonl
```

Back up the data directory before upgrading or replacing application files.

## Testing

Run all tests:

```bash
go test ./...
```

Run tests with the race detector:

```bash
go test -race -count=1 ./...
```

Run static analysis:

```bash
go vet ./...
```

Build all packages:

```bash
go build ./...
```

The GitHub Actions workflow performs automated tests, static analysis, dependency verification, and cross-platform builds.

## Security

Security is a core design priority.

- Keep the dashboard bound to localhost.
- Do not expose the management API publicly.
- Run IZR Gate with only the permissions it needs.
- Review configuration before deployment.
- Use the software only on systems and networks you own or are authorized to administer.
- Do not commit credentials, private keys, or personal data.
- Report security vulnerabilities privately through `SECURITY.md`.

DNS filtering does not prevent every possible bypass. VPNs, proxies, and encrypted DNS may bypass local DNS filtering.

Blocked domains currently receive `NXDOMAIN` responses.

## Documentation

Project documentation is available in `docs/`:

- Product requirements.
- Architecture.
- DNS mode.
- Gateway mode.
- Security model.
- Threat model.
- Community and Pro editions.
- Deployment.
- Roadmap.
- Architecture decisions.

## Contributing

Contributions, bug reports, and technical discussions are welcome.

Read `CONTRIBUTING.md` before submitting changes.

## License

The IZR Gate source code is licensed under the **Apache License, Version 2.0**.

See the `LICENSE` file for the full license text.

The IZR Labs and IZR Gate names, logos, and branding are governed separately by `TRADEMARKS.md`.

## Project

**IZR Gate Community**

Part of **IZR Labs**.

GitHub: https://github.com/IZR-Labs/IZR-Gate

Control your network. Your rules.
