package registrationstate

import (
	"context"
	"errors"
	"testing"

	aa "capsule.local/capsule/internal/execution/approvalattempt"
	td "capsule.local/capsule/internal/execution/teardownpassive"
)

type flightFixture struct {
	approvalHarness
	c       *ApprovalAttemptComponent
	vectors []aa.FixtureVector
	refs    [2]aa.ApprovalReference
}

func newFlight(t *testing.T, hook ApprovalAttemptCheckpointHook) *flightFixture {
	t.Helper()
	h := newApprovalHarness(t)
	h.store.enableFlight()
	x := &flightFixture{approvalHarness: h, vectors: []aa.FixtureVector{
		fixtureVector(t, h, 0x66, 1785456000, 1785456300, 0),
		fixtureVector(t, h, 0x67, 1785456000, 1785456300, 1),
	}}
	x.c = mustApprovalAttemptComponent(t, h, x.vectors, &approvalIDSequence{next: 1}, &attemptIDSequence{next: 1}, hook)
	for i, v := range x.vectors {
		a, err := x.c.SubmitApproval(t.Context(), submitCall(), h.registrationID, v.EnvelopeBytes)
		if err != nil {
			t.Fatal(err)
		}
		x.refs[i] = a.Reference
	}
	return x
}

func (x *flightFixture) consume(ctx context.Context, i int, outcome td.WriteOutcome) (*flightTicket, error) {
	p := flightPolicy{td.SupervisorIdentityDigest{1}, td.ProfileDigest{2}, td.RunnerDigest{3}, td.OperationID{4}, 100}
	return x.store.consumeFlight(ctx, x.c, attemptCall(), x.registrationID, x.refs[i], p, 10, outcome)
}

func (x *flightFixture) reopen(t *testing.T) {
	t.Helper()
	x.store.flight.shutdown()
	s, err := NewFixedFileStore(x.path, InitialState{})
	if err != nil {
		t.Fatal(err)
	}
	x.store = s
	s.enableFlight()
	x.c = mustApprovalAttemptComponent(t, x.approvalHarness, x.vectors, &approvalIDSequence{next: 9}, &attemptIDSequence{next: 9}, nil)
}

func (x *flightFixture) fenced(t *testing.T) {
	t.Helper()
	if _, err := x.c.RequestAttempt(t.Context(), attemptCall(), x.registrationID, x.refs[1]); err == nil {
		t.Fatal("legacy bypass")
	}
	for i := range x.refs {
		if ticket, err := x.consume(t.Context(), i, td.WriteConfirmed); err == nil || ticket != nil {
			t.Fatal("new authority while fenced")
		}
	}
	ids, err := x.c.CreatedAttempts(t.Context())
	if err != nil || len(ids) != 1 {
		t.Fatalf("spends %v: %v", ids, err)
	}
}

