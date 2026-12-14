package registrationstate

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"capsule.local/capsule/internal/execution/approvalattempt"
	"capsule.local/capsule/internal/execution/authorityplane"
	transport "capsule.local/capsule/internal/protocol/typedguesttransportpassive"
	v0 "capsule.local/capsule/internal/protocol/v0candidate"
)

var offlineCustody = flag.Bool("offline-custody", false, "use the compiled planner on public input fixtures")

type custodyProposal struct {
	Plan, InlineDigest []byte
	custodyPayload
}

func planCustody(t *testing.T, alternate bool) custodyProposal {
	t.Helper()
	raw := readBytes(t, filepath.Join(conformanceRoot, "job-proposal/ordinary.json"))
	canonical := readBytes(t, filepath.Join(conformanceRoot, "canonical-inline-input/ordinary.json"))
	if alternate {
		raw = bytes.Replace(raw, []byte("return value;"), []byte("return 1 < 2;"), 1)
		raw = bytes.Replace(raw, []byte("rocket:"), []byte("planet:"), 1)
		canonical = bytes.Replace(canonical, []byte("rocket:"), []byte("planet:"), 1)
	}
	initial := ordinaryInitialState()
	req, err := authorityplane.NewPassiveSubmitMainMJSV0Request(0, authorityplane.PassiveRequestID{1}, initial.InstallationID, initial.EpochSequence, initial.EpochDigest, raw)
	if err != nil {
		t.Fatal(err)
	}
	clear(raw)
	cmd := exec.CommandContext(t.Context(), "node", "../../../scripts/offline-preview-planner.mjs", "--custody-v1")
	cmd.Stdin = bytes.NewReader(req.ProposalBytes())
	data, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	var p custodyProposal
	if err = decodeOneClosedJSON(data, &p); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(p.Input, canonical) {
		t.Fatal("planner changed canonical input")
	}
	return p
}

func registerCustody(t *testing.T, s *custodyStore, p custodyProposal) (v0.RegistrationID, error) {
	t.Helper()
	roles, err := p.validate(p.Plan)
	if err != nil || !bytes.Equal(roles.InlineInputDigest[:], p.InlineDigest) {
		return v0.RegistrationID{}, errCustody
	}
	state, err := s.snapshot(t.Context())
	if err != nil {
		return v0.RegistrationID{}, err
	}
	ids := identifierSourceFunc(func(context.Context) (v0.RegistrationID, error) {
		if state.LastRegistrationSequence >= 2 {
			return v0.RegistrationID{}, errCustody
		}
		return repeated16[v0.RegistrationID](0x33 + byte(state.LastRegistrationSequence)), nil
	})
	component := mustComponent(t, custodyRegistration{s, p.custodyPayload}, &lockedClock{observation: 1_785_456_000}, ids)
	issued, err := component.RegisterPlan(t.Context(), AuthenticatedCallContext{Authenticated: true, Role: CallerDaemon, Purpose: RegisterPlanPurpose}, p.Plan, roles)
	if err != nil {
		return v0.RegistrationID{}, err
	}
	return issued.View().RegistrationID, nil
}

