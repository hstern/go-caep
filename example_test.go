// Copyright 2026 The go-caep Authors
// SPDX-License-Identifier: Apache-2.0

package caep_test

import (
	"fmt"

	caep "github.com/hstern/go-caep"
	secevent "github.com/hstern/go-secevent"
)

// Example_decode shows the receiver side: parse an already-verified SET claims
// set and recover the typed CAEP event. Importing go-caep for its side effects
// (the blank import in this package's other files) registers the decoders.
func Example_decode() {
	payload := []byte(`{
		"iss": "https://idp.example.com/",
		"iat": 1615305600,
		"jti": "set-0001",
		"aud": "https://rp.example.com/",
		"events": {
			"https://schemas.openid.net/secevent/caep/event-type/credential-change": {
				"credential_type": "fido2-roaming",
				"change_type": "create",
				"friendly_name": "YubiKey 5C"
			}
		}
	}`)

	set, err := secevent.Parse(payload)
	if err != nil {
		fmt.Println("parse:", err)
		return
	}

	ev, ok, err := set.Events.Typed(caep.EventCredentialChange)
	if err != nil || !ok {
		fmt.Println("not a recognized credential-change event")
		return
	}
	cc := ev.(caep.CredentialChange)
	fmt.Printf("%s %s (%s)\n", cc.ChangeType, cc.CredentialType, cc.FriendlyName)

	// Output:
	// create fido2-roaming (YubiKey 5C)
}

// Example_encode shows the transmitter side: build a typed CAEP event and place
// it into a SET's events map under its event-type URI with Put.
func Example_encode() {
	e := caep.SessionRevoked{Base: caep.Base{
		InitiatingEntity: caep.InitiatingEntityPolicy,
		ReasonAdmin:      map[string]string{"en": "policy revoked the session"},
	}}

	events := secevent.Events{}
	if err := caep.Put(events, e); err != nil {
		fmt.Println("put:", err)
		return
	}
	fmt.Printf("%s\n", events[caep.EventSessionRevoked])

	// Output:
	// {"initiating_entity":"policy","reason_admin":{"en":"policy revoked the session"}}
}
