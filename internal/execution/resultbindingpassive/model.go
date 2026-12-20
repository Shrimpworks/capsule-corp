// Package resultbindingpassive models offline containment item 4.
// All observations are independent synthetic Supervisor/Broker fixtures.
// No peer, caller assertion, or digest authenticates itself.
package resultbindingpassive

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"

	transport "capsule.local/capsule/internal/protocol/typedguesttransportpassive"
)

// scope joins the registered attempt to the published child and matched
// ADR-0054 CH02 record (SHA-256 of all 196 bytes, never the random bytes).
type scope struct {
	Installation                      [16]byte
	Epoch                             [32]byte
	Supervisor, Registration, Attempt [16]byte
	Plan, Profile, Child              [32]byte
	Session                           [16]byte
	Challenge, CompletionPipe         [32]byte
}

func (s scope) valid() bool {
	return s.Installation != [16]byte{} && s.Epoch != [32]byte{} &&
		s.Supervisor != [16]byte{} && s.Registration != [16]byte{} &&
		s.Attempt != [16]byte{} && s.Registration != s.Attempt &&
		s.Plan != [32]byte{} && s.Profile != [32]byte{} && s.Child != [32]byte{} &&
		s.Session != [16]byte{} && s.Challenge != [32]byte{} && s.CompletionPipe != [32]byte{}
}

// Each source must independently name the same scope. Exclusive custody
// includes continuity of both ends through final closure.
type stream struct {
	scope
	matched, authenticated, exclusive bool
}

type terminal struct {
	Scope                                                                                     scope
	Obligation, Absence                                                                       [32]byte
	Prepared, IdentityPublished, Destroyed, RunnerAbsent, TreeAbsent, CleanupSettled, Certain bool
	Status                                                                                    transport.Status
}

func (t terminal) settled() bool {
	return t.Obligation != [32]byte{} && t.Absence != [32]byte{} &&
		t.Prepared && t.IdentityPublished && t.Destroyed && t.RunnerAbsent &&
		t.TreeAbsent && t.CleanupSettled && t.Certain
}

type record struct {
	Terminal terminal
	Length   uint64
	Digest   [32]byte
}

func (r record) transcript() [32]byte {
	h := sha256.New()
	h.Write([]byte("capsule.offline-result-binding/v1\x00"))
	// Only fixed-width fields. Declaration order is pinned by the vector.
	if err := binary.Write(h, binary.BigEndian, r); err != nil {
		panic(err) // unsupported field type is a programming error
	}
	var id [32]byte
	copy(id[:], h.Sum(nil))
	return id
}

type summary struct {
	Status     transport.Status
	Attempt    [16]byte
	Transcript [32]byte
}

type publication struct {
	record        record
	payload       []byte
	committedLast bool
}

// slot models one serialized, fresh consumed attempt. A failed or uncertain
// operation burns the slot. Restart cannot reconstruct it from result bytes.
type slot struct {
	expected  scope
	spent     bool
	published *publication
}

func (s *slot) commit(c stream, t terminal, exact []byte, confirmed bool) (summary, bool) {
	if s.spent {
		return summary{}, false
	}
	s.spent = true
	b := s.expected
	if !b.valid() || c.scope != b || !c.matched || !c.authenticated || !c.exclusive ||
		t.Scope != b || !t.settled() {
		return summary{}, false
	}
	frame, err := transport.Decode(exact, transport.CompletionRole, transport.Bindings{
		AttemptID: b.Attempt, RegistrationID: b.Registration, PlanDigest: b.Plan, RuntimeProfileDigest: b.Profile,
	})
	if err != nil || frame.Status != t.Status {
		return summary{}, false
	}
	r := record{Terminal: t, Length: uint64(len(frame.Payload)), Digest: sha256.Sum256(frame.Payload)}
	id := r.transcript()
	if !confirmed {
		return summary{}, false
	}
	s.published = &publication{record: r, payload: frame.Payload, committedLast: true}
	return summary{Status: t.Status, Attempt: b.Attempt, Transcript: id}, true
}

// owner is the Broker's independent current expectation, including the
// protected commit reference. Never derive it from a daemon summary.
type owner struct {
	current                                   scope
	transcript                                [32]byte
	authenticated, exclusive, currentLifetime bool
}

// read returns bytes only for verified success. Failure summaries remain
// available at commit, without exposing payloads or guest diagnostics.
func (s *slot) read(o owner) ([]byte, bool) {
	p := s.published
	if !o.authenticated || !o.exclusive || !o.currentLifetime || !o.current.valid() ||
		o.current != s.expected || !s.spent || p == nil || !p.committedLast {
		return nil, false
	}
	r := p.record
	if r.Terminal.Scope != o.current || !r.Terminal.settled() ||
		r.Terminal.Status != transport.StatusSucceeded || r.transcript() != o.transcript ||
		r.Length != uint64(len(p.payload)) || r.Length > transport.PayloadMaximumBytes ||
		r.Digest != sha256.Sum256(p.payload) {
		return nil, false
	}
	return bytes.Clone(p.payload), true
}
