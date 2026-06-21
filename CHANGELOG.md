# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/); this project adheres
to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.0] - 2026-06-21

### Added

- Typed payloads for all eight OpenID CAEP 1.0 event types — `SessionRevoked`,
  `TokenClaimsChange`, `CredentialChange`, `AssuranceLevelChange`,
  `DeviceComplianceChange`, `SessionEstablished`, `SessionPresented`, and
  `RiskLevelChange` — each implementing go-secevent's `Event` interface, with
  the common CAEP envelope (`event_timestamp`, `initiating_entity`,
  `reason_admin`, `reason_user`) factored into an embedded `Base`. Event-type
  URI constants and typed-constant sets for the enumerated values
  (`InitiatingEntity`, `CredentialType`, `ComplianceStatus`, `RiskLevel`, …).
- Decoders for every event type registered into go-secevent's registry from
  `init`, so a side-effect import (`import _ "github.com/hstern/go-caep"`) wires
  the whole CAEP vocabulary and `secevent.Events.Typed` yields typed values.
- `Put`, the producer-side helper that marshals a typed event into a SET's
  `events` map under its URI, and `Validate`, an opt-in check of the CAEP
  required-field MUSTs returning `errors.Is`-matchable sentinels.
- Byte-stable round-tripping: unrecognized members on any event are preserved
  as `json.RawMessage` and re-emitted, so forward-compatible (future-profile)
  fields survive a decode/encode cycle.
- `SpecVersion` constant pinning the implemented OpenID CAEP version, CI
  (build / vet / gofmt / race test / lint), and a `govulncheck` workflow.
