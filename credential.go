// Copyright 2026 The go-caep Authors
// SPDX-License-Identifier: Apache-2.0

package caep

import (
	"encoding/json"

	secevent "github.com/hstern/go-secevent"
)

// CredentialType identifies the kind of credential in a CredentialChange
// (CAEP 1.0 §3.4). Decoding is lenient: an unrecognized value is preserved.
type CredentialType string

// The CredentialType values listed by CAEP 1.0 §3.4.
const (
	CredentialTypePassword             CredentialType = "password"
	CredentialTypePIN                  CredentialType = "pin"
	CredentialTypeX509                 CredentialType = "x509"
	CredentialTypeFIDO2Platform        CredentialType = "fido2-platform"
	CredentialTypeFIDO2Roaming         CredentialType = "fido2-roaming"
	CredentialTypeFIDOU2F              CredentialType = "fido-u2f"
	CredentialTypeVerifiableCredential CredentialType = "verifiable-credential"
	CredentialTypePhoneVoice           CredentialType = "phone-voice"
	CredentialTypePhoneSMS             CredentialType = "phone-sms"
	CredentialTypeApp                  CredentialType = "app"
)

// CredentialChangeType is the kind of change in a CredentialChange (§3.4).
type CredentialChangeType string

// The CredentialChangeType values defined by CAEP 1.0 §3.4.
const (
	CredentialChangeCreate CredentialChangeType = "create"
	CredentialChangeRevoke CredentialChangeType = "revoke"
	CredentialChangeUpdate CredentialChangeType = "update"
	CredentialChangeDelete CredentialChangeType = "delete"
)

// CredentialChange is a Credential Change event (CAEP 1.0 §3.4), signaling that
// a credential was created, revoked, updated, or deleted for the subject.
// CredentialType and ChangeType are required (enforced by Validate).
type CredentialChange struct {
	Base
	// CredentialType is the kind of credential that changed (required).
	CredentialType CredentialType `json:"credential_type,omitempty"`
	// ChangeType is the kind of change (required).
	ChangeType CredentialChangeType `json:"change_type,omitempty"`
	// FriendlyName is a human-readable credential identifier.
	FriendlyName string `json:"friendly_name,omitempty"`
	// X509Issuer is the issuer of an x509 credential.
	X509Issuer string `json:"x509_issuer,omitempty"`
	// X509Serial is the serial number of an x509 credential.
	X509Serial string `json:"x509_serial,omitempty"`
	// FIDO2AAGUID is the FIDO2 Authenticator Attestation GUID.
	FIDO2AAGUID string `json:"fido2_aaguid,omitempty"`
	ext         map[string]json.RawMessage
}

// EventTypeURI reports the CAEP Credential Change event-type URI.
func (CredentialChange) EventTypeURI() string { return EventCredentialChange }

// MarshalJSON implements json.Marshaler, re-emitting any open-extension members.
func (e CredentialChange) MarshalJSON() ([]byte, error) {
	type alias CredentialChange
	return marshalEvent(alias(e), e.ext)
}

// UnmarshalJSON implements json.Unmarshaler, capturing unrecognized members.
func (e *CredentialChange) UnmarshalJSON(b []byte) error {
	type alias CredentialChange
	ext, err := unmarshalEvent(b, (*alias)(e))
	if err != nil {
		return err
	}
	e.ext = ext
	return nil
}

var _ secevent.Event = CredentialChange{}
