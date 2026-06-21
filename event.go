// Copyright 2026 The go-caep Authors
// SPDX-License-Identifier: Apache-2.0

package caep

import (
	"encoding/json"
	"reflect"
	"strings"

	secevent "github.com/hstern/go-secevent"
)

// InitiatingEntity identifies what caused a CAEP event (CAEP 1.0 §3.1). The
// spec defines four values; decoding is lenient, so an unrecognized value is
// preserved verbatim rather than rejected.
type InitiatingEntity string

// The InitiatingEntity values defined by CAEP 1.0 §3.1.
const (
	InitiatingEntityAdmin  InitiatingEntity = "admin"
	InitiatingEntityUser   InitiatingEntity = "user"
	InitiatingEntityPolicy InitiatingEntity = "policy"
	InitiatingEntitySystem InitiatingEntity = "system"
)

// Base is the common envelope every CAEP event may carry (CAEP 1.0 §3.1). It is
// embedded by each event type; all four fields are optional. The subject of a
// CAEP event is the enclosing SET's sub_id, not a field here.
type Base struct {
	// EventTimestamp is when the event occurred, as an RFC 7519 NumericDate
	// (seconds since the Unix epoch). Reuses go-secevent's NumericDate so the
	// wire form matches the SET envelope's iat/toe claims.
	EventTimestamp *secevent.NumericDate `json:"event_timestamp,omitempty"`
	// InitiatingEntity is what caused the event (admin, user, policy, system).
	InitiatingEntity InitiatingEntity `json:"initiating_entity,omitempty"`
	// ReasonAdmin is an administrative message keyed by BCP47 language tag.
	ReasonAdmin map[string]string `json:"reason_admin,omitempty"`
	// ReasonUser is an end-user message keyed by BCP47 language tag.
	ReasonUser map[string]string `json:"reason_user,omitempty"`
}

// Put marshals e and stores it in events under e.EventTypeURI(), the producer-
// side counterpart to go-secevent's Events.Typed. The events map must be
// non-nil. It is a thin convenience over json.Marshal plus a map assignment.
func Put(events secevent.Events, e secevent.Event) error {
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	events[e.EventTypeURI()] = b
	return nil
}

// unmarshalEvent decodes raw into named (a pointer to an event's alias type,
// which has no MarshalJSON/UnmarshalJSON of its own) and returns the members of
// raw that named did not claim, so they round-trip byte-stably as open
// extensions. A nil map is returned when there are none.
func unmarshalEvent(raw []byte, named any) (map[string]json.RawMessage, error) {
	if err := json.Unmarshal(raw, named); err != nil {
		return nil, err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(raw, &all); err != nil {
		return nil, err
	}
	for name := range jsonFieldNames(named) {
		delete(all, name)
	}
	if len(all) == 0 {
		return nil, nil
	}
	return all, nil
}

// marshalEvent encodes named's declared fields and merges the open-extension
// members back in. A declared field always wins over an extension of the same
// name. When there are no extensions the struct encoding is returned unchanged,
// preserving field order.
func marshalEvent(named any, ext map[string]json.RawMessage) ([]byte, error) {
	b, err := json.Marshal(named)
	if err != nil {
		return nil, err
	}
	if len(ext) == 0 {
		return b, nil
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	for k, v := range ext {
		if _, declared := m[k]; !declared {
			m[k] = v
		}
	}
	return json.Marshal(m)
}

// jsonFieldNames returns the JSON member names declared by v's struct type,
// recursing into embedded (anonymous) structs so a promoted envelope field
// counts as declared. Used to separate declared fields from open extensions.
func jsonFieldNames(v any) map[string]struct{} {
	out := make(map[string]struct{})
	t := reflect.TypeOf(v)
	for t != nil && t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	collectJSONFieldNames(t, out)
	return out
}

func collectJSONFieldNames(t reflect.Type, out map[string]struct{}) {
	if t == nil || t.Kind() != reflect.Struct {
		return
	}
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if f.Anonymous && f.Tag.Get("json") == "" {
			ft := f.Type
			for ft.Kind() == reflect.Pointer {
				ft = ft.Elem()
			}
			if ft.Kind() == reflect.Struct {
				collectJSONFieldNames(ft, out)
				continue
			}
		}
		if f.PkgPath != "" { // unexported
			continue
		}
		tag := f.Tag.Get("json")
		if tag == "-" {
			continue
		}
		name := tag
		if comma := strings.IndexByte(tag, ','); comma >= 0 {
			name = tag[:comma]
		}
		if name == "" {
			name = f.Name
		}
		out[name] = struct{}{}
	}
}
