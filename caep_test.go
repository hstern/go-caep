// Copyright 2026 The go-caep Authors
// SPDX-License-Identifier: Apache-2.0

package caep_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"

	caep "github.com/hstern/go-caep"
	secevent "github.com/hstern/go-secevent"
)

// allURIs is every CAEP event-type URI the package defines.
var allURIs = []string{
	caep.EventSessionRevoked,
	caep.EventTokenClaimsChange,
	caep.EventCredentialChange,
	caep.EventAssuranceLevelChange,
	caep.EventDeviceComplianceChange,
	caep.EventSessionEstablished,
	caep.EventSessionPresented,
	caep.EventRiskLevelChange,
}

// jsonEqual reports whether two JSON documents are semantically equal (key order
// and insignificant whitespace ignored).
func jsonEqual(t *testing.T, a, b []byte) bool {
	t.Helper()
	var av, bv any
	if err := json.Unmarshal(a, &av); err != nil {
		t.Fatalf("unmarshal a: %v (%s)", err, a)
	}
	if err := json.Unmarshal(b, &bv); err != nil {
		t.Fatalf("unmarshal b: %v (%s)", err, b)
	}
	return reflect.DeepEqual(av, bv)
}

// TestRegistrationComplete verifies the side-effect import wired a decoder for
// every CAEP event-type URI into go-secevent's registry.
func TestRegistrationComplete(t *testing.T) {
	for _, uri := range allURIs {
		if _, ok := secevent.LookupEventType(uri); !ok {
			t.Errorf("no decoder registered for %s", uri)
		}
	}
}

// TestTypedDecode checks that a payload carried under each URI decodes to the
// matching concrete CAEP type via the registry.
func TestTypedDecode(t *testing.T) {
	cases := map[string]any{
		caep.EventSessionRevoked:         caep.SessionRevoked{},
		caep.EventTokenClaimsChange:      caep.TokenClaimsChange{},
		caep.EventCredentialChange:       caep.CredentialChange{},
		caep.EventAssuranceLevelChange:   caep.AssuranceLevelChange{},
		caep.EventDeviceComplianceChange: caep.DeviceComplianceChange{},
		caep.EventSessionEstablished:     caep.SessionEstablished{},
		caep.EventSessionPresented:       caep.SessionPresented{},
		caep.EventRiskLevelChange:        caep.RiskLevelChange{},
	}
	for uri, want := range cases {
		events := secevent.Events{uri: json.RawMessage(`{}`)}
		ev, ok, err := events.Typed(uri)
		if err != nil || !ok {
			t.Errorf("%s: Typed ok=%v err=%v", uri, ok, err)
			continue
		}
		if got := reflect.TypeOf(ev); got != reflect.TypeOf(want) {
			t.Errorf("%s: decoded %v, want %T", uri, got, want)
		}
		if ev.EventTypeURI() != uri {
			t.Errorf("%s: EventTypeURI = %q", uri, ev.EventTypeURI())
		}
	}
}

// TestDecodeFields checks representative typed-field extraction.
func TestDecodeFields(t *testing.T) {
	raw := `{
		"event_timestamp": 1615304991,
		"initiating_entity": "user",
		"credential_type": "fido2-roaming",
		"change_type": "create",
		"friendly_name": "YubiKey 5C"
	}`
	var e caep.CredentialChange
	if err := json.Unmarshal([]byte(raw), &e); err != nil {
		t.Fatal(err)
	}
	if e.CredentialType != caep.CredentialTypeFIDO2Roaming {
		t.Errorf("CredentialType = %q", e.CredentialType)
	}
	if e.ChangeType != caep.CredentialChangeCreate {
		t.Errorf("ChangeType = %q", e.ChangeType)
	}
	if e.FriendlyName != "YubiKey 5C" {
		t.Errorf("FriendlyName = %q", e.FriendlyName)
	}
	if e.InitiatingEntity != caep.InitiatingEntityUser {
		t.Errorf("InitiatingEntity = %q", e.InitiatingEntity)
	}
	if e.EventTimestamp == nil || e.EventTimestamp.Unix() != 1615304991 {
		t.Errorf("EventTimestamp = %v", e.EventTimestamp)
	}
}

