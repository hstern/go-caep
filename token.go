// Copyright 2026 The go-caep Authors
// SPDX-License-Identifier: Apache-2.0

package caep

import (
	"encoding/json"

	secevent "github.com/hstern/go-secevent"
)

// TokenClaimsChange is a Token Claims Change event (CAEP 1.0 §3.3), signaling
// that one or more token claims for the subject changed value. Claims is
// required (enforced by Validate).
//
// Each Claims value is kept as a json.RawMessage: the changed claims are
// arbitrary JSON, so their bytes round-trip unchanged rather than being coerced
// into a Go type.
type TokenClaimsChange struct {
	Base
	// Claims maps each changed claim name to its new value (required).
	Claims map[string]json.RawMessage `json:"claims,omitempty"`
	ext    map[string]json.RawMessage
}

// EventTypeURI reports the CAEP Token Claims Change event-type URI.
func (TokenClaimsChange) EventTypeURI() string { return EventTokenClaimsChange }

// MarshalJSON implements json.Marshaler, re-emitting any open-extension members.
func (e TokenClaimsChange) MarshalJSON() ([]byte, error) {
	type alias TokenClaimsChange
	return marshalEvent(alias(e), e.ext)
}

// UnmarshalJSON implements json.Unmarshaler, capturing unrecognized members.
func (e *TokenClaimsChange) UnmarshalJSON(b []byte) error {
	type alias TokenClaimsChange
	ext, err := unmarshalEvent(b, (*alias)(e))
	if err != nil {
		return err
	}
	e.ext = ext
	return nil
}

var _ secevent.Event = TokenClaimsChange{}
