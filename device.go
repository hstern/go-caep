// Copyright 2026 The go-caep Authors
// SPDX-License-Identifier: Apache-2.0

package caep

import (
	"encoding/json"

	secevent "github.com/hstern/go-secevent"
)

// ComplianceStatus is a device compliance status (CAEP 1.0 §3.8).
type ComplianceStatus string

// The ComplianceStatus values defined by CAEP 1.0 §3.8.
const (
	ComplianceStatusCompliant    ComplianceStatus = "compliant"
	ComplianceStatusNotCompliant ComplianceStatus = "not-compliant"
)

// DeviceComplianceChange is a Device Compliance Change event (CAEP 1.0 §3.8),
// signaling that a device's compliance status changed. Both statuses are
// required (enforced by Validate).
type DeviceComplianceChange struct {
	Base
	// PreviousStatus is the device's prior compliance status (required).
	PreviousStatus ComplianceStatus `json:"previous_status,omitempty"`
	// CurrentStatus is the device's new compliance status (required).
	CurrentStatus ComplianceStatus `json:"current_status,omitempty"`
	ext           map[string]json.RawMessage
}

// EventTypeURI reports the CAEP Device Compliance Change event-type URI.
func (DeviceComplianceChange) EventTypeURI() string { return EventDeviceComplianceChange }

// MarshalJSON implements json.Marshaler, re-emitting any open-extension members.
func (e DeviceComplianceChange) MarshalJSON() ([]byte, error) {
	type alias DeviceComplianceChange
	return marshalEvent(alias(e), e.ext)
}

// UnmarshalJSON implements json.Unmarshaler, capturing unrecognized members.
func (e *DeviceComplianceChange) UnmarshalJSON(b []byte) error {
	type alias DeviceComplianceChange
	ext, err := unmarshalEvent(b, (*alias)(e))
	if err != nil {
		return err
	}
	e.ext = ext
	return nil
}

var _ secevent.Event = DeviceComplianceChange{}
