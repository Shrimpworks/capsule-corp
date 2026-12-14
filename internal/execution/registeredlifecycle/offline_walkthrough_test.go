package registeredlifecycle

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"capsule.local/capsule/internal/execution/approvalattempt"
	"capsule.local/capsule/internal/execution/authorityplane"
	"capsule.local/capsule/internal/execution/brokerapproval"
	cc "capsule.local/capsule/internal/execution/completioncomposer"
	"capsule.local/capsule/internal/execution/registrationstate"
	v0 "capsule.local/capsule/internal/protocol/v0candidate"
)

type walkthroughInput struct {
	Plan, Roles, Registration []byte
	View                      brokerapproval.Projection
}

func TestOfflineWalkthrough(t *testing.T) {
	encoded, ok := os.LookupEnv("CAPSULE_TEST_WALKTHROUGH")
	if !ok {
		t.Skip("pnpm walkthrough builds the public projection pair")
	}
	if len(encoded) > 32768 {
		t.Fatal("oversized fixture")
	}
	data, err := base64.StdEncoding.Strict().DecodeString(encoded)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != "6bebd6b7baba22691d693fd30d6a914acb51262d8b6fae9d41e32b23b5c89599" {
		t.Fatal("unexpected public fixture pair")
	}
	var inputs []walkthroughInput
	if err := json.Unmarshal(data, &inputs); err != nil || len(inputs) != 2 {
		t.Fatal("invalid fixture pair")
	}
	roles, err := authorityplane.DecodeRoleBindingsV0(inputs[1].Roles)
	if err != nil {
		t.Fatal(err)
	}
	h := integrationWithPair(t, true, inputs[0].Plan, inputs[1].Plan, roles)
	for i, r := range []v0.PlanRegistration{h.registrationA, h.registrationB} {
		item := inputs[i]
		decoded, err := v0.DecodePlanRegistration(item.Registration, v0.PlanRegistrationRoleBindings{
			RegistrationID: r.RegistrationID, PlanDigest: r.PlanDigest, InstallationID: r.InstallationID, EpochDigest: r.EpochDigest, SupervisorID: r.SupervisorID,
		})
		if err != nil || decoded.View() != r || item.View.RegistrationIDHex != fmt.Sprintf("%x", r.RegistrationID[:]) || item.View.PlanDigestHex != fmt.Sprintf("%x", r.PlanDigest[:]) || item.View.ApprovalEligible {
			t.Fatalf("registration %d mismatch: %v", i, err)
		}
	}
	ctx := t.Context()
	_, err = h.attempts.SubmitApproval(ctx, productionSubmitCall(), h.registrationB.RegistrationID, h.envelope)
	assertApprovalIntegrationClassification(t, err, approvalattempt.ClassificationBinding)
	if attempts, err := h.attempts.CreatedAttempts(ctx); err != nil || len(attempts) != 0 {
		t.Fatal("expected no attempts after refusal")
	}
	path := filepath.Join(t.TempDir(), "completion.json")
	store, err := cc.CreateFixedFileCompletionStore(path, h.registrationA.InstallationID, func(point cc.StoreCommitCheckpoint) error {
		if point == cc.CheckpointAfterCompletionRename {
			return errors.New("lost completion response")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	checkedEarly := false
	h.beforeRecovery = func(id approvalattempt.AttemptID, attempts *registrationstate.ApprovalAttemptComponent, lifecycle *registrationstate.FixedFileStoreV1) {
		p, err := cc.NewProducer(cc.ProducerSources{Attempts: attempts, Lifecycles: lifecycle, Store: store})
		if err != nil {
			t.Fatal(err)
		}
		_, err = p.Complete(ctx, fixtureResult(id))
		requireCompletionError(t, err, cc.ClassificationNotTerminal)
		if _, err = store.ReadDurableCompletion(ctx, id); !errors.Is(err, cc.ErrDurableCompletionNotFound) {
			t.Fatalf("early completion: %v", err)
		}
		checkedEarly = true
	}
	id, attempts, lifecycle := exerciseRecovery(t, h)
	if !checkedEarly {
		t.Fatal("missing early completion check")
	}
	sources := cc.ProducerSources{Attempts: attempts, Lifecycles: lifecycle, Store: store}
	saved := recoverCompletion(t, path, store, sources, id, h.registrationA)
	digest := saved.Digest()
	report := struct {
		Views               []brokerapproval.Projection
		Attempt, Completion string
		Operations          []string
		Receipt             receiptPreview
	}{
		Views:      []brokerapproval.Projection{inputs[0].View, inputs[1].View},
		Attempt:    fmt.Sprintf("%x", id[:]),
		Completion: fmt.Sprintf("%x", digest[:]),
		Receipt:    previewReceipt(t, saved, inputs[0].View),
	}
	for _, op := range durableOperations {
		if h.backend.Snapshot(id).ApplicationCounts[op] != 1 {
			t.Fatal("unexpected effect count")
		}
		report.Operations = append(report.Operations, string(op))
	}
	raw, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println("OFFLINE_ATTEMPT_V2", base64.StdEncoding.EncodeToString(raw))
}

func fixtureResult(id approvalattempt.AttemptID) cc.CommitRequest {
	return cc.CommitRequest{ObjectVersion: cc.DurableCompletionObjectVersion, ResultIntegrity: cc.ResultIntegrityTypedJSONSHA256, AttemptID: id, ResultJSON: []byte(`{"fixture":true}`)}
}

func requireCompletionError(t *testing.T, err error, want cc.Classification) {
	t.Helper()
	if got, ok := cc.ErrorClassification(err); !ok || got != want {
		t.Fatalf("completion %v, want %s", err, want)
	}
}

func recoverCompletion(t *testing.T, path string, store *cc.FixedFileCompletionStore, sources cc.ProducerSources, id approvalattempt.AttemptID, r v0.PlanRegistration) cc.DurableCompletion {
	t.Helper()
	ctx := t.Context()
	p, err := cc.NewProducer(sources)
	if err != nil {
		t.Fatal(err)
	}
	req := fixtureResult(id)
	_, err = p.Complete(ctx, req)
	requireCompletionError(t, err, cc.ClassificationRecoveryRequired)
	if _, err := store.ReadDurableCompletion(ctx, id); !errors.Is(err, cc.ErrCompletionCommitIndeterminate) {
		t.Fatal("expected fenced store")
	}
	store.Close()
	reopened, err := cc.OpenFixedFileCompletionStore(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	saved, err := reopened.ReadDurableCompletion(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	view := saved.CompletionRecord().View()
	if view.CommitSequence != 1 || view.AttemptID != id || view.RegistrationID != r.RegistrationID || view.PlanDigest != r.PlanDigest || view.Commit != cc.CompletionCommittedLast || view.Status != cc.CompletionSucceeded || view.Kind != cc.CompletionFakeNoGuest {
		t.Fatal("unexpected completion binding")
	}
	sources.Store = reopened
	p, err = cc.NewProducer(sources)
	if err != nil {
		t.Fatal(err)
	}
	retry, err := p.Complete(ctx, req)
	if err != nil || retry.Digest() != saved.Digest() {
		t.Fatalf("completion retry: %v", err)
	}
	req.ResultJSON = []byte(`{"fixture":false}`)
	_, err = p.Complete(ctx, req)
	requireCompletionError(t, err, cc.ClassificationReplay)
	final, err := reopened.ReadDurableCompletion(ctx, id)
	if err != nil || final.Digest() != saved.Digest() {
		t.Fatal("completion changed")
	}
	checkDamagedCopy(t, path, fixtureResult(id), saved.Digest())
	return final
}

// This disclosure is limited to the fixed synthetic result and public
// identifiers. Never serialize the store, envelope or transcript into HTML.
type receiptPreview struct {
	Registration, Plan, Manifest           string
	Result, ResultDigest, TranscriptDigest string
	Bytes, Sequence                        uint64
}

func previewReceipt(t *testing.T, record cc.DurableCompletion, broker brokerapproval.Projection) receiptPreview {
	t.Helper()
	if err := record.Validate(); err != nil {
		t.Fatal(err)
	}
	v := record.View()
	p := v.Projection
	result := v.Completion.View()
	if v.Terminal != cc.TerminalCompletedFakeLocal || v.RunnerIdentity != cc.RunnerIdentityUnresolvedFake ||
		v.Teardown != cc.TeardownFakeDestroyConfirmed || v.DescendantAbsence != cc.DescendantsFakeAbsent ||
		v.ResultIntegrity != cc.ResultIntegrityTypedJSONSHA256 || p.CleanupRequired ||
		p.AttemptID != result.AttemptID || p.PlanDigest != result.PlanDigest || p.RegistrationID != result.RegistrationID ||
		!bytes.Equal(result.ResultJSON, fixtureResult(p.AttemptID).ResultJSON) ||
		sha256.Sum256(result.ResultJSON) != result.ResultJSONDigest ||
		sha256.Sum256(v.Transcript) != v.TranscriptDigest {
		t.Fatal("unexpected offline evidence")
	}
	out := receiptPreview{
		Registration: fmt.Sprintf("%x", p.RegistrationID[:]), Plan: fmt.Sprintf("%x", p.PlanDigest[:]),
		Manifest: fmt.Sprintf("%x", p.SourceManifestDigest[:]),
		Result:   string(result.ResultJSON), Bytes: uint64(result.ResultJSONByteLength), Sequence: uint64(v.CommitSequence),
		ResultDigest: fmt.Sprintf("%x", result.ResultJSONDigest[:]), TranscriptDigest: fmt.Sprintf("%x", v.TranscriptDigest[:]),
	}
	if out.Registration != broker.RegistrationIDHex || out.Plan != broker.PlanDigestHex || out.Manifest != broker.Source.ManifestDigestHex {
		t.Fatal("receipt does not match reviewed proposal")
	}
	return out
}

// Vary only the stored result, then restore the exact snapshot and reopen.
func checkDamagedCopy(t *testing.T, path string, req cc.CommitRequest, want cc.DurableCompletionDigest) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	encode := base64.StdEncoding.EncodeToString
	original := []byte(encode(req.ResultJSON))
	if bytes.Count(raw, original) != 1 {
		t.Fatal("expected one stored fixture result")
	}
	changed := bytes.Replace(raw, original, []byte(encode([]byte(`{"fixture":null}`))), 1)
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	}()
	const name = "damaged.json"
	copyPath := filepath.Join(dir, name)
	write := func(b []byte) {
		if err := root.WriteFile(name, b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(changed)
	bad, err := cc.OpenFixedFileCompletionStore(copyPath, nil)
	if bad != nil {
		bad.Close()
		t.Fatal("damaged store returned a reader")
	}
	requireCompletionError(t, err, cc.ClassificationRecoveryRequired)
	write(raw)
	restored, err := cc.OpenFixedFileCompletionStore(copyPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer restored.Close()
	found, err := restored.ReadDurableCompletion(t.Context(), req.AttemptID)
	if err != nil || found.Digest() != want {
		t.Fatal("restored copy mismatch")
	}
}
