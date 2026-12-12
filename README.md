
# IZR Gate

**Network Access Control & Domain Filtering**

IZR Gate is a local-first network access control platform designed to provide centralized domain filtering and network policy management through a local web interface.

Developed by **IZR Labs** under **IZR Pro**.

---

## Overview

IZR Gate aims to make network-level access control accessible through a straightforward, self-hosted management interface.

The platform is designed around two operating modes:

- **DNS Mode:** Domain filtering through a dedicated local DNS service.
- **Gateway Mode:** Network traffic enforcement through gateway and firewall integration.

Both modes are designed to operate independently of an external cloud dashboard.

## Core Principles

- Local-first architecture
- Simple deployment and management
- Centralized network policy control
- Privacy-focused operation
- Modular and extensible components
- Secure configuration by default

## Editions

### Community

The open-source edition of IZR Gate.

Planned capabilities include:

- Network-wide domain filtering
- Global blocklists and allowlists
- Local web dashboard
- Basic activity logging
- DNS Mode
- Gateway Mode

### Pro

A separate commercial edition built around the IZR Gate architecture.

Planned capabilities include:

- Per-device access policies
- Advanced policy management
- Scheduling and policy profiles
- Advanced analytics
- Extended firewall controls

Community and Pro will have separate repositories and distributions, with shared core components where appropriate.

## Architecture

The proposed architecture consists of:

| Component | Responsibility |
| --- | --- |
| Core | Main application logic |
| DNS Engine | DNS request processing and filtering |
| Policy Engine | Rule evaluation and policy management |
| API | Communication between the core and dashboard |
| Web Dashboard | Local administration interface |
| Storage | Configuration and activity data |
| Firewall Integration | Gateway traffic enforcement |

## Technology

Proposed technologies:

- Go
- React
- TypeScript
- SQLite
- nftables
- Docker

Technology choices will be finalized during the architecture and research phase.

## Deployment

IZR Gate is intended to support multiple deployment environments.

The initial development focus is a cross-platform application architecture, with Linux Gateway integration as an initial network enforcement target.

Actual network control capabilities depend on operating system support, network configuration, and required privileges.

## Security & Privacy

Security and privacy are fundamental design requirements.

IZR Gate aims to:

- Keep management local by default.
- Avoid unnecessary external data collection.
- Protect administrative access.
- Apply least-privilege principles.
- Maintain transparent configuration and activity records.

DNS filtering alone cannot guarantee prevention of VPN, encrypted DNS, proxy, or other bypass methods.

## Project Status

**Early development.**

The project is currently in its planning and architecture stage.

No production-ready functionality is currently claimed.

## Project Structure

The repository structure and implementation details will evolve as development progresses.

## Responsible Use

IZR Gate is intended for networks that users own or are explicitly authorized to administer.

Users are responsible for complying with applicable laws and obtaining appropriate authorization before applying network restrictions.

## Organization

**IZR Labs**

IZR Pro

[GitHub Organization](https://github.com/IZR-Labs)

---

**IZR Gate**

*Control your network. Your rules.*
