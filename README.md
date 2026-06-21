# go-caep

a typed event vocabulary for the OpenID Continuous Access Evaluation Profile.

Implements **OpenID CAEP 1.0** (Final Specification, 2025-08-29). Spec:
<https://openid.net/specs/openid-caep-1_0.html>

## What this library is and is not

It is the CAEP event vocabulary: the CAEP event-type URIs and a typed Go struct
for each event payload — `session-revoked`, `token-claims-change`,
`credential-change`, `assurance-level-change`, `device-compliance-change`,
`session-established`, `session-presented`, and `risk-level-change` — together
with decoders registered into the
[`go-secevent`](https://github.com/hstern/go-secevent) event registry. Once
registered, a parsed Security Event Token's `events` decode to typed CAEP
values, and CAEP events can be built and encoded back into a SET.

CAEP is the "something changed about an ongoing session or credential" half of
the Shared Signals Framework. Each event is a JSON object carried under its
event-type URI in a SET's `events` map, sharing a common envelope
(`event_timestamp`, `initiating_entity`, `reason_admin`, `reason_user`) plus
event-specific fields. The subject is named by the SET's `sub_id`.

The following are deliberately out of scope and belong in dedicated libraries:

- **The SET envelope, parsing, validation, and the event registry** — these are
  [`go-secevent`](https://github.com/hstern/go-secevent) (RFC 8417). This
  library plugs its event types into that registry.
- **JWS signature verification / signing and transport** — a JOSE/Shared
  Signals transport layer hands `go-secevent` the decoded claims-set bytes.
- **RISC events** (the account-lifecycle half of Shared Signals) — a sibling
  vocabulary that registers into the same registry.

## Install

```bash
go get github.com/hstern/go-caep
```

## Status

**Pre-release.** The public API is under construction toward the first tagged
release, `v0.1.0`; as a `v0.x` series it may change per
[SemVer](https://semver.org/) before `v1.0.0`. Runtime dependencies: the
standard library plus `go-secevent` (which in turn uses `go-subjectid`).

## License

[Apache-2.0](LICENSE).