func custodyVerifier(t *testing.T, s *custodyStore) (*custodyAttempts, []byte) {
	t.Helper()
	var f struct{ X, Y, Envelope string }
	if err := json.Unmarshal(readBytes(t, "../testdata/public-approval.json"), &f); err != nil {
		t.Fatal(err)
	}
	decode := func(x string) []byte {
		b, err := hex.DecodeString(x)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	var key approvalattempt.ApprovalP256PublicKey
	copy(key.X[:], decode(f.X))
	copy(key.Y[:], decode(f.Y))
	initial := ordinaryInitialState()
	auth, err := approvalattempt.NewPassiveApprovalKeyAuthorization(key, initial.InstallationID, initial.EpochSequence, initial.EpochDigest, 1_785_455_900, 1_785_456_400)
	if err != nil {
		t.Fatal(err)
	}
	verifier, err := approvalattempt.NewProductionShapedVerifier([]approvalattempt.ApprovalKeyAuthorization{auth})
	if err != nil {
		t.Fatal(err)
	}
	a, err := NewApprovalAttempt(ApprovalAttemptOptions{
		Store: s, Clock: &lockedClock{observation: 1_785_456_000}, Verifier: verifier,
		ApprovalIdentifiers: &approvalIDSequence{next: 1}, AttemptIdentifiers: &attemptIDSequence{next: 1},
		Integrity: storeIntegrityAssessor{store: s},
	})
	if err != nil {
		t.Fatal(err)
	}
	return &custodyAttempts{a, s}, decode(f.Envelope)
}

func TestOfflineCustody(t *testing.T) {
	if !*offlineCustody {
		t.Skip("pnpm custody builds the protocol first")
	}
	first, second := planCustody(t, false), planCustody(t, true)
	t.Run("refusals", func(t *testing.T) { testCustodyRefusals(t, first, second) })
	t.Run("publication", func(t *testing.T) { testCustodyPublication(t, first) })
	ctx := t.Context()
	s := newCustodyStore(t)
	path := s.path
	id, err := registerCustody(t, s, first)
	if err != nil {
		t.Fatal(err)
	}
	other, err := registerCustody(t, s, second)
	if err != nil || id == other {
		t.Fatalf("second registration: %v", err)
	}
	want := custodyPayload{bytes.Clone(first.Manifest), bytes.Clone(first.Source), bytes.Clone(first.Input)}
	clear(first.Source)
	clear(first.Input)
	clear(first.Manifest)
	clear(first.Plan)
	s = &custodyStore{path: path}
	for _, locator := range []v0.RegistrationID{id, other} {
		view, err := s.review(ctx, locator)
		if err != nil || view.ApprovalEligible || view.InlineJSON.ContentBytesShown {
			t.Fatalf("Broker readback: %v", err)
		}
		expected := want.Input
		if locator == other {
			expected = second.Input
		}
		digest := sha256.Sum256(expected)
		if view.InlineJSON.DigestHex != hex.EncodeToString(digest[:]) || view.InlineJSON.ByteLength != uint64(len(expected)) {
			t.Fatal("wrong Broker commitment")
		}
	}
	if _, err = s.review(ctx, v0.RegistrationID{9}); err == nil {
		t.Fatal("unknown registration")
	}
	a, grant := custodyVerifier(t, s)
	if _, err = a.SubmitApproval(ctx, submitCall(), other, grant); err == nil {
		t.Fatal("crossed approval")
	}
	approval, err := a.SubmitApproval(ctx, submitCall(), id, grant)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = a.RequestAttempt(ctx, attemptCall(), other, approval.Reference); err == nil {
		t.Fatal("crossed attempt")
	}
	// Reopen after approval, then lose the consume/create response.
	s = &custodyStore{path: path, lose: "attempt"}
	a, _ = custodyVerifier(t, s)
	if _, err = a.RequestAttempt(ctx, attemptCall(), id, approval.Reference); err == nil || !s.fenced {
		t.Fatal("expected indeterminate attempt")
	}
	s = &custodyStore{path: path}
	a, _ = custodyVerifier(t, s)
	committed := readBytes(t, path)
	beforeRetry, err := s.snapshot(ctx)
	if err != nil || len(beforeRetry.Attempts) != 1 || len(beforeRetry.Approvals) != 1 ||
		beforeRetry.Approvals[0].State != approvalattempt.ApprovalConsumed ||
		beforeRetry.Approvals[0].ConsumedAttemptID != beforeRetry.Attempts[0].AttemptID {
		t.Fatal("consume/create missing before retry")
	}
	created, err := a.RequestAttempt(ctx, attemptCall(), id, approval.Reference)
	if err != nil {
		t.Fatal(err)
	}
	attempt := created.Reference.AttemptID()
	if attempt != beforeRetry.Attempts[0].AttemptID || !bytes.Equal(committed, readBytes(t, path)) {
		t.Fatal("retry changed committed state")
	}
	replay, err := a.SubmitApproval(ctx, submitCall(), id, grant)
	if err != nil || replay.State != approvalattempt.ApprovalConsumed {
		t.Fatal("grant not consumed")
	}
	state, err := s.snapshot(ctx)
	if err != nil || len(state.Registrations) != 2 || len(state.Approvals) != 1 || len(state.Attempts) != 1 {
		t.Fatal("unexpected authority counts")
	}
	if _, err = a.selectBytes(ctx, approvalattempt.AttemptID{7}); err == nil {
		t.Fatal("unknown attempt")
	}
	for range 2 {
		got, err := a.selectBytes(ctx, attempt)
		if err != nil || !bytes.Equal(got.Input, want.Input) || !bytes.Equal(got.Manifest, want.Manifest) || !bytes.Equal(got.Source, want.Source) {
			t.Fatalf("attempt selection: %v", err)
		}
		clear(got.Input)
		clear(got.Source)
		clear(got.Manifest)
	}
	t.Logf("Two registrations, one consumed public approval, one attempt. Recovered %d source bytes and %d canonical input bytes by AttemptID. No guest.", len(want.Source), len(want.Input))
	t.Logf("Single snapshot after retry: %d bytes", len(readBytes(t, path)))
	testCustodyCorruption(t, s, attempt)
	if err := s.persistTimeHighWater(ctx, state.Registrations[0].Index.ExpiresAt); err != nil {
		t.Fatal(err)
	}
	expired := readBytes(t, path)
	a, _ = custodyVerifier(t, &custodyStore{path: path})
	if replayed, err := a.RequestAttempt(ctx, attemptCall(), id, approval.Reference); err != nil || replayed != created {
		t.Fatalf("expired committed replay: %v", err)
	}
	if recovered, err := a.ResolveCreated(ctx, attempt); err != nil || recovered.Attempt.AttemptID != attempt {
		t.Fatalf("expired committed recovery: %v", err)
	}
	if got, err := a.selectBytes(ctx, attempt); err != nil || !bytes.Equal(got.Input, want.Input) || !bytes.Equal(got.Source, want.Source) || !bytes.Equal(expired, readBytes(t, path)) {
		t.Fatal("expiry changed recovery")
	}
	if _, err = s.review(ctx, id); err == nil {
		t.Fatal("expired review")
	}
}

func testCustodyRefusals(t *testing.T, first, second custodyProposal) {
	capBytes := int64(InternalAlphaMaxActiveStoreBytes)
	if !custodySizeAllowed(capBytes-1) || custodySizeAllowed(capBytes) || custodySizeAllowed(capBytes+1) {
		t.Fatal("active store stop boundary")
	}
	s := newCustodyStore(t)
	before := readBytes(t, s.path)
	for _, mutate := range []func(*custodyProposal){
		func(p *custodyProposal) { p.Input = nil },
		func(p *custodyProposal) { p.Input = second.Input },
		func(p *custodyProposal) { p.Source = second.Source },
		func(p *custodyProposal) { p.Manifest = second.Manifest },
		func(p *custodyProposal) { p.Plan = second.Plan },
		func(p *custodyProposal) { p.InlineDigest = second.InlineDigest },
		func(p *custodyProposal) { p.Input = bytes.Repeat([]byte("0"), transport.PayloadMaximumBytes+1) },
		func(p *custodyProposal) { p.Input = append(bytes.Clone(p.Input), ' ') },
	} {
		bad := first
		mutate(&bad)
		if _, err := registerCustody(t, s, bad); err == nil || !bytes.Equal(before, readBytes(t, s.path)) {
			t.Fatal("rejected data changed registration state")
		}
	}
}

func testCustodyPublication(t *testing.T, p custodyProposal) {
	s := newCustodyStore(t)
	ctx := t.Context()
	s.abort = "registration"
	if _, err := registerCustody(t, s, p); err == nil {
		t.Fatal("expected abort")
	}
	if image, err := s.load(ctx); err != nil || len(image.Payloads) != 0 || len(image.State.Registrations) != 0 {
		t.Fatal("partial publication")
	}
	s.abort = ""
	s.lose = "registration"
	if _, err := registerCustody(t, s, p); !errors.Is(err, ErrCommitOutcomeIndeterminate) || !s.fenced {
		t.Fatalf("expected registration fence: %v", err)
	}
	if _, err := s.load(ctx); err == nil {
		t.Fatal("fenced read")
	}
	s = &custodyStore{path: s.path}
	image, err := s.load(ctx)
	if err != nil || len(image.Payloads) != 1 || !bytes.Equal(image.Payloads[0].Input, p.Input) {
		t.Fatal("missing committed bytes")
	}
	retry, err := registerCustody(t, s, p)
	if err != nil || retry == image.Payloads[0].ID {
		t.Fatal("registration retry must be fresh")
	}
}

func testCustodyCorruption(t *testing.T, s *custodyStore, id approvalattempt.AttemptID) {
	ctx := t.Context()
	raw := readBytes(t, s.path)
	for _, change := range []func(*custodyImage){
		func(i *custodyImage) {
			i.State.Registrations = i.State.Registrations[:1]
			i.Payloads = i.Payloads[:1]
		},
		func(i *custodyImage) { i.State.RegistrationSetDigest[0] ^= 1 },
		func(i *custodyImage) { i.State.LastRegistrationSequence++ },
		func(i *custodyImage) { i.Version = "v0" },
		func(i *custodyImage) { i.State.EpochSequence++ },
		func(i *custodyImage) { i.State.EpochDigest[0]++ },
		func(i *custodyImage) { i.State.InstallationID[0]++ },
		func(i *custodyImage) { i.State.TrustPhase = TrustRepairRequired },
		func(i *custodyImage) { i.Payloads[0].Input[0] ^= 1 },
		func(i *custodyImage) { i.Payloads = i.Payloads[:1] },
		func(i *custodyImage) { i.Payloads[0].Input = i.Payloads[1].Input },
		func(i *custodyImage) { i.Payloads[0].Source = i.Payloads[1].Source },
		func(i *custodyImage) { i.Payloads[0].ID = i.Payloads[1].ID },
		func(i *custodyImage) { i.Payloads[0].Manifest = nil },
	} {
		image, err := s.load(ctx)
		if err != nil {
			t.Fatal(err)
		}
		change(&image)
		damaged, err := json.Marshal(image)
		if err != nil {
			t.Fatal(err)
		}
		checkBadImage(t, s.path, damaged, raw, id)
	}
	checkBadImage(t, s.path, raw[:len(raw)/2], raw, id)
	checkBadImage(t, s.path, append(bytes.Clone(raw), ' '), raw, id)
	if err := os.Truncate(s.path, int64(InternalAlphaMaxActiveStoreBytes)); err != nil {
		t.Fatal(err)
	}
	if _, err := readCustodyImage(s.path); err == nil {
		t.Fatal("accepted capacity stop")
	}
	if err := persistV2Mutation(s.path, raw, nil); err != nil {
		t.Fatal(err)
	}
}

func checkBadImage(t *testing.T, path string, bad, original []byte, id approvalattempt.AttemptID) {
	t.Helper()
	if err := persistV2Mutation(path, bad, nil); err != nil {
		t.Fatal(err)
	}
	a, _ := custodyVerifier(t, &custodyStore{path: path})
	if _, err := a.selectBytes(t.Context(), id); err == nil || !a.store.fenced || !bytes.Equal(bad, readBytes(t, path)) {
		t.Fatal("corruption did not fence without rewrite")
	}
	if err := persistV2Mutation(path, original, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := a.selectBytes(t.Context(), id); err == nil {
		t.Fatal("fence cleared")
	}
	fresh, _ := custodyVerifier(t, &custodyStore{path: path})
	if _, err := fresh.selectBytes(t.Context(), id); err != nil {
		t.Fatal(err)
	}
}
