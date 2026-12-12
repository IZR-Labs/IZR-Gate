
# IZR Gate
## Product Overview

**Product:** IZR Gate  
**Organization:** IZR Labs  
**Division:** IZR Pro  
**Category:** Network Access Control  
**Deployment Model:** Self-hosted, Local-first  
**Status:** Planning and Architecture

---

## 1. Introduction

IZR Gate is a self-hosted network access control platform designed to provide centralized domain filtering and network policy management through a local web interface.

It allows network administrators to manage access rules from a single control panel without requiring a dedicated application on every client device.

The platform is designed for home networks, small organizations, and environments that require straightforward network-level access management.

## 2. Problem Statement

Network administrators often rely on separate tools and configurations to control domain access across connected devices.

Common challenges include:

- Managing domain restrictions across multiple devices.
- Maintaining consistent filtering rules.
- Managing allowlists and blocklists.
- Monitoring filtering activity.
- Configuring network-level controls.
- Understanding which devices are using network services.

IZR Gate aims to bring these capabilities into one locally managed platform.

## 3. Product Objectives

The primary objectives are:

1. Provide centralized domain filtering.
2. Offer a simple local web management interface.
3. Support network-wide filtering without installing software on every client device.
4. Support DNS-based and gateway-based deployment.
5. Keep configuration and operational data locally stored by default.
6. Provide a modular architecture suitable for future expansion.
7. Maintain clear separation between Community and Pro editions.

## 4. Target Users

### Home Network Administrators

Users who want to manage domain access across their home network.

### Small Organizations

Administrators who need centralized network filtering and basic access policies.

### Technical Users

Users who prefer self-hosted tools and locally managed infrastructure.

## 5. Operating Modes

IZR Gate is designed around two distinct operating modes.

### 5.1 DNS Mode

DNS Mode operates as a local DNS filtering service.

Network devices send DNS requests to IZR Gate, which evaluates the requested domains against configured policies.

The service then applies the appropriate filtering decision.

Planned capabilities:

- Domain blocking.
- Domain allowlisting.
- Exact domain matching.
- Wildcard and subdomain rules.
- Custom blocklists.
- Basic filtering logs.
- Local DNS service configuration.

DNS Mode does not automatically control all network traffic.

Devices using independent DNS resolvers, encrypted DNS, VPNs, proxies, or direct IP connections may bypass DNS-based restrictions.

### 5.2 Gateway Mode

Gateway Mode operates as a network gateway with traffic enforcement capabilities.

Network traffic is routed through the device running IZR Gate, allowing supported firewall policies to be applied.

Planned capabilities:

- Gateway traffic inspection at the network policy level.
- Firewall rule integration.
- DNS enforcement where technically supported.
- Network-level policy enforcement.
- Safe firewall configuration and recovery.

Gateway Mode requires appropriate routing configuration, network interfaces, operating system support, and administrative privileges.

It is not equivalent to simply running the web dashboard on a computer.

## 6. Web Management Interface

IZR Gate will provide a browser-based administrative dashboard.

The dashboard is hosted locally by the IZR Gate service.

Example local address:

`http://localhost:8080`

Authorized devices on the same network may also access the dashboard through the host's local network address when remote local access is enabled.

The interface will provide:

- System overview.
- Domain management.
- Blocklist management.
- Device visibility.
- Policy configuration.
- Activity logs.
- System settings.

The dashboard is an administrative interface, not the network filtering engine itself.

## 7. Product Editions

### 7.1 Community Edition

Community is the open-source edition.

Its purpose is to provide useful network-wide filtering capabilities that users can self-host and operate.

Planned scope:

- Global domain filtering.
- Global allowlisting.
- Basic blocklist management.
- Local web dashboard.
- Basic activity logs.
- DNS Mode.
- Gateway Mode.

Individual device policies are outside the initial Community scope.

### 7.2 Pro Edition

Pro is a separate commercial product with its own repository and distribution.

It will use shared core components where technically and legally appropriate.

Planned scope:

- Per-device access policies.
- Advanced policy profiles.
- Scheduling.
- Advanced analytics.
- Extended firewall controls.
- Advanced management capabilities.

Pro will be developed separately from Community.

## 8. Deployment Philosophy

IZR Gate should be straightforward to install and operate.

The architecture should support multiple deployment methods where practical.

Potential deployment targets include:

- Windows.
- Linux.
- macOS.
- Docker-compatible environments.
- Supported network gateway systems.

Not every deployment target will provide identical network enforcement capabilities.

The first network integration target is Linux Gateway.

## 9. Privacy Principles

IZR Gate follows a local-first approach.

Design principles:

- Local data storage by default.
- No mandatory cloud account.
- No external dashboard dependency.
- No unnecessary telemetry.
- Transparent activity logging.
- Administrative access protection.
- Clear data retention controls.

Any future external service must be optional and explicitly documented.

## 10. Product Non-Goals

The following are not guaranteed product capabilities:

- Preventing every possible VPN bypass.
- Controlling devices outside the managed network.
- Filtering traffic that does not pass through the configured enforcement point.
- Providing identical firewall capabilities across all operating systems.
- Replacing a full enterprise firewall.
- Performing unrestricted traffic interception.

IZR Gate focuses on practical, transparent network access control.

## 11. Development Priorities

Development will follow this order:

1. Product and architecture documentation.
2. Core application foundation.
3. DNS filtering engine.
4. Local management API.
5. Web dashboard.
6. Network integration.
7. Gateway Mode.
8. Security hardening.
9. Community release.
10. Pro development.

## 12. Project Status

IZR Gate is currently in the planning and architecture phase.

The capabilities described in this document are product objectives and planned functionality. They must not be interpreted as already implemented features.

---

**IZR Labs | IZR Pro**

IZR Gate
