// Copyright 2026 The go-caep Authors
// SPDX-License-Identifier: Apache-2.0

// Package caep implements the OpenID Continuous Access Evaluation Profile
// (CAEP) 1.0 event vocabulary: the CAEP event-type URIs and their typed event
// payloads, registered into the go-secevent event registry so a Security Event
// Token's events decode to typed Go values.
//
// CAEP events ride inside an RFC 8417 Security Event Token (the go-secevent
// envelope). This package owns only the CAEP event payloads — one typed struct
// per event type, each carried under its event-type URI in a SET's events map.
//
// Spec: https://openid.net/specs/openid-caep-1_0.html
package caep

// SpecVersion is the OpenID CAEP specification version this build implements.
const SpecVersion = "CAEP 1.0"