func flightOK(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestFlightConcurrentConsumeAndRelease(t *testing.T) {
	x := newFlight(t, nil)
	ctx := t.Context()
	wins := make(chan *flightTicket, 24)
	for range cap(wins) {
		go func() { ticket, _ := x.consume(ctx, 0, td.WriteConfirmed); wins <- ticket }()
	}
	var winner *flightTicket
	for range cap(wins) {
		if a := <-wins; a != nil {
			if winner != nil {
				t.Fatal("duplicate consume")
			}
			winner = a
		}
	}
	if winner == nil {
		t.Fatal("no winner")
	}
	x.fenced(t)
	f := &x.store.flight
	e := flightEvidence{winner.model.Bindings(), td.ProcessIdentity{7}}
	flightOK(t, f.publish(winner, e.child, td.OperationID{5}, td.WriteConfirmed))
	replies := make(chan error, 24)
	for range cap(replies) {
		go func() { replies <- f.release(winner, e, 20) }()
	}
	n := 0
	for range cap(replies) {
		if <-replies == nil {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("%d starts", n)
	}
	other := e
	other.child[0]++
	if f.release(winner, other, 21) == nil || f.publish(winner, other.child, td.OperationID{8}, td.WriteConfirmed) == nil {
		t.Fatal("replacement child")
	}
	if f.settle(winner, td.OperationID{6}, td.WriteConfirmed, e) == nil || f.absent(winner, other.child, 22) == nil {
		t.Fatal("missing or wrong absence")
	}
	x.fenced(t)
	flightOK(t, f.absent(winner, e.child, 23))
	x.fenced(t)
	flightOK(t, f.settle(winner, td.OperationID{6}, td.WriteConfirmed, e))
	if _, err := x.consume(ctx, 0, td.WriteConfirmed); err == nil {
		t.Fatal("regrant")
	}
	_, err := x.consume(ctx, 1, td.WriteConfirmed)
	flightOK(t, err)
	if f.release(winner, e, 24) == nil {
		t.Fatal("stale ticket")
	}
}

func TestFlightLostReply(t *testing.T) {
	x := newFlight(t, func(_ context.Context, p ApprovalAttemptCheckpoint) error {
		if p == CheckpointAfterAttemptCommit {
			return errors.New("reply lost")
		}
		return nil
	})
	if ticket, err := x.consume(t.Context(), 0, td.WriteConfirmed); err == nil || ticket != nil {
		t.Fatal("lost spend returned authority")
	}
	x.fenced(t)
	prior, _ := x.c.CreatedAttempts(t.Context())
	x.reopen(t)
	x.fenced(t)
	replay, err := x.c.RequestAttempt(t.Context(), attemptCall(), x.registrationID, x.refs[0])
	flightOK(t, err)
	if replay.Reference != prior[0] || x.store.flight.active != nil {
		t.Fatal("lookup recreated authority")
	}
}

func TestFlightRestart(t *testing.T) {
	for stage, name := range []string{"prepared", "published", "released", "cancelled", "absent", "settled"} {
		t.Run(name, func(t *testing.T) {
			x := newFlight(t, nil)
			a, err := x.consume(t.Context(), 0, td.WriteConfirmed)
			flightOK(t, err)
			f := &x.store.flight
			e := flightEvidence{a.model.Bindings(), td.ProcessIdentity{7}}
			steps := []func() error{
				func() error { return f.publish(a, e.child, td.OperationID{5}, td.WriteConfirmed) },
				func() error { return f.release(a, e, 20) },
				func() error { return f.cancel(a, 21) },
				func() error { return f.absent(a, e.child, 22) },
				func() error { return f.settle(a, td.OperationID{6}, td.WriteConfirmed, e) },
			}
			for _, step := range steps[:stage] {
				flightOK(t, step())
			}
			x.reopen(t)
			x.fenced(t)
			if f.release(a, e, 23) == nil || x.store.flight.release(a, e, 23) == nil {
				t.Fatal("restart restored start")
			}
		})
	}
}

func TestFlightMutations(t *testing.T) {
	for _, name := range []string{"epoch", "child", "attempt", "deadline", "expired", "regression", "cancel", "unpublished", "unknown preparation", "unknown publication", "unknown terminal", "wrong join"} {
		t.Run(name, func(t *testing.T) {
			x := newFlight(t, nil)
			outcome := td.WriteConfirmed
			if name == "unknown preparation" {
				outcome = td.WriteIndeterminate
			}
			a, err := x.consume(t.Context(), 0, outcome)
			if name == "unknown preparation" {
				if a != nil || err == nil {
					t.Fatal("ambiguous spend")
				}
				x.fenced(t)
				return
			}
			flightOK(t, err)
			f := &x.store.flight
			e := flightEvidence{a.model.Bindings(), td.ProcessIdentity{7}}
			if name == "unknown publication" {
				outcome = td.WriteIndeterminate
			}
			if name != "unpublished" {
				flightOK(t, f.publish(a, e.child, td.OperationID{5}, outcome))
			}
			bad := e
			tick := uint64(20)
			switch name {
			case "epoch":
				bad.binding.TrustEpochDigest[0]++
			case "attempt":
				bad.binding.AttemptID[0]++
			case "child":
				bad.child[0]++
			case "deadline":
				tick = 100
			case "expired":
				tick = 101
			case "regression":
				tick = 9
			case "cancel":
				flightOK(t, f.cancel(a, 15))
			case "unknown terminal", "wrong join":
				flightOK(t, f.release(a, e, 20))
				flightOK(t, f.absent(a, e.child, 21))
				if name == "wrong join" {
					bad.child[0]++
				} else {
					outcome = td.WriteIndeterminate
				}
				if f.settle(a, td.OperationID{6}, outcome, bad) == nil {
					t.Fatal("unsafe settlement")
				}
				x.fenced(t)
				return
			}
			if f.release(a, bad, tick) == nil || f.release(a, e, 21) == nil || a.model.Snapshot().Start.Attempted {
				t.Fatal("start or retry")
			}
			x.fenced(t)
		})
	}
}

func TestFlightCompetingApprovalsAndLostStartReply(t *testing.T) {
	x := newFlight(t, nil)
	ctx := t.Context()
	results := make(chan *flightTicket, 2)
	for i := range x.refs {
		go func() { a, _ := x.consume(ctx, i, td.WriteConfirmed); results <- a }()
	}
	a, b := <-results, <-results
	if (a == nil) == (b == nil) {
		t.Fatal("expected one winning approval")
	}
	if a == nil {
		a = b
	}
	f := &x.store.flight
	e := flightEvidence{a.model.Bindings(), td.ProcessIdentity{7}}
	flightOK(t, f.publish(a, e.child, td.OperationID{5}, td.WriteConfirmed))
	flightOK(t, f.release(a, e, 20))
	// The reply is dropped. Neither another release nor another spend is allowed.
	for i := range x.refs {
		if _, err := x.consume(ctx, i, td.WriteConfirmed); err == nil {
			t.Fatal("new spend after lost start reply")
		}
	}
	if f.release(a, e, 21) == nil || a.model.Snapshot().Start.Tick != 20 {
		t.Fatal("start redriven")
	}
	ids, err := x.c.CreatedAttempts(ctx)
	flightOK(t, err)
	if len(ids) != 1 {
		t.Fatal("competing spend")
	}
}
