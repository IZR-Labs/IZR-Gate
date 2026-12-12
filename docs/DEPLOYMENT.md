
# Deployment Guide

## 1. Overview

IZR Gate is designed as a self-hosted application with a local web management interface.

Deployment must account for the difference between running the application and controlling network traffic.

## 2. Deployment Modes

### DNS Mode

The service runs on a host and listens for DNS requests on a configured network interface.

Clients or the router must be configured to use the service.

### Gateway Mode

The host participates in network routing and applies supported firewall policies.

This requires network interface configuration and elevated network privileges.

## 3. Management Interface

The dashboard should bind to localhost by default.

Example:

http://localhost:8080

Local network access must be explicitly enabled and protected by authentication.

## 4. Deployment Targets

Potential targets:
- Linux.
- Windows.
- macOS.
- Docker-compatible systems.
- Supported gateway environments.

Support must be validated separately for each target.

## 5. Initial Deployment Priority

The first development target is Linux.

The architecture should remain portable where practical.

## 6. Docker

Docker deployment may simplify installation.

However, DNS port access, network modes, firewall capabilities, and privileged operations differ across platforms.

A standard container configuration must not claim Gateway Mode support unless the required network capabilities are correctly configured.

## 7. Configuration

Configuration must be:
- Validated.
- Documented.
- Persisted.
- Recoverable.
- Protected from unauthorized modification.

## 8. Backups

The system should support exporting configuration and restoring it safely.

Backup files may contain sensitive configuration and must be protected.

## 9. Upgrades

Upgrades must:
- Preserve compatible configuration.
- Detect incompatible versions.
- Avoid destructive migrations.
- Provide recovery guidance.
- Document breaking changes.

## 10. Operational Diagnostics

The application should provide:
- Service status.
- DNS status.
- Upstream resolver status.
- Database status.
- Firewall integration status where applicable.
- Recent error information.

## 11. Deployment Status

Deployment procedures will be finalized after implementation and integration testing.

---

IZR Labs | IZR Pro
