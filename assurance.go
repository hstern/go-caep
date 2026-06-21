// Copyright 2026 The go-caep Authors
// SPDX-License-Identifier: Apache-2.0

package caep

import (
	"encoding/json"

	secevent "github.com/hstern/go-secevent"
)

// AssuranceNamespace names the framework an assurance level is expressed in
// (CAEP 1.0 §3.5). The spec permits custom values, so decoding is lenient.
type AssuranceNamespace string

// The AssuranceNamespace values listed by CAEP 1.0 §3.5.
const (
	AssuranceNamespaceRFC8176     AssuranceNamespace = "RFC8176"
	AssuranceNamespaceRFC6711     AssuranceNamespace = "RFC6711"
	AssuranceNamespaceISOIEC29115 AssuranceNamespace = "ISO-IEC-29115"
	AssuranceNamespaceNISTIAL     AssuranceNamespace = "NIST-IAL"
	AssuranceNamespaceNISTAAL     AssuranceNamespace = "NIST-AAL"
	AssuranceNamespaceNISTFAL     AssuranceNamespace = "NIST-FAL"
)

// ChangeDirection reports whether an assurance level rose or fell (§3.5).
type ChangeDirection string

// The ChangeDirection values defined by CAEP 1.0 §3.5.
const (
	ChangeDirectionIncrease ChangeDirection = "increase"
	ChangeDirectionDecrease ChangeDirection = "decrease"
)

// AssuranceLevelChange is an Assurance Level Change event (CAEP 1.0 §3.5),
// signaling that the subject's identity-assurance level changed. Namespace and
// CurrentLevel are required (enforced by Validate); an omitted PreviousLevel
// means the previous level is unknown.
type AssuranceLevelChange struct {
	Base
	// Namespace is the assurance framework CurrentLevel is expressed in (required).
	Namespace AssuranceNamespace `json:"namespace,omitempty"`
	// CurrentLevel is the new assurance level, per Namespace (required).
	CurrentLevel string `json:"current_level,omitempty"`
	// PreviousLevel is the prior assurance level; omitted means unknown.
	PreviousLevel string `json:"previous_level,omitempty"`
	// ChangeDirection reports whether the level increased or decreased.
	ChangeDirection ChangeDirection `json:"change_direction,omitempty"`
	ext             map[string]json.RawMessage
}

// EventTypeURI reports the CAEP Assurance Level Change event-type URI.
func (AssuranceLevelChange) EventTypeURI() string { return EventAssuranceLevelChange }

// MarshalJSON implements json.Marshaler, re-emitting any open-extension members.
func (e AssuranceLevelChange) MarshalJSON() ([]byte, error) {
	type alias AssuranceLevelChange
	return marshalEvent(alias(e), e.ext)
}

// UnmarshalJSON implements json.Unmarshaler, capturing unrecognized members.
func (e *AssuranceLevelChange) UnmarshalJSON(b []byte) error {
	type alias AssuranceLevelChange
	ext, err := unmarshalEvent(b, (*alias)(e))
	if err != nil {
		return err
	}
	e.ext = ext
	return nil
}

var _ secevent.Event = AssuranceLevelChange{}
