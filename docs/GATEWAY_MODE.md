
# Gateway Mode

## 1. Overview

Gateway Mode is designed to provide network-level enforcement by placing IZR Gate at an authorized network routing point.

Unlike DNS Mode, Gateway Mode can integrate with firewall policies.

The initial implementation target is Linux.

## 2. Network Position

A typical deployment places the IZR Gate host between the local network and its upstream connection.

Example:

Internet
    |
Upstream Router
    |
IZR Gate Gateway
    |
Local Network
    |
Client Devices

Actual topology depends on the deployment environment.

## 3. Responsibilities

Gateway Mode may provide:

- Firewall rule management.
- Network traffic enforcement.
- DNS traffic restrictions.
- Controlled forwarding.
- Network interface monitoring.
- Rule validation.
- Firewall state reporting.

## 4. Linux Integration

The first target is nftables.

The integration layer must:
- Inspect current firewall state.
- Apply only explicitly managed rules.
- Use dedicated tables or chains.
- Avoid modifying unrelated firewall configuration.
- Validate changes before activation.
- Support safe rollback.
- Report failures clearly.

## 5. Privileges

Gateway operation requires appropriate network privileges.

The application should not run all components with unrestricted administrative privileges.

Privileged firewall operations should be isolated behind a narrowly scoped integration component where practical.

## 6. DNS Enforcement

Gateway Mode may enforce DNS usage through supported network rules.

However, DNS enforcement alone cannot guarantee prevention of encrypted DNS, VPNs, proxies, or all alternative traffic paths.

Additional controls must be evaluated individually.

## 7. Failure Handling

The system must define behavior for:
- Firewall integration failures.
- Gateway service crashes.
- Network interface changes.
- Invalid rules.
- Partial configuration updates.
- Host restarts.

The system must avoid applying unvalidated firewall changes.

A recovery mechanism must preserve administrator access and avoid accidental network lockout.

## 8. Platform Support

Linux is the initial implementation target.

Windows, macOS, and OpenWrt require separate feasibility research and platform-specific integration.

Running the dashboard on these systems does not automatically grant gateway capabilities.

## 9. Safety Requirements

- Never flush unrelated firewall rules.
- Never overwrite administrator-managed rules.
- Keep a recoverable previous configuration.
- Require explicit confirmation for disruptive network changes.
- Provide clear diagnostics.
- Test in isolated environments before production use.

## 10. Development Status

Gateway Mode is a planned capability.

No production enforcement functionality is claimed by this document.

---

IZR Labs | IZR Pro
