
# System Architecture

## 1. Overview

IZR Gate uses a modular architecture separating network processing, policy evaluation, storage, API services, and the web interface.

The architecture must support two deployment modes:

- DNS Mode.
- Gateway Mode.

## 2. High-Level Components

### Core
Coordinates application services and lifecycle management.

### DNS Engine
Receives and processes DNS requests.

Responsibilities:
- Parse DNS requests.
- Normalize domain names.
- Request policy evaluation.
- Apply filtering decisions.
- Forward permitted queries to configured upstream resolvers.
- Return appropriate DNS responses.

### Policy Engine
Evaluates domain requests against configured rules.

Responsibilities:
- Rule matching.
- Allow and block decisions.
- Rule priority.
- Policy validation.
- Consistent evaluation results.

### Storage
Provides persistent configuration and operational data.

Initial database: SQLite.

Responsibilities:
- Domain rules.
- Application configuration.
- Blocklist metadata.
- Administrative audit records.
- Selected operational logs.

### API
Provides a controlled interface between the core and dashboard.

Responsibilities:
- Authentication.
- Configuration operations.
- Rule management.
- Status reporting.
- Activity queries.

### Web Dashboard
Provides local browser-based administration.

The dashboard must not independently implement filtering decisions.

### Firewall Integration
Provides platform-specific network enforcement.

The first target is Linux using nftables.

## 3. DNS Request Flow

1. A client sends a DNS query to IZR Gate.
2. The DNS Engine validates and normalizes the query.
3. The Policy Engine evaluates applicable rules.
4. The DNS Engine applies the decision.
5. Blocked queries receive the configured blocking response.
6. Permitted queries are forwarded to an upstream resolver.
7. The response is returned to the client.
8. Relevant activity is recorded.

## 4. Management Flow

1. An administrator opens the local dashboard.
2. The API authenticates the session.
3. The administrator submits a configuration change.
4. The API validates the request.
5. The Core applies the change safely.
6. Storage persists the configuration.
7. The dashboard receives the updated state.

## 5. Component Boundaries

Network processing must not depend on frontend implementation details.

The policy engine must be independently testable.

Storage access must be isolated behind defined interfaces.

Operating-system-specific firewall code must not be mixed with domain policy logic.

## 6. Deployment Architecture

The application should support a local service deployment.

The dashboard and API may be served by the same application process initially.

DNS processing should remain logically independent from the dashboard.

Gateway integration must be isolated behind platform-specific adapters.

## 7. Technology Direction

- Go for core services and backend.
- React and TypeScript for the dashboard.
- SQLite for initial persistent storage.
- nftables for Linux firewall integration.
- Docker for supported deployments.

Final technology decisions must be recorded in DECISIONS.md.

## 8. Reliability

- Validate configuration before applying it.
- Avoid partial policy updates.
- Preserve the last known valid configuration.
- Handle upstream DNS failures.
- Provide clear operational status.
- Avoid unsafe firewall changes.

## 9. Future Extensions

Potential extensions include:
- Additional operating system adapters.
- OpenWrt integration.
- Advanced policy engines.
- Pro edition integration.
- Additional storage backends.

Extensions must preserve the separation of responsibilities.

---

IZR Labs | IZR Pro
