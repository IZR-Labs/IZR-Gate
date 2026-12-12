
# DNS Mode

## 1. Overview

DNS Mode provides domain filtering through a local DNS resolver service.

It is the first planned operating mode of IZR Gate.

The service receives DNS queries from configured network clients and evaluates them against administrator-defined policies.

## 2. Operating Model

Clients must be configured to use the IZR Gate DNS service.

This can be achieved through:
- Router DHCP DNS configuration.
- Manual DNS configuration on clients.
- Supported network configuration tools.

The service does not automatically redirect every DNS request on an arbitrary network.

## 3. Processing Pipeline

1. Receive DNS query.
2. Validate request.
3. Normalize queried domain.
4. Evaluate policy.
5. Determine allow or block decision.
6. Forward allowed queries to upstream DNS.
7. Return response.
8. Record relevant activity.

## 4. Domain Rules

The policy system should support:

### Exact Match
A rule targeting one specific domain.

### Subdomain Matching
A rule applying to a domain and its descendants, according to documented matching semantics.

### Allow Rules
Explicit permission for matching domains.

### Block Rules
Explicit denial for matching domains.

### Rule Precedence
Rule precedence must be deterministic and documented.

The initial recommended policy is:
- Explicit allow rules override matching block rules.
- More specific rules should take precedence where applicable.
- Invalid or conflicting configurations must be rejected or resolved predictably.

## 5. Upstream DNS

The system must support configurable upstream resolvers.

Requirements:
- Configurable resolver addresses.
- Connection timeout handling.
- Upstream failure reporting.
- Safe response handling.
- No silent fallback to an unconfigured resolver.

Encrypted upstream DNS may be considered in a later implementation phase.

## 6. Blocking Responses

The implementation must define supported blocking response behavior.

Potential options:
- NXDOMAIN.
- REFUSED.
- Configurable local response.

The selected behavior must be documented and tested.

## 7. Logging

Activity records may include:
- Query timestamp.
- Queried domain.
- Filtering decision.
- Matching rule identifier.
- Response status.

Logging must be configurable to reduce unnecessary retention of browsing-related data.

## 8. Limitations

DNS Mode does not guarantee enforcement over:
- Independent DNS resolvers.
- DNS over HTTPS.
- DNS over TLS.
- VPN tunnels.
- Proxy services.
- Direct IP connections.

Network configuration can improve enforcement but does not make DNS filtering universally bypass-proof.

## 9. Security

- Validate DNS messages.
- Limit resource consumption.
- Avoid exposing an open resolver.
- Restrict administrative interfaces.
- Handle malformed requests safely.
- Apply sensible request timeouts.

## 10. Testing

Tests must cover:
- Allowed domains.
- Blocked domains.
- Subdomain behavior.
- Rule conflicts.
- Invalid queries.
- Upstream failures.
- Concurrent requests.
- Configuration reloads.

---

IZR Labs | IZR Pro
