package resultbindingpassive

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"reflect"
	"testing"

	transport "capsule.local/capsule/internal/protocol/typedguesttransportpassive"
)

const successID = "34919a8478bbbf40b936bccfcb77614a3b77aa3bafad2fcd2a1881a8729bfbd7"
const payload = `{"doubled":42,"echo":"capsule-c2a"}`

func digest(s string) [32]byte {
	b, err := hex.DecodeString(s)
	if err != nil {
		panic(err)
	}
	return [32]byte(b)
}

func fixture(t *testing.T, name string) (stream, terminal, owner, []byte) {
	t.Helper()
	raw, err := os.ReadFile("../../../schemas/conformance/typed-guest-transport-v1/accept-completion-" + name + ".bin")
	if err != nil {
		t.Fatal(err)
	}
	b := scope{
		Installation: [16]byte{1}, Epoch: [32]byte{2}, Supervisor: [16]byte{3},
		Attempt: [16]byte(raw[16:32]), Registration: [16]byte(raw[32:48]),
		Plan: [32]byte(raw[48:80]), Profile: [32]byte(raw[80:112]),
		Child: [32]byte{4}, Session: [16]byte{5},
		// CH02 with this scope and injected random [16]byte{6}.
		Challenge:      digest("dfd2f14bcb7cbaea9ad52b73a215fdde516d0d30e612f8dba5f778b24b4cd14e"),
		CompletionPipe: [32]byte{7},
	}
	return stream{b, true, true, true}, terminal{b, [32]byte{8}, [32]byte{9}, true, true, true, true, true, true, true, transport.StatusSucceeded}, owner{b, digest(successID), true, true, true}, raw
}

func TestKnownAnswers(t *testing.T) {
	c, f, o, raw := fixture(t, "succeeded")
	s := slot{expected: o.current}
	deny(t, &s, o)
	got, ok := s.commit(c, f, raw, true)
	if !ok || got != (summary{transport.StatusSucceeded, c.Attempt, o.transcript}) {
		t.Fatalf("summary %+v", got)
	}
	clear(raw)
	for range 2 {
		b, ok := s.read(o)
		if !ok || string(b) != payload {
			t.Fatal("lost or aliased result")
		}
		clear(b)
	}
	c, f, o, raw = fixture(t, "workload-failed")
	s = slot{expected: o.current}
	f.Status = transport.StatusWorkloadFailed
	o.transcript = digest("44a3f182d69f0ad8281ad77bf736ced0bfaf370bf5240b6fcee3360f655dcedb")
	got, ok = s.commit(c, f, raw, true)
	if !ok || got != (summary{f.Status, c.Attempt, o.transcript}) {
		t.Fatalf("failure summary %+v", got)
	}
	deny(t, &s, o)
}

func deny(t *testing.T, s *slot, o owner) {
	t.Helper()
	if b, ok := s.read(o); ok || b != nil {
		t.Fatal("released result")
	}
}

// Visit every fixed-width leaf, including newly added fields.
func mutations(t *testing.T, v reflect.Value, check func(*testing.T)) {
	t.Helper()
	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)
		t.Run(v.Type().Field(i).Name, func(t *testing.T) {
			old := reflect.New(field.Type()).Elem()
			old.Set(field)
			defer field.Set(old)
			switch field.Kind() {
			case reflect.Struct:
				mutations(t, field, check)
				return
			case reflect.Array:
				field.Index(0).SetUint(field.Index(0).Uint() ^ 1)
			case reflect.Bool:
				field.SetBool(!field.Bool())
			case reflect.Uint16, reflect.Uint64:
				field.SetUint(field.Uint() ^ 1)
			default:
				t.Fatal("uncovered type")
			}
			check(t)
		})
	}
}

