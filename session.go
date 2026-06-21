// Copyright 2026 The go-caep Authors
// SPDX-License-Identifier: Apache-2.0

package caep

import (
	"encoding/json"

	secevent "github.com/hstern/go-secevent"
)

// SessionRevoked is a Session Revoked event (CAEP 1.0 §3.2). It has no
// event-specific fields; it signals that the sessions of the SET's subject are
// revoked, so tokens issued before EventTimestamp should no longer be honored.
type SessionRevoked struct {
	Base
	ext map[string]json.RawMessage
}

// EventTypeURI reports the CAEP Session Revoked event-type URI.
func (SessionRevoked) EventTypeURI() string { return EventSessionRevoked }

// MarshalJSON implements json.Marshaler, re-emitting any open-extension members.
func (e SessionRevoked) MarshalJSON() ([]byte, error) {
	type alias SessionRevoked
	return marshalEvent(alias(e), e.ext)
}

// UnmarshalJSON implements json.Unmarshaler, capturing unrecognized members.
func (e *SessionRevoked) UnmarshalJSON(b []byte) error {
	type alias SessionRevoked
	ext, err := unmarshalEvent(b, (*alias)(e))
	if err != nil {
		return err
	}
	e.ext = ext
	return nil
}

// SessionEstablished is a Session Established event (CAEP 1.0 §3.6), signaling
// that a new session was created for the subject. All fields are optional.
type SessionEstablished struct {
	Base
	// FingerprintUA is a fingerprint of the session's user agent (fp_ua).
	FingerprintUA string `json:"fp_ua,omitempty"`
	// ACR is the Authentication Context Class Reference of the session.
	ACR string `json:"acr,omitempty"`
	// AMR is the set of Authentication Methods References for the session.
	AMR []string `json:"amr,omitempty"`
	// ExtID is an external session identifier for correlation.
	ExtID string `json:"ext_id,omitempty"`
	ext   map[string]json.RawMessage
}

// EventTypeURI reports the CAEP Session Established event-type URI.
func (SessionEstablished) EventTypeURI() string { return EventSessionEstablished }

// MarshalJSON implements json.Marshaler, re-emitting any open-extension members.
func (e SessionEstablished) MarshalJSON() ([]byte, error) {
	type alias SessionEstablished
	return marshalEvent(alias(e), e.ext)
}

// UnmarshalJSON implements json.Unmarshaler, capturing unrecognized members.
func (e *SessionEstablished) UnmarshalJSON(b []byte) error {
	type alias SessionEstablished
	ext, err := unmarshalEvent(b, (*alias)(e))
	if err != nil {
		return err
	}
	e.ext = ext
	return nil
}

// SessionPresented is a Session Presented event (CAEP 1.0 §3.7), signaling that
// an existing session was presented to a receiver. All fields are optional.
type SessionPresented struct {
	Base
	// FingerprintUA is a fingerprint of the session's user agent (fp_ua).
	FingerprintUA string `json:"fp_ua,omitempty"`
	// ExtID is an external session identifier for correlation.
	ExtID string `json:"ext_id,omitempty"`
	ext   map[string]json.RawMessage
}

// EventTypeURI reports the CAEP Session Presented event-type URI.
func (SessionPresented) EventTypeURI() string { return EventSessionPresented }

// MarshalJSON implements json.Marshaler, re-emitting any open-extension members.
func (e SessionPresented) MarshalJSON() ([]byte, error) {
	type alias SessionPresented
	return marshalEvent(alias(e), e.ext)
}

// UnmarshalJSON implements json.Unmarshaler, capturing unrecognized members.
func (e *SessionPresented) UnmarshalJSON(b []byte) error {
	type alias SessionPresented
	ext, err := unmarshalEvent(b, (*alias)(e))
	if err != nil {
		return err
	}
	e.ext = ext
	return nil
}

// Compile-time checks that the session events satisfy secevent.Event.
var (
	_ secevent.Event = SessionRevoked{}
	_ secevent.Event = SessionEstablished{}
	_ secevent.Event = SessionPresented{}
)
