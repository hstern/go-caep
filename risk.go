// Copyright 2026 The go-caep Authors
// SPDX-License-Identifier: Apache-2.0

package caep

import (
	"encoding/json"

	secevent "github.com/hstern/go-secevent"
)

// RiskPrincipal is the kind of entity a RiskLevelChange is about (CAEP 1.0
// §3.9). The spec permits other defined entities, so decoding is lenient.
type RiskPrincipal string

// The RiskPrincipal values listed by CAEP 1.0 §3.9.
const (
	RiskPrincipalUser    RiskPrincipal = "USER"
	RiskPrincipalDevice  RiskPrincipal = "DEVICE"
	RiskPrincipalSession RiskPrincipal = "SESSION"
	RiskPrincipalTenant  RiskPrincipal = "TENANT"
	RiskPrincipalOrgUnit RiskPrincipal = "ORG_UNIT"
	RiskPrincipalGroup   RiskPrincipal = "GROUP"
)

// RiskLevel is a risk rating (CAEP 1.0 §3.9).
type RiskLevel string

// The RiskLevel values defined by CAEP 1.0 §3.9.
const (
	RiskLevelLow    RiskLevel = "LOW"
	RiskLevelMedium RiskLevel = "MEDIUM"
	RiskLevelHigh   RiskLevel = "HIGH"
)

// RiskLevelChange is a Risk Level Change event (CAEP 1.0 §3.9), signaling that
// the assessed risk for a principal changed. Principal and CurrentLevel are
// required (enforced by Validate); RiskReason is recommended, and an omitted
// PreviousLevel means the previous level is unknown.
type RiskLevelChange struct {
	Base
	// Principal is the entity the risk assessment is about (required).
	Principal RiskPrincipal `json:"principal,omitempty"`
	// CurrentLevel is the present risk rating (required).
	CurrentLevel RiskLevel `json:"current_level,omitempty"`
	// PreviousLevel is the prior risk rating; omitted means unknown.
	PreviousLevel RiskLevel `json:"previous_level,omitempty"`
	// RiskReason explains the risk change (recommended).
	RiskReason string `json:"risk_reason,omitempty"`
	ext        map[string]json.RawMessage
}

// EventTypeURI reports the CAEP Risk Level Change event-type URI.
func (RiskLevelChange) EventTypeURI() string { return EventRiskLevelChange }

// MarshalJSON implements json.Marshaler, re-emitting any open-extension members.
func (e RiskLevelChange) MarshalJSON() ([]byte, error) {
	type alias RiskLevelChange
	return marshalEvent(alias(e), e.ext)
}

// UnmarshalJSON implements json.Unmarshaler, capturing unrecognized members.
func (e *RiskLevelChange) UnmarshalJSON(b []byte) error {
	type alias RiskLevelChange
	ext, err := unmarshalEvent(b, (*alias)(e))
	if err != nil {
		return err
	}
	e.ext = ext
	return nil
}

var _ secevent.Event = RiskLevelChange{}
