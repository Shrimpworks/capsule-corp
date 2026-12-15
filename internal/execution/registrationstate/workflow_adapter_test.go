package registrationstate

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"testing"

	"capsule.local/capsule/internal/execution/approvalattempt"
	"capsule.local/capsule/internal/execution/archivestate"
	"capsule.local/capsule/internal/execution/lifecyclestate"
	v0 "capsule.local/capsule/internal/protocol/v0candidate"
)

const workflowVersion = "capsule.test.single-attempt/v1"

type workflowState struct {
	Record  *lifecycleRecordDisk
	Digest  LifecycleSetDigest
	Effects []effectIndexEntryDisk
}

func (w workflowState) restore(s installationState) ([]lifecyclestate.Record, error) {
	if w.Record == nil {
		return nil, nil
	}
	r, err := restoreLifecycleRecord(*w.Record, s.TimeHighWaterUnixSeconds)
	if err != nil {
		return nil, err
	}
	return []lifecyclestate.Record{r}, nil
}

func (w workflowState) validate(s installationState) error {
	if len(s.Registrations) > 1 || len(s.Approvals) > 1 || len(s.Attempts) > 1 {
		return errCustody
	}
	records, err := w.restore(s)
	if err != nil {
		return err
	}
	if len(records) == 0 {
		if len(w.Effects) != 0 {
			return errCustody
		}
	} else {
		entries, err := effectTombstonesFromDisk(w.Effects)
		view := records[0].View()
		if err != nil || uint64(len(entries)) != uint64(view.OperationSequence) {
			return errCustody
		}
		for i, e := range entries {
			if e.AttemptID != view.Bindings.View().AttemptID || uint64(e.OperationSequence) != uint64(i+1) || e.VisibleV1Seed ||
				e.AttemptLocation.View().HotRecordOrdinal != 1 || e.IssuanceSnapshotGeneration > view.SnapshotGeneration {
				return errCustody
			}
		}
		if len(entries) > 0 && entries[len(entries)-1].EffectID != view.EffectID {
			return errCustody
		}
	}
	return validateV1State(s, records, w.Digest)
}

// OfflineRun bridges only the external Go test package. No test symbol is
// built into the daemon. The fake actor and ID sequence survive owner restarts.
type OfflineRun struct {
	generation   [32]byte
	ID           approvalattempt.AttemptID
	Registration v0.RegistrationID
	Installation v0.InstallationID
	Plan         v0.ExecutionPlanDigest
	Binding      lifecyclestate.BackendBinding
	Clock        TrustedClock
	Store        *FixedFileStoreV1
	attempts     *custodyAttempts
	effects      lifecycleEffectIDSequence
	owner        byte
	path         string
	want         custodyPayload
}

