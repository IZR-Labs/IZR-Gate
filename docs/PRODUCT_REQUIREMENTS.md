
# Product Requirements

## 1. Purpose

This document defines the functional and non-functional requirements of IZR Gate.

## 2. Functional Requirements

### FR-01: Domain Filtering
The system must evaluate DNS queries against configured filtering rules.

### FR-02: Allowlisting
Administrators must be able to explicitly allow selected domains.

### FR-03: Blocklisting
Administrators must be able to block selected domains.

### FR-04: Rule Matching
The system should support:
- Exact domain matching.
- Subdomain matching.
- Wildcard patterns where explicitly supported.
- Rule priority and conflict resolution.

### FR-05: Local Dashboard
The system must provide a browser-based administrative interface.

### FR-06: Configuration Management
Administrators must be able to manage filtering settings through the dashboard.

### FR-07: Activity Logging
The system must record relevant filtering decisions and administrative changes.

### FR-08: Persistence
Configuration must survive application restarts.

### FR-09: DNS Mode
The system must support standalone DNS filtering.

### FR-10: Gateway Mode
The architecture must support gateway-based traffic enforcement through platform-specific integration.

## 3. Non-Functional Requirements

### Performance
- Efficient DNS request processing.
- Low resource consumption.
- Predictable behavior under concurrent requests.

### Reliability
- Configuration validation before activation.
- Safe handling of invalid rules.
- Controlled startup and shutdown.
- Recovery from service failures.

### Security
- Authenticated administration.
- Restricted management access.
- Input validation.
- Least-privilege execution.
- Secure defaults.

### Portability
The application architecture should separate platform-independent logic from operating-system-specific network integration.

### Maintainability
Core components must have clear responsibilities and testable interfaces.

## 4. Initial Release Scope

The initial Community release should prioritize:

1. DNS filtering.
2. Domain allowlisting and blocklisting.
3. Local configuration API.
4. Local web dashboard.
5. Persistent storage.
6. Basic activity logs.
7. Installation and configuration documentation.

Gateway Mode will be developed after the DNS foundation is stable.

## 5. Out of Scope

The initial release will not include:

- Guaranteed VPN blocking.
- Guaranteed encrypted DNS prevention.
- Deep packet inspection.
- Traffic interception through TLS certificates.
- Cloud-based administration.
- Per-device policy management in Community.

## 6. Acceptance Criteria

A feature is not considered complete until:

- Its implementation is documented.
- Relevant automated tests exist.
- Failure cases have been considered.
- Security implications have been reviewed.
- The feature works in a supported environment.
- Documentation reflects actual behavior.

## 7. Requirement Changes

Changes to product requirements must be documented and reviewed before implementation.

---

IZR Labs | IZR Pro
