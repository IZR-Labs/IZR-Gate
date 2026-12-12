
# Threat Model

## 1. Scope

This document identifies major threats affecting IZR Gate.

It is an initial threat model and must evolve with the implementation.

## 2. Assets

Protected assets include:

- Administrative credentials.
- Network configuration.
- Filtering policies.
- Firewall configuration.
- Operational logs.
- Backup files.
- Service availability.

## 3. Threat Actors

Potential threat actors include:

- Unauthorized local network users.
- Malicious clients.
- Compromised devices.
- Remote attackers where management access is exposed.
- Malicious or compromised dependencies.
- Administrators making accidental unsafe changes.

## 4. Threat Scenarios

### Unauthorized Dashboard Access
An attacker attempts to access the management interface.

Mitigations:
- Authentication.
- Restricted binding.
- Session protection.
- Authorization checks.

### DNS Resource Exhaustion
A client sends excessive or malformed DNS requests.

Mitigations:
- Request limits.
- Timeouts.
- Input validation.
- Resource monitoring.

### Malicious Configuration
An administrator or attacker submits unsafe configuration.

Mitigations:
- Schema validation.
- Safe defaults.
- Audit records.
- Controlled activation.

### Firewall Misconfiguration
An incorrect rule disrupts network connectivity.

Mitigations:
- Validation.
- Transactional changes where supported.
- Rollback.
- Recovery access.

### Log Exposure
Sensitive browsing-related information is accessed by an unauthorized party.

Mitigations:
- Data minimization.
- Restricted file permissions.
- Retention controls.
- Administrative access protection.

### Supply Chain Compromise
A dependency or distributed package is compromised.

Mitigations:
- Dependency review.
- Version pinning where appropriate.
- Integrity verification.
- Trusted release processes.

## 5. Out of Scope

The initial threat model does not guarantee protection against:

- A fully compromised host operating system.
- Physical access by a privileged attacker.
- A malicious administrator.
- All VPN or encrypted DNS bypass methods.
- Attacks outside the configured enforcement point.

## 6. Risk Assessment

Each identified threat should be evaluated by:
- Likelihood.
- Impact.
- Existing mitigations.
- Residual risk.
- Required follow-up work.

## 7. Review

This document must be reviewed before major releases and whenever new privileged capabilities are introduced.

---

IZR Labs | IZR Pro
