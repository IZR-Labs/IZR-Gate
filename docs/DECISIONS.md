
# Architecture Decision Records

This document records important technical and product decisions.

## ADR-001: Local-First Architecture

Status: Accepted

Decision:
IZR Gate will operate locally by default.

Reason:
The product should not require an external cloud dashboard or mandatory cloud account.

## ADR-002: Two Operating Modes

Status: Accepted

Decision:
IZR Gate will support DNS Mode and Gateway Mode.

Reason:
DNS filtering and gateway enforcement have different requirements and capabilities.

## ADR-003: Web-Based Management

Status: Accepted

Decision:
The administrative interface will be browser-based and locally hosted.

Reason:
Users should not need a dedicated management application on every device.

## ADR-004: Go for Core Services

Status: Proposed

Decision:
Go is the proposed implementation language for core services.

Reason:
It provides a suitable foundation for network services and portable application binaries.

This decision will be validated during implementation.

## ADR-005: React and TypeScript

Status: Proposed

Decision:
React and TypeScript are proposed for the web dashboard.

Reason:
They provide a structured frontend development environment.

## ADR-006: SQLite

Status: Proposed

Decision:
SQLite is the proposed initial database.

Reason:
It provides persistent local storage without requiring a separate database server.

## ADR-007: nftables

Status: Proposed

Decision:
nftables is the first Linux firewall integration target.

Reason:
It provides native Linux packet filtering and network rule management.

## ADR-008: Separate Community and Pro Editions

Status: Accepted

Decision:
Community and Pro will have separate repositories and distributions.

Shared core components may be reused through a documented architecture and licensing model.

## ADR-009: Linux Gateway First

Status: Accepted

Decision:
Linux is the first Gateway Mode integration target.

Reason:
It allows controlled development and testing before expanding to other platforms.

## ADR-010: DNS Mode First

Status: Accepted

Decision:
DNS Mode will be implemented before Gateway Mode.

Reason:
It provides a smaller and more manageable initial implementation scope.

## Future Decisions

New architectural decisions must include:
- Decision identifier.
- Status.
- Context.
- Chosen approach.
- Alternatives considered.
- Consequences.

---

IZR Labs | IZR Pro
