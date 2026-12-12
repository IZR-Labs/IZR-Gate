
# Community and Pro Editions

## 1. Overview

IZR Gate will be distributed in two separate editions.

Community is the open-source edition.

Pro is a separate commercial product.

Both editions may use shared core components under a clearly defined technical and licensing arrangement.

## 2. Community

Community is designed for self-hosted network-wide filtering.

Planned capabilities:
- DNS Mode.
- Global domain blocklists.
- Global allowlists.
- Local web dashboard.
- Basic activity logs.
- Basic configuration management.
- Gateway Mode as implementation matures.

Community will remain useful without requiring a Pro subscription.

## 3. Pro

Pro is intended for users and organizations requiring advanced management.

Planned capabilities:
- Per-device policies.
- Advanced policy profiles.
- Scheduling.
- Advanced analytics.
- Extended firewall controls.
- Additional administrative capabilities.

## 4. Repository Separation

Community and Pro must have separate source repositories and release distributions.

The shared core must have a clearly defined ownership and licensing model.

Pro must not depend on undocumented modifications to Community.

## 5. Shared Components

Shared components may include:
- DNS processing.
- Policy evaluation.
- Core interfaces.
- Common data structures.
- Selected network integration components.

Edition-specific functionality must remain separate.

## 6. Compatibility

Shared components should use versioned interfaces.

Changes to shared interfaces must be documented.

Both editions must define supported core versions.

## 7. Licensing

Apache License 2.0 is a candidate for Community.

The final licensing decision must be reviewed before publication.

Pro licensing, distribution, and commercial terms will be defined separately.

## 8. Commercial Model

No pricing or payment system is defined at this stage.

Commercial distribution methods will be evaluated after the Community architecture and product scope are stable.

## 9. Development Rule

Do not introduce Pro-only code into the Community repository without an explicit architectural and licensing decision.

---

IZR Labs | IZR Pro
