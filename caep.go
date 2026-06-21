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
// Importing the package for its side effects registers every event type's
// decoder with go-secevent:
//
//	import (
//		secevent "github.com/hstern/go-secevent"
//		_ "github.com/hstern/go-caep" // registers the CAEP event decoders
//	)
//
//	set, _ := secevent.Parse(payload)
//	if ev, ok, _ := set.Events.Typed(caep.EventSessionRevoked); ok {
//		revoked := ev.(caep.SessionRevoked)
//		_ = revoked.InitiatingEntity
//	}
//
// Spec: https://openid.net/specs/openid-caep-1_0.html
package caep

// SpecVersion is the OpenID CAEP specification version this build implements.
const SpecVersion = "CAEP 1.0"

// eventTypeBase is the URI prefix every CAEP event-type identifier shares
// (CAEP 1.0 §3).
const eventTypeBase = "https://schemas.openid.net/secevent/caep/event-type/"

// CAEP 1.0 event-type URIs. Each is the key under which an event of the
// corresponding type appears in a SET's events claim, and the string its
// payload's EventTypeURI method returns.
const (
	// EventSessionRevoked identifies a Session Revoked event (CAEP 1.0 §3.2).
	EventSessionRevoked = eventTypeBase + "session-revoked"
	// EventTokenClaimsChange identifies a Token Claims Change event (§3.3).
	EventTokenClaimsChange = eventTypeBase + "token-claims-change"
	// EventCredentialChange identifies a Credential Change event (§3.4).
	EventCredentialChange = eventTypeBase + "credential-change"
	// EventAssuranceLevelChange identifies an Assurance Level Change event (§3.5).
	EventAssuranceLevelChange = eventTypeBase + "assurance-level-change"
	// EventSessionEstablished identifies a Session Established event (§3.6).
	EventSessionEstablished = eventTypeBase + "session-established"
	// EventSessionPresented identifies a Session Presented event (§3.7).
	EventSessionPresented = eventTypeBase + "session-presented"
	// EventDeviceComplianceChange identifies a Device Compliance Change event (§3.8).
	EventDeviceComplianceChange = eventTypeBase + "device-compliance-change"
	// EventRiskLevelChange identifies a Risk Level Change event (§3.9).
	EventRiskLevelChange = eventTypeBase + "risk-level-change"
)
