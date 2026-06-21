// Copyright 2026 The go-caep Authors
// SPDX-License-Identifier: Apache-2.0

package caep_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	caep "github.com/hstern/go-caep"
	secevent "github.com/hstern/go-secevent"
)

// fixtureURI maps each testdata fixture (a CAEP §3-shaped event payload) to the
// event-type URI it is carried under.
var fixtureURI = map[string]string{
	"session-revoked":          caep.EventSessionRevoked,
	"token-claims-change":      caep.EventTokenClaimsChange,
	"credential-change":        caep.EventCredentialChange,
	"assurance-level-change":   caep.EventAssuranceLevelChange,
	"device-compliance-change": caep.EventDeviceComplianceChange,
	"session-established":      caep.EventSessionEstablished,
	"session-presented":        caep.EventSessionPresented,
	"risk-level-change":        caep.EventRiskLevelChange,
}

// TestConformanceFixtures drives every CAEP event type through its spec-shaped
// example figure: decode through the registry, confirm the concrete type and
// URI, re-encode, and assert the result is JSON-equivalent to the source. CAEP
// 1.0 publishes no machine-readable vectors, so these fixtures (modeled on the
// spec's §3 example figures) are the library's conformance source of truth.
func TestConformanceFixtures(t *testing.T) {
	// Guard against the fixture set and the event-type set drifting apart.
	if len(fixtureURI) != len(allURIs) {
		t.Fatalf("have %d fixtures for %d event types", len(fixtureURI), len(allURIs))
	}
	for name, uri := range fixtureURI {
		t.Run(name, func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join("testdata", name+".json"))
			if err != nil {
				t.Fatal(err)
			}
			events := secevent.Events{uri: json.RawMessage(raw)}
			ev, ok, err := events.Typed(uri)
			if err != nil {
				t.Fatalf("Typed: %v", err)
			}
			if !ok {
				t.Fatalf("no decoder registered for %s", uri)
			}
			if ev.EventTypeURI() != uri {
				t.Errorf("EventTypeURI = %q, want %q", ev.EventTypeURI(), uri)
			}
			out, err := json.Marshal(ev)
			if err != nil {
				t.Fatalf("Marshal: %v", err)
			}
			if !jsonEqual(t, raw, out) {
				t.Errorf("round-trip mismatch:\n in:  %s\n out: %s", raw, out)
			}
		})
	}
}
