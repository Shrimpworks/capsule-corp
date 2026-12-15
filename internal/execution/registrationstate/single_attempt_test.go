package registrationstate_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"capsule.local/capsule/internal/execution/approvalattempt"
	cc "capsule.local/capsule/internal/execution/completioncomposer"
	life "capsule.local/capsule/internal/execution/registeredlifecycle"
	rs "capsule.local/capsule/internal/execution/registrationstate"
)

func TestSingleAttempt(t *testing.T) {
	clean := exercise(t, false)
	recovered := exercise(t, true)
	a, b := clean.CompletionRecord().View(), recovered.CompletionRecord().View()
	if a.AttemptID != b.AttemptID || a.RegistrationID != b.RegistrationID || a.PlanDigest != b.PlanDigest ||
		a.ResultJSONDigest != b.ResultJSONDigest || !bytes.Equal(clean.PublicSummaryBytes(), recovered.PublicSummaryBytes()) {
		t.Fatal("interruption changed authority or result")
	}
	t.Log("Clean and interrupted: one registration, one consumed public grant, one attempt, one simulated start, one committed result each. No guest.")
}

func driver(t *testing.T, r *rs.OfflineRun, b *life.FakeBackend, hook life.CheckpointHook) *life.Component {
	t.Helper()
	c, err := life.NewCoordinator(r.Store.OwnerSessionID())
	if err != nil {
		t.Fatal(err)
	}
	d, err := life.New(life.Options{Attempts: r, Store: r.Store, Backend: b, Coordinator: c, Clock: r.Clock, Checkpoint: hook})
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func exercise(t *testing.T, lost bool) cc.DurableCompletion {
	t.Helper()
	ctx := t.Context()
	r := rs.BeginOfflineRun(t, lost)
	b, err := life.NewFakeBackend(r.Binding)
	if err != nil || b.CreatesGuest() {
		t.Fatalf("backend: %v", err)
	}
	path := filepath.Join(t.TempDir(), "result.json")
	store, err := cc.CreateFixedFileCompletionStore(path, r.Installation, func(point cc.StoreCommitCheckpoint) error {
		if lost && point == cc.CheckpointAfterCompletionRename {
			return errors.New("lost completion response")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	request := cc.CommitRequest{ObjectVersion: cc.DurableCompletionObjectVersion, ResultIntegrity: cc.ResultIntegrityTypedJSONSHA256, AttemptID: r.ID, ResultJSON: []byte(`{"fixture":true}`)}
	complete := func() (cc.DurableCompletion, error) {
		p, err := cc.NewProducer(cc.ProducerSources{Attempts: r, Lifecycles: r.Store, Store: store})
		if err != nil {
			t.Fatal(err)
		}
		return p.Complete(ctx, request)
	}
	if lost {
		interrupted := driver(t, r, b, func(_ context.Context, point life.Checkpoint, _ approvalattempt.AttemptID) error {
			if point == life.CheckpointAfterStartEffect {
				return errors.New("interrupt after start")
			}
			return nil
		})
		if _, err := interrupted.Drive(ctx, r.ID); err == nil || b.Snapshot(r.ID).ApplicationCounts[life.OperationStart] != 1 {
			t.Fatalf("start interruption: %v", err)
		}
		if _, err := complete(); err == nil {
			t.Fatal("early completion")
		}
		if _, err := store.ReadDurableCompletion(ctx, r.ID); !errors.Is(err, cc.ErrDurableCompletionNotFound) {
			t.Fatal("early publication")
		}
		r.Reopen(t)
	}
	d := driver(t, r, b, nil)
	if lost {
		if _, err := d.Recover(ctx, r.ID); err != nil {
			t.Fatal(err)
		}
	}
	// One owner and coordinator, with simultaneous requests for the same ID.
	replies := make(chan error, 2)
	for range 2 {
		go func() {
			v, err := d.Drive(ctx, r.ID)
			if err == nil && (v.AttemptID != r.ID || v.State != life.StateDestroyed || v.CleanupRequired) {
				err = errors.New("nonterminal replay")
			}
			replies <- err
		}()
	}
	first, second := <-replies, <-replies
	if first != nil || second != nil {
		t.Fatalf("concurrent drive: %v, %v", first, second)
	}
	for _, op := range []life.Operation{life.OperationPrepare, life.OperationCreate, life.OperationStart, life.OperationObserve, life.OperationStop, life.OperationDestroy} {
		if count := b.Snapshot(r.ID).ApplicationCounts[op]; count != 1 {
			t.Fatalf("%s applied %d times", op, count)
		}
	}
	if _, err := store.ReadDurableCompletion(ctx, r.ID); !errors.Is(err, cc.ErrDurableCompletionNotFound) {
		t.Fatal("unexpected prior result")
	}
	initial, err := complete()
	if lost {
		if err == nil {
			t.Fatal("expected response loss")
		}
		if _, err = store.ReadDurableCompletion(ctx, r.ID); !errors.Is(err, cc.ErrCompletionCommitIndeterminate) {
			t.Fatal("missing fence")
		}
	} else if err != nil {
		t.Fatal(err)
	}
	store.Close()
	r.Reopen(t)
	store, err = cc.OpenFixedFileCompletionStore(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	saved, err := store.ReadDurableCompletion(ctx, r.ID)
	if err != nil || saved.Validate() != nil || (!lost && saved.Digest() != initial.Digest()) {
		t.Fatalf("result readback: %v", err)
	}
	v := saved.CompletionRecord().View()
	if v.Kind != cc.CompletionFakeNoGuest || v.Status != cc.CompletionSucceeded || v.Commit != cc.CompletionCommittedLast ||
		v.AttemptID != r.ID || v.RegistrationID != r.Registration || v.PlanDigest != r.Plan || v.CommitSequence != 1 ||
		!bytes.Equal(v.ResultJSON, request.ResultJSON) || bytes.Contains(saved.PublicSummaryBytes(), request.ResultJSON) {
		t.Fatal("unexpected result binding")
	}
	digest := saved.TranscriptSHA256()
	summary := fmt.Sprintf(`{"state":"completed","attemptId":"attempt_%x","transcriptId":"transcript_sha256_%x"}`, r.ID[:], digest[:])
	if string(saved.PublicSummaryBytes()) != summary {
		t.Fatal("summary expanded")
	}
	inspectResult(t, r, store, summary)
	damagedResult(t, path, r, saved.Digest())
	retry, err := complete()
	if err != nil || retry.Digest() != saved.Digest() {
		t.Fatalf("completion replay: %v", err)
	}
	request.ResultJSON = []byte(`{"fixture":false}`)
	_, err = complete()
	if class, ok := cc.ErrorClassification(err); !ok || class != cc.ClassificationReplay {
		t.Fatalf("conflict: %v", err)
	}
	final, err := store.ReadDurableCompletion(ctx, r.ID)
	if err != nil || final.Digest() != saved.Digest() {
		t.Fatal("altered completion")
	}
	return saved
}

// The reader is selected by the test harness, never by a proposal. These
// fixed synthetic roles test disclosure, not caller authentication.
type inspectionRole uint8

const (
	owner inspectionRole = iota + 1
	agent
)

type inspector struct {
	role  inspectionRole
	store *cc.FixedFileCompletionStore
	run   *rs.OfflineRun
}

func (i inspector) read(ctx context.Context, id approvalattempt.AttemptID, full bool) ([]byte, error) {
	denied := errors.New("inspection refused")
	if (i.role != owner && i.role != agent) || (full && i.role != owner) || id != i.run.ID {
		return nil, denied
	}
	created, err := i.run.ResolveCreated(ctx, id)
	if err != nil {
		return nil, denied
	}
	saved, err := i.store.ReadDurableCompletion(ctx, id)
	if err != nil || saved.Validate() != nil {
		return nil, denied
	}
	v := saved.CompletionRecord().View()
	if v.AttemptID != id || v.PlanDigest != created.Attempt.PlanDigest || v.RegistrationID != created.Attempt.RegistrationID || v.Kind != cc.CompletionFakeNoGuest || v.Commit != cc.CompletionCommittedLast {
		return nil, denied
	}
	if full {
		return bytes.Clone(v.ResultJSON), nil
	}
	return saved.PublicSummaryBytes(), nil
}

func inspectResult(t *testing.T, r *rs.OfflineRun, store *cc.FixedFileCompletionStore, summary string) {
	t.Helper()
	ctx := t.Context()
	user := inspector{owner, store, r}
	bot := inspector{agent, store, r}
	unknown := r.ID
	unknown[0] ^= 1
	for _, bad := range []struct {
		reader inspector
		id     approvalattempt.AttemptID
		full   bool
	}{
		{bot, r.ID, true}, {user, unknown, true}, {bot, unknown, false}, {inspector{0, store, r}, r.ID, false},
	} {
		if got, err := bad.reader.read(ctx, bad.id, bad.full); err == nil || got != nil {
			t.Fatal("unauthorized disclosure")
		}
	}
	result, err := user.read(ctx, r.ID, true)
	if err != nil || string(result) != `{"fixture":true}` {
		t.Fatal("owner inspection")
	}
	clear(result)
	public, err := bot.read(ctx, r.ID, false)
	if err != nil || string(public) != summary {
		t.Fatal("unexpected agent disclosure")
	}
	again, err := user.read(ctx, r.ID, true)
	if err != nil || string(again) != `{"fixture":true}` {
		t.Fatal("inspection changed result")
	}
	t.Log("Owner fixture verified. Agent projection:", summary)
}

func damagedResult(t *testing.T, path string, r *rs.OfflineRun, want cc.DurableCompletionDigest) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	encode := func(s string) []byte { return []byte(base64.StdEncoding.EncodeToString([]byte(s))) }
	original := encode(`{"fixture":true}`)
	if bytes.Count(raw, original) != 1 {
		t.Fatal("expected one stored result")
	}
	changed := bytes.Replace(raw, original, encode(`{"fixture":null}`), 1)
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
	const name = "copy.json"
	copyPath := filepath.Join(dir, name)
	if err = root.WriteFile(name, changed, 0600); err != nil {
		t.Fatal(err)
	}
	bad, err := cc.OpenFixedFileCompletionStore(copyPath, nil)
	if bad != nil {
		bad.Close()
		t.Fatal("damaged result opened")
	}
	if class, ok := cc.ErrorClassification(err); !ok || class != cc.ClassificationRecoveryRequired {
		t.Fatalf("damage refusal: %v", err)
	}
	if err = root.WriteFile(name, raw, 0600); err != nil {
		t.Fatal(err)
	}
	restored, err := cc.OpenFixedFileCompletionStore(copyPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer restored.Close()
	saved, err := restored.ReadDurableCompletion(t.Context(), r.ID)
	if err != nil || saved.Digest() != want {
		t.Fatal("restored result mismatch")
	}
}
