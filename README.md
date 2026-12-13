
# IZR Gate Community

**A Local-First DNS Filtering and Network Access Control Engine.**

IZR Gate is an open-source DNS filtering engine built with Go. It provides domain-level filtering, custom rules, DNS activity logging, and a local web dashboard.

Developed by **IZR Labs**.

<p align="center">
  <strong>IZR Labs · IZR Security</strong>
</p>

---

## Project Status

**Community Preview — v0.1.0**

IZR Gate is under active development. The current Community edition provides a functional DNS filtering engine and local management API.

This release is intended for testing and evaluation, not production-critical deployment.

## Features

- DNS filtering over UDP and TCP.
- Domain block and allow rules.
- Persistent local rule storage.
- DNS query activity logging.
- Local HTTP API.
- Local web dashboard.
- Runtime rule updates without restarting the DNS server.
- Go-based implementation.
- Cross-platform build support.

## Architecture

```text
                 Client Device
                       |
                       v
                IZR Gate DNS
                       |
              +--------+--------+
              |                 |
              v                 v
         Rule Engine        DNS Upstream
              |                 |
              v                 v
        Block / Allow       DNS Response
              |
              v
          Query Logs

             Local API
                |
                v
          Web Dashboard
```

## Default Configuration

| Component | Default |
|---|---|
| DNS Listener | 127.0.0.1:5353 |
| Upstream DNS | 1.1.1.1:53 |
| Web Dashboard | 127.0.0.1:8080 |
| Data Directory | ./data |

The DNS listener and dashboard default to loopback addresses.

Do not expose the dashboard or management API to public networks without implementing and validating appropriate authentication and access controls.

## Requirements

- Go 1.24 or newer.
- A supported operating system.
- Network access to the configured upstream DNS resolver.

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

## Dashboard

After starting the application, open:

```text
http://127.0.0.1:8080
```

The dashboard communicates with the local API.

## DNS Usage

The default DNS listener is:

```text
127.0.0.1:5353
```

For example, test a DNS query using:

```bash
dig @127.0.0.1 -p 5353 example.com
```

Or:

```bash
nslookup example.com 127.0.0.1
```

The default DNS port is 5353, not the standard system DNS port 53.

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

The CI workflow checks tests, static analysis, builds, and supported cross-platform targets.

## Current Limitations

The Community edition currently provides global domain-level filtering.

The following capabilities are not implemented in this release:

- Per-device filtering policies.
- Advanced device identification and management.
- Gateway Mode.
- Production-grade remote administration.
- Authenticated remote dashboard access.
- Enterprise policy management.

These capabilities may be considered for future IZR Gate Pro development.

## Security

Security is a core design priority.

- Keep the dashboard bound to localhost.
- Do not expose the management API publicly.
- Review configuration before deployment.
- Do not run the application with unnecessary privileges.
- Report security vulnerabilities privately.

Read [SECURITY.md](SECURITY.md).

## Documentation

Project documentation is available in the `docs/` directory:

- Product Requirements
- Architecture
- DNS Mode
- Gateway Mode
- Security Model
- Threat Model
- Community and Pro
- Deployment
- Roadmap
- Architecture Decisions

## Contributing

Contributions, bug reports, and technical discussions are welcome.

Read [CONTRIBUTING.md](CONTRIBUTING.md) before submitting changes.

## License

No open-source license has been selected for this repository yet. All rights are reserved unless a license is added.

## Project

**IZR Gate Community**

Part of **IZR Labs**.

GitHub: https://github.com/IZR-Labs/IZR-Gate
