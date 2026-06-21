# AGENTS.md — go-caep

Go library implementing the OpenID Continuous Access Evaluation Profile (CAEP)
1.0 event vocabulary.

## Dependencies

- **Runtime: standard library plus the Security Event Token sibling.** The only
  non-stdlib runtime dependency is
  [`github.com/hstern/go-secevent`](https://github.com/hstern/go-secevent)
  (RFC 8417), whose event registry this library registers its CAEP event
  decoders into — depending on it is the library's reason to exist, not an
  exception to argue. `go-secevent` in turn pulls
  [`go-subjectid`](https://github.com/hstern/go-subjectid) (RFC 9493). Any
  *other* runtime dependency needs a discussion and a justification in the PR
  description; the default answer is "no" — this library is an event-payload
  codec and should not grow a JOSE, HTTP, or crypto dependency (those concerns
  live in sibling libraries).
- **Tests: standard library only by default.** Test-only deps still need a
  one-line justification.
- **Build-time tooling: unconstrained.** Generators, linters, and release
  tooling are invoked via `go run` with a pinned version (see the CI `lint`
  job) or live under `tools/` (separate `go.mod`); they never end up in library
  users' `go.sum`.
- **`go.mod`**: keep the `module` path stable at `github.com/hstern/go-caep`
  (no `/vN` suffix for v0.x/v1.x — Go SemVer rule). Major-version bumps follow
  the `go-jose` branch pattern.

## What this library is (and is not)

The CAEP event vocabulary: one typed struct per CAEP 1.0 event type, each
implementing `go-secevent`'s `Event` interface and registered with a decoder
through that library's registry. A consumer that imports this package for its
side effects (`import _ "github.com/hstern/go-caep"`) gets every CAEP event
type wired in, so a parsed SET's `events` decode to typed CAEP values.

Deliberately out of scope, in dedicated libraries:

- **The SET envelope, parsing, validation, and the registry mechanism** —
  `go-secevent`.
- **JWS sign/verify, streams, delivery, endpoints** — a Shared Signals
  transport's concern.
- **RISC events** — a sibling vocabulary registering into the same registry.

## Conventions

- Every `.go` file starts with the two-line copyright + SPDX header (see any
  existing source file).
- Lenient unmarshal, strict marshal: decoders tolerate anything well-formed and
  preserve unrecognized members byte-stably; an opt-in `Validate` enforces the
  CAEP required-field MUSTs.
- Open / forward-compatible fields are `json.RawMessage` for byte-stable
  round-trips — never `map[string]any`.
- Registration is `secevent.RegisterEventType(uri, decode)` called from an
  `init` function — one URI constant, one payload struct, one registration call
  per event type. `init` is *where* you register; there is no separate
  registration API.
- The subject is the SET's `sub_id`, never a field inside a CAEP event.