// BeginOfflineRun admits only the fixed public example. No caller-provided bytes.
func BeginOfflineRun(t *testing.T, lost bool) *OfflineRun {
	t.Helper()
	if !*offlineCustody {
		t.Skip("pnpm integration builds the protocol first")
	}
	ctx := t.Context()
	p := planCustody(t, false)
	s := newFixtureStore(t, true)
	id, err := registerCustody(t, s, p)
	if err != nil {
		t.Fatal(err)
	}
	want := custodyPayload{bytes.Clone(p.Manifest), bytes.Clone(p.Source), bytes.Clone(p.Input)}
	plan := sha256.Sum256(p.Plan)
	clear(p.Source)
	clear(p.Input)
	clear(p.Plan)
	clear(p.Manifest)
	s = &custodyStore{path: s.path, workflow: true}
	view, err := s.review(ctx, id)
	if err != nil || view.RegistrationIDHex != fmt.Sprintf("%x", id[:]) || view.PlanDigestHex != fmt.Sprintf("%x", plan) ||
		view.ApprovalEligible || view.InlineJSON.ContentBytesShown || view.InlineJSON.DigestHex != fmt.Sprintf("%x", sha256.Sum256(want.Input)) {
		t.Fatalf("broker readback: %v", err)
	}
	a, grant := custodyVerifier(t, s)
	approval, err := a.SubmitApproval(ctx, submitCall(), id, grant)
	if err != nil {
		t.Fatal(err)
	}
	s = &custodyStore{path: s.path, workflow: true}
	a, _ = custodyVerifier(t, s)
	if lost {
		s.lose = "attempt"
		if _, err = a.RequestAttempt(ctx, attemptCall(), id, approval.Reference); err == nil || !s.fenced {
			t.Fatal("attempt response loss did not fence")
		}
		s = &custodyStore{path: s.path, workflow: true}
		a, _ = custodyVerifier(t, s)
		state, err := s.snapshot(ctx)
		if err != nil || len(state.Attempts) != 1 {
			t.Fatal("no committed attempt after response loss")
		}
	}
	issued, err := a.RequestAttempt(ctx, attemptCall(), id, approval.Reference)
	if err != nil {
		t.Fatal(err)
	}
	replay, err := a.SubmitApproval(ctx, submitCall(), id, grant)
	if err != nil || replay.State != approvalattempt.ApprovalConsumed || replay.Reference != approval.Reference {
		t.Fatal("grant replay")
	}
	roles := ordinaryPlanBindings()
	binding, err := lifecyclestate.NewBackendBinding(lifecyclestate.BackendBindingView{
		Kind: lifecyclestate.BackendFakeNoGuest, ProtocolVersion: lifecyclestate.FakeBackendProtocolVersion,
		ImplementationIdentityDigest: lifecyclestate.BackendImplementationDigest(sha256.Sum256([]byte("offline-integration"))),
		BackendConfigurationDigest:   roles.BackendConfigurationDigest, BackendValidationRecordDigest: roles.BackendValidationRecordDigest,
	})
	if err != nil {
		t.Fatal(err)
	}
	r := &OfflineRun{ID: issued.Reference.AttemptID(), Registration: id, Installation: roles.InstallationID, Plan: plan, Binding: binding,
		Clock: &lockedClock{observation: 1_785_456_000}, path: s.path, want: want}
	r.Reopen(t)
	return r
}

