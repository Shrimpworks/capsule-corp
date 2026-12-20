package registrationstate

import (
	"context"
	"errors"
	"sync"

	aa "capsule.local/capsule/internal/execution/approvalattempt"

	v0 "capsule.local/capsule/internal/protocol/v0candidate"
)

// passiveFlight is an offline oracle under the fixed store's exclusive owner.
// Only spend is file-backed. Never recover authority from an attempt lookup.
type passiveFlight struct {
	mu      sync.Mutex
	active  *flightTicket
	closed  bool
	settled map[aa.AttemptID]flightEvidence
}

// flightPolicy represents independently pinned Supervisor fixture inputs.
// Ticks and operation IDs are injected. No process or transport is involved.
type flightPolicy struct {
	supervisor  [32]byte
	profile     [32]byte
	runner      [32]byte
	preparation [16]byte
	deadline    uint64
}

type flightOutcome uint8

const (
	flightUnknown flightOutcome = iota
	flightConfirmed
)

type flightBinding struct {
	aa.ExecutionAttempt
	policy flightPolicy
}
type flightTicket struct {
	binding                             flightBinding
	child                               [32]byte
	publication                         [16]byte
	last, started                       uint64
	published, burned, absent, terminal bool
}

type flightEvidence struct {
	binding flightBinding
	child   [32]byte
}

var errFlight = errors.New("passive flight refused")
var errFlightOnly = errors.New("single-flight owner required")

// Enable before exposing the offline owner, including on every reopen.
// Legacy lookups still work, but cannot commit a new spend behind the gate.
func (s *FixedFileStore) enableFlight() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.flightOnly = true
}

// flightWriter lives for one call under flight.mu. Check the full durable
// attempt set inside the same critical section as the consume/create update.
type flightWriter struct {
	*FixedFileStore
	fresh bool
}

func (w *flightWriter) commitAttempt(ctx context.Context, update func(*installationState) error) error {
	appended := false
	err := w.commitAttemptUpdate(ctx, func(state *installationState) error {
		if !w.flightOnly {
			return errFlightOnly
		}
		for _, a := range state.Attempts {
			if _, ok := w.flight.settled[a.AttemptID]; !ok {
				return errFlight
			}
		}
		before := len(state.Attempts)
		if err := update(state); err != nil {
			return err
		}
		if len(state.Attempts) != before+1 {
			return errFlight
		}
		appended = true
		return nil
	})
	w.fresh = appended && err == nil
	return err
}

// consumeFlight serializes spend. No store call is made while a live ticket
// exists. A successful lookup without a fresh commit can never mint a ticket.
func (s *FixedFileStore) consumeFlight(ctx context.Context, c *ApprovalAttemptComponent, call AuthenticatedCallContext, reg v0.RegistrationID, ref aa.ApprovalReference, p flightPolicy, tick uint64, preparation flightOutcome) (*flightTicket, error) {
	f := &s.flight
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.closed || f.active != nil || c == nil || c.store != s || tick == 0 || tick >= p.deadline {
		return nil, errFlight
	}
	writer := &flightWriter{FixedFileStore: s}
	owner := *c
	owner.store = writer
	created, err := owner.RequestAttempt(ctx, call, reg, ref)
	if err != nil {
		return nil, err
	}
	if !writer.fresh {
		return nil, errFlight
	}
	a, err := c.Attempt(ctx, created.Reference)
	if err != nil {
		return nil, err
	}
	if preparation != flightConfirmed || ctx.Err() != nil ||
		p.supervisor == ([32]byte{}) || p.profile == ([32]byte{}) || p.runner == ([32]byte{}) || p.preparation == ([16]byte{}) {
		return nil, errFlight
	}
	f.active = &flightTicket{binding: flightBinding{a, p}, last: tick}
	return f.active, nil
}

// publish records the independent custody and identity publication observation.
// Even an uncertain write consumes the one child slot.
func (f *passiveFlight) publish(t *flightTicket, child [32]byte, op [16]byte, outcome flightOutcome) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if t == nil || t != f.active || t.burned || t.child != ([32]byte{}) {
		return errFlight
	}
	t.child = child
	t.publication = op
	t.published = child != ([32]byte{}) && op != ([16]byte{}) && op != t.binding.policy.preparation && outcome == flightConfirmed
	if !t.published {
		t.burned = true
	}
	return nil
}

// release consumes the latch before checking the independently observed
// prelude/ready binding. Success represents one release, never a reusable grant.
func (f *passiveFlight) release(t *flightTicket, observed flightEvidence, tick uint64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if t == nil || t != f.active || t.burned {
		return errFlight
	}
	t.burned = true
	if !t.published || observed.binding != t.binding || observed.child != t.child ||
		tick < t.last || tick >= t.binding.policy.deadline {
		return errFlight
	}
	t.started, t.last = tick, tick
	return nil
}

// cancel also models lost delivery. No acknowledgement can undo it.
func (f *passiveFlight) cancel(t *flightTicket, tick uint64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if t == nil || t != f.active {
		return errFlight
	}
	t.burned = true
	if tick < t.last || t.absent {
		return errFlight
	}
	t.last = tick
	return nil
}

func (f *passiveFlight) absent(t *flightTicket, child [32]byte, tick uint64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if t == nil || t != f.active || child == ([32]byte{}) || child != t.child || t.absent || tick < t.last {
		return errFlight
	}
	t.burned, t.absent, t.last = true, true, tick
	return nil
}

// settle takes a confirmed, timing-valid terminal teardown observation and
// a separate exact completion-last join. Both are trusted fixture events.
func (f *passiveFlight) settle(t *flightTicket, op [16]byte, outcome flightOutcome, completed flightEvidence) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if t == nil || t != f.active || !t.absent || t.terminal {
		return errFlight
	}
	t.terminal = true
	if op == ([16]byte{}) || op == t.publication || op == t.binding.policy.preparation ||
		t.started == 0 || outcome != flightConfirmed || completed.binding != t.binding || completed.child != t.child {
		return errFlight
	}
	if f.settled == nil {
		f.settled = make(map[aa.AttemptID]flightEvidence)
	}
	f.settled[t.binding.AttemptID] = completed
	f.active = nil
	return nil
}

// shutdown invalidates all current-lifetime handles before owner handoff.
func (f *passiveFlight) shutdown() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.closed = true
	f.active = nil
}
