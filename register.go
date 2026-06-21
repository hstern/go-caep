// Copyright 2026 The go-caep Authors
// SPDX-License-Identifier: Apache-2.0

package caep

import (
	"encoding/json"

	secevent "github.com/hstern/go-secevent"
)

// init registers a decoder for every CAEP event type with go-secevent's event
// registry, so importing this package for its side effects wires the whole CAEP
// vocabulary in (the database/sql-driver idiom). RegisterEventType is the only
// registration entry point; init is where it is called, not an alternative to
// it. Registration is process-wide and permanent, and panics on a duplicate
// URI — each event type is registered exactly once, here.
func init() {
	secevent.RegisterEventType(EventSessionRevoked, decode[SessionRevoked])
	secevent.RegisterEventType(EventTokenClaimsChange, decode[TokenClaimsChange])
	secevent.RegisterEventType(EventCredentialChange, decode[CredentialChange])
	secevent.RegisterEventType(EventAssuranceLevelChange, decode[AssuranceLevelChange])
	secevent.RegisterEventType(EventSessionEstablished, decode[SessionEstablished])
	secevent.RegisterEventType(EventSessionPresented, decode[SessionPresented])
	secevent.RegisterEventType(EventDeviceComplianceChange, decode[DeviceComplianceChange])
	secevent.RegisterEventType(EventRiskLevelChange, decode[RiskLevelChange])
}

// decode is the secevent.EventDecoder for any CAEP event type T: it unmarshals
// the raw events-claim payload into a T — capturing unrecognized members as
// open extensions through T's UnmarshalJSON — and returns it as a
// secevent.Event. It reports an error only when the payload is malformed for T.
func decode[T secevent.Event](raw json.RawMessage) (secevent.Event, error) {
	var e T
	if err := json.Unmarshal(raw, &e); err != nil {
		return nil, err
	}
	return e, nil
}
