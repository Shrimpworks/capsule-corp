package registrationstate

import (
	"context"
	"errors"
	"sync"

	aa "capsule.local/capsule/internal/execution/approvalattempt"
	td "capsule.local/capsule/internal/execution/teardownpassive"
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
	supervisor  td.SupervisorIdentityDigest
	profile     td.ProfileDigest
	runner      td.RunnerDigest
	preparation td.OperationID
	deadline    uint64
}

type flightTicket struct {
	model          *td.Model
	deadline, last uint64
	burned         bool
}

type flightEvidence struct {
	binding td.Bindings
	child   td.ProcessIdentity
}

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
				return td.ErrRecovery
			}
		}
		before := len(state.Attempts)
		if err := update(state); err != nil {
			return err
		}
		if len(state.Attempts) != before+1 {
			return td.ErrState
		}
		appended = true
		return nil
	})
	w.fresh = appended && err == nil
	return err
}

// consumeFlight serializes spend. No store call is made while a live ticket
// exists. A successful lookup without a fresh commit can never mint a ticket.
func (s *FixedFileStore) consumeFlight(ctx context.Context, c *ApprovalAttemptComponent, call AuthenticatedCallContext, reg v0.RegistrationID, ref aa.ApprovalReference, p flightPolicy, tick uint64, preparation td.WriteOutcome) (*flightTicket, error) {
	f := &s.flight
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.closed || f.active != nil || c == nil || c.store != s || tick == 0 || tick >= p.deadline {
		return nil, td.ErrState
	}
	writer := &flightWriter{FixedFileStore: s}
	owner := *c
	owner.store = writer
	created, err := owner.RequestAttempt(ctx, call, reg, ref)
	if err != nil {
		return nil, err
	}
	if !writer.fresh {
		return nil, td.ErrState
	}
	a, err := c.Attempt(ctx, created.Reference)
	if err != nil {
		return nil, err
	}
	m, err := td.NewModel(td.Bindings{
		InstallationID: td.InstallationID(a.InstallationID), TrustEpochDigest: td.TrustEpochDigest(a.EpochDigest),
		SupervisorIdentityDigest: p.supervisor, AttemptID: td.AttemptID(a.AttemptID), ApprovalID: td.ApprovalID(a.ApprovalID),
		RegistrationID: td.RegistrationID(a.RegistrationID), PlanDigest: td.PlanDigest(a.PlanDigest),
		ProfileDigest: p.profile, RunnerDigest: p.runner, PreparationOperationID: p.preparation,
	})
	if err != nil {
		return nil, err
	}
	pending, err := m.BeginPreparation(p.preparation)
	if err != nil {
		return nil, err
	}
	if err = m.SettleWrite(pending, preparation); err != nil || !m.Decision().MayCreate || ctx.Err() != nil {
		return nil, td.ErrRecovery
	}
	f.active = &flightTicket{model: m, deadline: p.deadline, last: tick}
	return f.active, nil
}

// publish pins the sole observed child before the modeled ready/start edge.
func (f *passiveFlight) publish(t *flightTicket, child td.ProcessIdentity, op td.OperationID, outcome td.WriteOutcome) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if t == nil || t != f.active || t.burned {
		return td.ErrState
	}
	if err := t.model.ObserveCreatedCustody(child); err != nil {
		return err
	}
	pending, err := t.model.BeginRunnerIdentityWrite(op)
	if err != nil {
		return err
	}
	return t.model.SettleWrite(pending, outcome)
}

// release consumes the latch before checking the independently observed
// prelude/ready binding. Success represents one release, never a reusable grant.
func (f *passiveFlight) release(t *flightTicket, observed flightEvidence, tick uint64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if t == nil || t != f.active || t.burned {
		return td.ErrState
	}
	t.burned = true
	if observed.binding != t.model.Bindings() || observed.child != t.model.Snapshot().ProcessIdentity {
		return td.ErrBinding
	}
	if tick < t.last || tick >= t.deadline {
		return td.ErrClock
	}
	return t.model.AttemptStart(tick)
}

// cancel also models lost delivery. No acknowledgement can undo it.
func (f *passiveFlight) cancel(t *flightTicket, tick uint64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if t == nil || t != f.active {
		return td.ErrState
	}
	t.burned = true
	return t.model.LatchStop(td.TriggerCancellation, tick)
}

func (f *passiveFlight) absent(t *flightTicket, child td.ProcessIdentity, tick uint64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if t == nil || t != f.active {
		return td.ErrState
	}
	return t.model.ObserveAbsence(child, tick)
}

// settle models two distinct facts: exact terminal teardown publication
// and a separately supplied completion-last join for this exact child.
// Neither the fixed completion oracle alone nor EOF supplies that join.
func (f *passiveFlight) settle(t *flightTicket, op td.OperationID, outcome td.WriteOutcome, completed flightEvidence) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if t == nil || t != f.active {
		return td.ErrState
	}
	pending, err := t.model.BeginTerminalWrite(op)
	if err != nil {
		return err
	}
	if err = t.model.SettleWrite(pending, outcome); err != nil {
		return err
	}
	state := t.model.Snapshot()
	if !state.Start.Attempted || !state.TerminalConfirmed || state.TerminalDisposition != td.TerminalAbsenceRecorded ||
		completed.binding != t.model.Bindings() || completed.child != state.Absence.Identity {
		return td.ErrRecovery
	}
	if f.settled == nil {
		f.settled = make(map[aa.AttemptID]flightEvidence)
	}
	f.settled[aa.AttemptID(completed.binding.AttemptID)] = completed
	f.active = nil
	return nil
}

// shutdown invalidates all current-lifetime handles before owner handoff.
func (f *passiveFlight) shutdown() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.closed = true
	if f.active != nil {
		f.active.model.Restart()
		f.active = nil
	}
}
