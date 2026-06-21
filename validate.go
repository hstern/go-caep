// Copyright 2026 The go-caep Authors
// SPDX-License-Identifier: Apache-2.0

package caep

import (
	"errors"

	secevent "github.com/hstern/go-secevent"
)

// Missing-required-field errors returned by Validate. They identify the CAEP
// required-field MUSTs; match them with errors.Is. When an event is missing
// more than one required field, Validate joins the corresponding errors.
var (
	ErrMissingClaims         = errors.New(`caep: token-claims-change: missing required field "claims"`)
	ErrMissingCredentialType = errors.New(`caep: credential-change: missing required field "credential_type"`)
	ErrMissingChangeType     = errors.New(`caep: credential-change: missing required field "change_type"`)
	ErrMissingNamespace      = errors.New(`caep: assurance-level-change: missing required field "namespace"`)
	ErrMissingCurrentLevel   = errors.New(`caep: missing required field "current_level"`)
	ErrMissingPreviousStatus = errors.New(`caep: device-compliance-change: missing required field "previous_status"`)
	ErrMissingCurrentStatus  = errors.New(`caep: device-compliance-change: missing required field "current_status"`)
	ErrMissingPrincipal      = errors.New(`caep: risk-level-change: missing required field "principal"`)
)

// Validate reports whether e carries the fields CAEP 1.0 requires for its event
// type. It returns nil when e is complete, or the missing-field sentinel errors
// joined together (inspect with errors.Is) when it is not.
//
// Validation is opt-in and wire-shape-bound only: decoding never calls it, and
// it never asserts anything about an event's meaning. Event types with no
// required event-specific fields — session-revoked, session-established,
// session-presented, and any non-CAEP event — always validate.
func Validate(e secevent.Event) error {
	var errs []error
	switch v := e.(type) {
	case TokenClaimsChange:
		if len(v.Claims) == 0 {
			errs = append(errs, ErrMissingClaims)
		}
	case CredentialChange:
		if v.CredentialType == "" {
			errs = append(errs, ErrMissingCredentialType)
		}
		if v.ChangeType == "" {
			errs = append(errs, ErrMissingChangeType)
		}
	case AssuranceLevelChange:
		if v.Namespace == "" {
			errs = append(errs, ErrMissingNamespace)
		}
		if v.CurrentLevel == "" {
			errs = append(errs, ErrMissingCurrentLevel)
		}
	case DeviceComplianceChange:
		if v.PreviousStatus == "" {
			errs = append(errs, ErrMissingPreviousStatus)
		}
		if v.CurrentStatus == "" {
			errs = append(errs, ErrMissingCurrentStatus)
		}
	case RiskLevelChange:
		if v.Principal == "" {
			errs = append(errs, ErrMissingPrincipal)
		}
		if v.CurrentLevel == "" {
			errs = append(errs, ErrMissingCurrentLevel)
		}
	}
	return errors.Join(errs...)
}