// Reopen discards the serial test owner. There is no second registration
// database. The private candidate-commit callback persists one bounded image.
func (r *OfflineRun) Reopen(t *testing.T) {
	t.Helper()
	if r.Store != nil {
		if err := r.Store.CloseAfterLifecycleShutdown(t.Context()); err != nil {
			t.Fatal(err)
		}
		r.attempts.store.fenced = true
	}
	s := &custodyStore{path: r.path, workflow: true}
	image, err := s.load(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	state := image.State
	if len(state.Registrations) != 1 || len(state.Approvals) != 1 || len(state.Attempts) != 1 ||
		state.Registrations[0].Index.RegistrationID != r.Registration || state.Approvals[0].State != approvalattempt.ApprovalConsumed ||
		state.Approvals[0].ConsumedAttemptID != r.ID || state.Attempts[0].AttemptID != r.ID {
		t.Fatal("authority mismatch")
	}
	records, err := image.Workflow.restore(state)
	if err != nil {
		t.Fatal(err)
	}
	r.attempts, _ = custodyVerifier(t, s)
	r.owner++
	store := &FixedFileStoreV1{state: state, lifecycles: records, lifecycleSetDigest: image.Workflow.Digest, effectIDs: &r.effects,
		ownerSessionID: lifecycleOwnerID(t, r.owner), issuedPermits: make(map[approvalattempt.AttemptID]lifecyclestate.EffectPermit)}
	if r.owner > 1 && r.generation != imageStamp(image) {
		t.Fatal("prior owner generation changed")
	}
	r.generation = imageStamp(image)
	if image.Workflow.Record != nil {
		store.effectTombstones, err = effectTombstonesFromDisk(image.Workflow.Effects)
		if err != nil {
			t.Fatal(err)
		}
	}
	store.retainedEffects = make(map[lifecyclestate.EffectID]struct{})
	for _, e := range store.effectTombstones {
		store.retainedEffects[e.EffectID] = struct{}{}
	}
	store.v2Commit = func(ctx context.Context, _, _, _ LifecycleStoreFault, _ bool, next *installationState, rows *[]lifecyclestate.Record, tombs *[]archivestate.EffectIndexEntry) error {
		latest, err := s.load(ctx)
		if err != nil || len(*rows) != 1 || latest.Workflow.Digest != store.lifecycleSetDigest ||
			r.generation != imageStamp(latest) {
			store.recoveryRequired = true
			return errCustody
		}
		disk := lifecycleRecordToDisk((*rows)[0])
		latest.State = *next
		latest.Workflow = &workflowState{Record: &disk, Effects: effectTombstonesToDisk(*tombs), Digest: lifecycleSetDigest(*rows)}
		if err := s.publish(latest, "lifecycle"); err != nil {
			store.recoveryRequired = true
			return err
		}
		r.generation = imageStamp(latest)
		for _, e := range *tombs {
			store.retainedEffects[e.EffectID] = struct{}{}
		}
		return nil
	}
	r.Store = store
	if _, err = r.ResolveCreated(t.Context(), r.ID); err != nil {
		t.Fatal(err)
	}
}

// Test oracle retained outside the snapshot. It detects stale substitutions
// during this process and confers no installed rollback protection.
func imageStamp(image custodyImage) [32]byte {
	b, err := json.Marshal(image)
	if err != nil {
		panic(err)
	}
	return sha256.Sum256(b)
}

// ResolveCreated requires both retained payloads from the same verified generation.
func (r *OfflineRun) ResolveCreated(ctx context.Context, id approvalattempt.AttemptID) (CreatedAttempt, error) {
	read := &custodyRead{custodyStore: r.attempts.store}
	resolver := *r.attempts.ApprovalAttemptComponent
	resolver.store = read
	created, err := resolver.ResolveCreated(ctx, id)
	if err != nil {
		return CreatedAttempt{}, err
	}
	if r.generation != imageStamp(read.image) || id != r.ID || created.Attempt.RegistrationID != r.Registration || created.Attempt.PlanDigest != r.Plan ||
		len(read.image.Payloads) != 1 || read.image.Payloads[0].ID != r.Registration {
		return CreatedAttempt{}, errCustody
	}
	p := read.image.Payloads[0]
	if !bytes.Equal(p.Source, r.want.Source) || !bytes.Equal(p.Manifest, r.want.Manifest) || !bytes.Equal(p.Input, r.want.Input) {
		return CreatedAttempt{}, errCustody
	}
	return created, nil
}

func TestWorkflowRefusals(t *testing.T) {
	if !*offlineCustody {
		t.Skip("pnpm integration")
	}
	ctx := t.Context()
	p := planCustody(t, false)
	for _, reason := range []string{"cancel", "expiry", "crossed"} {
		t.Run(reason, func(t *testing.T) {
			s := newFixtureStore(t, true)
			candidate := p
			if reason == "crossed" {
				candidate = planCustody(t, true)
			}
			id, err := registerCustody(t, s, candidate)
			if err != nil {
				t.Fatal(err)
			}
			a, grant := custodyVerifier(t, s)
			callCtx := ctx
			switch reason {
			case "cancel":
				c, cancel := context.WithCancel(ctx)
				cancel()
				callCtx = c
			case "expiry":
				state, err := s.snapshot(ctx)
				if err != nil {
					t.Fatal(err)
				}
				a.clock = &lockedClock{observation: uint64(state.Registrations[0].Index.ExpiresAt)}
			}
			_, err = a.SubmitApproval(callCtx, submitCall(), id, grant)
			class, ok := approvalattempt.ErrorClassification(err)
			want := map[string]approvalattempt.Classification{"expiry": approvalattempt.ClassificationStale, "crossed": approvalattempt.ClassificationBinding, "cancel": approvalattempt.ClassificationLocalFailure}
			if !ok || class != want[reason] {
				t.Fatalf("%s: %v %v", reason, class, err)
			}
			state, err := s.snapshot(ctx)
			if err != nil || len(state.Approvals) != 0 || len(state.Attempts) != 0 {
				t.Fatal("refusal changed authority")
			}
		})
	}
	r := BeginOfflineRun(t, false)
	if _, err := readCustodyImage(r.path); err == nil {
		t.Fatal("M6 accepted M8 image")
	}
	if _, err := r.ResolveCreated(ctx, approvalattempt.AttemptID{8}); err == nil {
		t.Fatal("wrong attempt")
	}
	old := readBytes(t, r.path)
	if _, _, err := r.Store.EnsureLifecycle(ctx, r.ID, r.Binding); err != nil {
		t.Fatal(err)
	}
	image, err := r.attempts.store.load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	image.State.Attempts[0].Audience = "untrusted"
	if image.validate() == nil {
		t.Fatal("wrong audience")
	}
	image, err = r.attempts.store.load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	image.Workflow.Digest[0] ^= 1
	if err = image.validate(); !errors.Is(err, errCustody) {
		t.Fatal("mixed lifecycle generation")
	}

	if err = os.WriteFile(r.path, old, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = r.ResolveCreated(ctx, r.ID); err == nil {
		t.Fatal("stale generation accepted")
	}
}

func TestWorkflowByteValidator(t *testing.T) {
	if !*offlineCustody {
		t.Skip("pnpm integration")
	}
	p := planCustody(t, false)
	other := planCustody(t, true)
	roles := ordinaryPlanBindings()
	if err := p.validateAgainst(p.Plan, roles); err != nil {
		t.Fatal(err)
	}
	for _, mutate := range []func(*custodyPayload){
		func(q *custodyPayload) { q.Source = other.Source },
		func(q *custodyPayload) { q.Input = other.Input },
		func(q *custodyPayload) { q.Input = nil },
		func(q *custodyPayload) { q.Manifest = nil },
		func(q *custodyPayload) { q.Source = make([]byte, 262145) },
		func(q *custodyPayload) { q.Input = make([]byte, 262145) },
		func(q *custodyPayload) { q.Input = bytes.Repeat([]byte("!"), len(p.Input)) },
	} {
		q := p.custodyPayload
		mutate(&q)
		if q.validateAgainst(p.Plan, roles) == nil {
			t.Fatal("invalid payload accepted")
		}
	}
}

func TestWorkflowBeforeConsumption(t *testing.T) {
	if !*offlineCustody {
		t.Skip("pnpm integration")
	}
	ctx := t.Context()
	p := planCustody(t, false)
	for _, reason := range []string{"cancel", "expiry"} {
		t.Run(reason, func(t *testing.T) {
			s := newFixtureStore(t, true)
			id, err := registerCustody(t, s, p)
			if err != nil {
				t.Fatal(err)
			}
			a, grant := custodyVerifier(t, s)
			issued, err := a.SubmitApproval(ctx, submitCall(), id, grant)
			if err != nil || issued.State != approvalattempt.ApprovalUsable {
				t.Fatalf("grant: %v", err)
			}
			state, err := s.snapshot(ctx)
			if err != nil || len(state.Approvals) != 1 {
				t.Fatal("missing approval")
			}
			callCtx := ctx
			want := approvalattempt.ClassificationStale
			if reason == "cancel" {
				c, cancel := context.WithCancel(ctx)
				cancel()
				callCtx = c
				want = approvalattempt.ClassificationLocalFailure
			} else {
				a.clock = &lockedClock{observation: uint64(state.Approvals[0].ExpiresAt)}
			}
			_, err = a.RequestAttempt(callCtx, attemptCall(), id, issued.Reference)
			if class, ok := approvalattempt.ErrorClassification(err); !ok || class != want {
				t.Fatalf("%s: %v %v", reason, class, err)
			}
			reopened := &custodyStore{path: s.path, workflow: true}
			after, err := reopened.snapshot(ctx)
			if err != nil || len(after.Attempts) != 0 || len(after.Approvals) != 1 || after.ApprovalSetDigest != state.ApprovalSetDigest ||
				after.Approvals[0].State != approvalattempt.ApprovalUsable || after.Approvals[0].ConsumedAttemptID != (approvalattempt.AttemptID{}) {
				t.Fatal("grant consumed or attempt created")
			}
		})
	}
}