func TestEveryRecordField(t *testing.T) {
	c, f, o, raw := fixture(t, "succeeded")
	s := slot{expected: o.current}
	if _, ok := s.commit(c, f, raw, true); !ok {
		t.Fatal("positive control")
	}
	p := s.published
	mutations(t, reflect.ValueOf(&p.record).Elem(), func(t *testing.T) {
		if p.record.transcript() == o.transcript {
			t.Fatal("unbound field")
		}
		deny(t, &s, o)
	})
	p.committedLast = false
	deny(t, &s, o)
	p.committedLast = true
	p.payload[0] ^= 1
	deny(t, &s, o)
}

func TestBeforePublication(t *testing.T) {
	c, f, o, raw := fixture(t, "succeeded")
	refuse := func(t *testing.T, a stream, b terminal, data []byte, confirmed bool) {
		t.Helper()
		s := slot{expected: o.current}
		if got, ok := s.commit(a, b, data, confirmed); ok || got != (summary{}) || s.published != nil {
			t.Fatal("published")
		}
		deny(t, &s, o)
		good, terminalFacts, _, frame := fixture(t, "succeeded")
		if _, ok := s.commit(good, terminalFacts, frame, true); ok {
			t.Fatal("retried uncertain attempt")
		}
	}
	mutations(t, reflect.ValueOf(&c.scope).Elem(), func(t *testing.T) { refuse(t, c, f, raw, true) })
	for _, bad := range []stream{{c.scope, false, true, true}, {c.scope, true, false, true}, {c.scope, true, true, false}} {
		refuse(t, bad, f, raw, true)
	}
	refuse(t, c, f, raw[len(raw)-transport.TrailerBytes:], true)
	refuse(t, c, f, raw, false)
	mutations(t, reflect.ValueOf(&f).Elem(), func(t *testing.T) {
		// A different nonzero evidence digest is checked against the retained
		// reference at readback. At publication the trusted observer supplies it.
		if f.Obligation[0] != 8 {
			f.Obligation = [32]byte{}
		}
		if f.Absence[0] != 9 {
			f.Absence = [32]byte{}
		}
		refuse(t, c, f, raw, true)
	})
}

func TestOwnerAndRestart(t *testing.T) {
	c, f, o, raw := fixture(t, "succeeded")
	s := slot{expected: o.current}
	if _, ok := s.commit(c, f, raw, true); !ok {
		t.Fatal("positive control")
	}
	mutations(t, reflect.ValueOf(&o.current).Elem(), func(t *testing.T) { deny(t, &s, o) })
	for _, bad := range []owner{{o.current, o.transcript, false, true, true}, {o.current, o.transcript, true, false, true}, {o.current, o.transcript, true, true, false}, {o.current, [32]byte{}, true, true, true}} {
		deny(t, &s, bad)
	}
	for _, field := range []*byte{&o.current.Attempt[0], &o.current.Session[0], &o.current.Epoch[0], &o.current.Child[0]} {
		*field ^= 1
		restarted := slot{expected: o.current, spent: true, published: s.published}
		deny(t, &restarted, o)
		*field ^= 1
	}
}

func TestValidCrossAttemptSwap(t *testing.T) {
	c, f, o, raw := fixture(t, "succeeded")
	other := c.scope
	other.Attempt[0] ^= 1
	other.Child[0] ^= 1
	other.Challenge[0] ^= 1
	other.CompletionPipe[0] ^= 1
	end := len(raw) - transport.TrailerBytes
	copy(raw[16:32], other.Attempt[:])
	copy(raw[end+16:], other.Attempt[:])
	hash := sha256.Sum256(raw[:end])
	copy(raw[end+32:], hash[:])
	original := slot{expected: o.current}
	if _, ok := original.commit(c, f, raw, true); ok {
		t.Fatal("accepted other attempt frame")
	}
	second := slot{expected: other}
	c.scope = other
	f.Scope = other
	if _, ok := second.commit(c, f, raw, true); !ok {
		t.Fatal("second attempt positive control")
	}
	original.published = second.published
	deny(t, &original, o)
}
