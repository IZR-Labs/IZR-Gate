# Changelog

All notable changes to IZR Gate are documented in this file.

This project follows a simple release-based changelog.

## [Unreleased]

### Added

- DNS filtering over UDP and TCP.
- Domain block and allow rules.
- Parent-domain rule matching.
- Persistent local rule storage.
- DNS activity logging.
- Local management API.
- Local web dashboard.
- DNS server integration tests.
- API and DNS integration tests.
- UDP truncation fallback to TCP upstream.
- Cross-platform CI build targets.

### Security

- Loopback-only dashboard configuration.
- Local API request validation.
- Atomic configuration and rule-file writes.
- Restricted local management endpoints.
- Read-only GitHub Actions repository permissions.

### Documentation

- Updated Community Preview documentation.
- Added Apache License 2.0 information.
- Added separate trademark and branding policy.

### Limitations

- Gateway Mode is not implemented.
- Per-device policies are not available.
- Remote dashboard access is not supported.
- No production stability guarantee.