// TestEventTimestampReencode checks the timestamp re-encodes as whole seconds.
func TestEventTimestampReencode(t *testing.T) {
	e := caep.SessionRevoked{Base: caep.Base{
		EventTimestamp: secevent.NewNumericDate(time.Unix(1615304991, 0)),
	}}
	b, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"event_timestamp":1615304991}`; string(b) != want {
		t.Errorf("Marshal = %s, want %s", b, want)
	}
}

// TestOmitEmpty checks an event with no set fields marshals to an empty object.
func TestOmitEmpty(t *testing.T) {
	b, err := json.Marshal(caep.SessionRevoked{})
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != `{}` {
		t.Errorf("Marshal = %s, want {}", b)
	}
}

// TestLenientEnum checks an unrecognized enum value is preserved, not rejected.
func TestLenientEnum(t *testing.T) {
	raw := `{"credential_type":"smartcard","change_type":"create"}`
	var e caep.CredentialChange
	if err := json.Unmarshal([]byte(raw), &e); err != nil {
		t.Fatalf("unmarshal should not reject unknown enum: %v", err)
	}
	if e.CredentialType != "smartcard" {
		t.Errorf("CredentialType = %q, want preserved %q", e.CredentialType, "smartcard")
	}
}

// TestOpenExtensionRoundTrip checks unrecognized members — including a nested
// object value — survive a decode/encode round-trip.
func TestOpenExtensionRoundTrip(t *testing.T) {
	raw := `{"current_status":"compliant","previous_status":"not-compliant","x_vendor":{"k":["v1","v2"],"n":7}}`
	var e caep.DeviceComplianceChange
	if err := json.Unmarshal([]byte(raw), &e); err != nil {
		t.Fatal(err)
	}
	out, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	if !jsonEqual(t, []byte(raw), out) {
		t.Errorf("extension round-trip mismatch:\n in:  %s\n out: %s", raw, out)
	}
}

// TestDeclaredFieldWinsOverExtension checks a declared field is never shadowed
// by a stale extension of the same name.
func TestDeclaredFieldWinsOverExtension(t *testing.T) {
	var e caep.RiskLevelChange
	if err := json.Unmarshal([]byte(`{"principal":"USER","current_level":"LOW"}`), &e); err != nil {
		t.Fatal(err)
	}
	e.CurrentLevel = caep.RiskLevelHigh
	out, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(out, &m); err != nil {
		t.Fatal(err)
	}
	if string(m["current_level"]) != `"HIGH"` {
		t.Errorf("current_level = %s, want \"HIGH\"", m["current_level"])
	}
}

// TestPutAndSETRoundTrip exercises the producer path (Put into a SET) and the
// consumer path (Parse → Typed) end to end through the go-secevent envelope.
func TestPutAndSETRoundTrip(t *testing.T) {
	want := caep.RiskLevelChange{
		Base:          caep.Base{InitiatingEntity: caep.InitiatingEntitySystem},
		Principal:     caep.RiskPrincipalSession,
		CurrentLevel:  caep.RiskLevelHigh,
		PreviousLevel: caep.RiskLevelLow,
		RiskReason:    "impossible travel",
	}
	set := &secevent.SET{
		Issuer:   "https://idp.example.com/",
		IssuedAt: time.Unix(1615305600, 0),
		JWTID:    "set-1",
		Audience: secevent.Audience{"https://rp.example.com/"},
		Events:   secevent.Events{},
	}
	if err := caep.Put(set.Events, want); err != nil {
		t.Fatal(err)
	}
	payload, err := set.Encode()
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	parsed, err := secevent.Parse(payload)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	ev, ok, err := parsed.Events.Typed(caep.EventRiskLevelChange)
	if err != nil || !ok {
		t.Fatalf("Typed ok=%v err=%v", ok, err)
	}
	got, isRisk := ev.(caep.RiskLevelChange)
	if !isRisk {
		t.Fatalf("decoded %T, want caep.RiskLevelChange", ev)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("round-trip mismatch:\n got  %+v\n want %+v", got, want)
	}
}

// TestDecodeMalformed checks a payload that is malformed for its event type
// surfaces an error through Typed.
func TestDecodeMalformed(t *testing.T) {
	// amr must be an array of strings; a number is malformed.
	events := secevent.Events{caep.EventSessionEstablished: json.RawMessage(`{"amr":123}`)}
	_, ok, err := events.Typed(caep.EventSessionEstablished)
	if err == nil {
		t.Fatal("expected a decode error for malformed amr")
	}
	if ok {
		t.Error("ok should be false on decode error")
	}
}

// TestValidate covers the required-field MUSTs per event type.
func TestValidate(t *testing.T) {
	tests := []struct {
		name string
		e    secevent.Event
		want []error // sentinels expected via errors.Is; nil => valid
	}{
		{"session-revoked always valid", caep.SessionRevoked{}, nil},
		{"session-established always valid", caep.SessionEstablished{}, nil},
		{"session-presented always valid", caep.SessionPresented{}, nil},
		{"token-claims missing", caep.TokenClaimsChange{}, []error{caep.ErrMissingClaims}},
		{"token-claims ok", caep.TokenClaimsChange{Claims: map[string]json.RawMessage{"role": json.RawMessage(`"x"`)}}, nil},
		{"credential missing both", caep.CredentialChange{}, []error{caep.ErrMissingCredentialType, caep.ErrMissingChangeType}},
		{"credential ok", caep.CredentialChange{CredentialType: caep.CredentialTypePassword, ChangeType: caep.CredentialChangeUpdate}, nil},
		{"assurance missing both", caep.AssuranceLevelChange{}, []error{caep.ErrMissingNamespace, caep.ErrMissingCurrentLevel}},
		{"device missing both", caep.DeviceComplianceChange{}, []error{caep.ErrMissingPreviousStatus, caep.ErrMissingCurrentStatus}},
		{"risk missing both", caep.RiskLevelChange{}, []error{caep.ErrMissingPrincipal, caep.ErrMissingCurrentLevel}},
		{"risk ok", caep.RiskLevelChange{Principal: caep.RiskPrincipalUser, CurrentLevel: caep.RiskLevelLow}, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := caep.Validate(tc.e)
			if tc.want == nil {
				if err != nil {
					t.Fatalf("Validate = %v, want nil", err)
				}
				return
			}
			for _, sentinel := range tc.want {
				if !errors.Is(err, sentinel) {
					t.Errorf("Validate = %v, want errors.Is %v", err, sentinel)
				}
			}
		})
	}
}
