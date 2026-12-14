package authorityplane

import (
	"bytes"
	"context"
	"testing"
	"time"
)

func TestOfflinePreviewAdmission(t *testing.T) {
	for _, name := range []string{"cancelled", "oversized", "stale-epoch", "occupied"} {
		t.Run(name, func(t *testing.T) {
			f := newPreviewFlow(t)
			ctx := t.Context()
			raw := f.ordinary
			method := ExpectedSubmitMainMJSV0MethodRecord()
			var release func()
			expected := Malformed
			switch name {
			case "cancelled":
				cancelled, cancel := context.WithCancel(ctx)
				cancel()
				ctx = cancelled
			case "oversized":
				raw = make([]byte, JobProposalV0RawMaxBytes+1)
			case "stale-epoch":
				f.core.supervisor.EpochSequence++
				expected = Binding
			case "occupied":
				var err error
				release, err = f.core.adapter.pool.acquire(passiveDaemonProcess, method.Service, PassiveConnectionID{1}, 1, flowLimitsForSubmit(method))
				if err != nil {
					t.Fatal(err)
				}
				expected = Capacity
			}
			reply, err := f.submit(ctx, raw)
			if release != nil {
				release()
			}
			if name == "cancelled" {
				if reason, ok := passiveTransportDisposition(err); !ok || reason != "caller-cancelled-before-dispatch" {
					t.Fatalf("cancellation: %v", err)
				}
			} else if class, ok := ErrorClassification(err); !ok || class != expected {
				t.Fatalf("unexpected rejection: %v", err)
			}
			if f.core.calls != 0 || f.store.count() != 0 || f.store.sequence != 0 || reply != (PassiveSubmitMainMJSV0Reply{}) {
				t.Fatal("pre-dispatch refusal reached planner or store")
			}
			t.Logf("Refused %s before planning", name)
			f.core.supervisor = passiveProductSupervisor()
			// Reuse the same connection so leaked admission capacity fails the retry.
			f.next = 0
			f.requireRestored(t)
		})
	}
}

func (f *previewFlow) requireRestored(t *testing.T) {
	t.Helper()
	reply, err := f.submit(t.Context(), f.ordinary)
	if err != nil {
		t.Fatal(err)
	}
	read := f.fetch(t, reply.RegistrationID)
	if f.store.count() != 1 || f.store.sequence != 1 || !bytes.Equal(read.ExactPlanBytes(), readFixture(t, "execution-plan/ordinary.cbor")) {
		t.Fatal("ordinary registration not restored")
	}
}

func TestOfflinePreviewRefusals(t *testing.T) {
	ordinaryPlan := readFixture(t, "execution-plan/ordinary.cbor")
	network := readFixture(t, "job-proposal/authority-network-placeholder.json")
	cases := []struct {
		name   string
		raw    func(*previewFlow) []byte
		stage  string
		class  Classification
		mutate func(*plannerResult)
	}{
		{name: "malformed", raw: func(*previewFlow) []byte { return []byte("{") }, stage: "decode"},
		{name: "forbidden-network", raw: func(*previewFlow) []byte { return network }, stage: "decode"},
		{name: "over-ceiling", raw: func(f *previewFlow) []byte { return bytes.Replace(f.ordinary, []byte("5000"), []byte("10001"), 1) }, stage: "resolve"},
		{class: Domain, name: "crossed-valid-plan", raw: func(f *previewFlow) []byte { return f.alternate }, mutate: func(r *plannerResult) { r.Plan = bytes.Clone(ordinaryPlan) }},
		{class: Domain, name: "altered-source", mutate: func(r *plannerResult) { r.Source[0] ^= 1 }},
		{class: Malformed, name: "altered-plan", mutate: func(r *plannerResult) { r.Plan[0] ^= 1 }},
		{class: Malformed, name: "altered-manifest", mutate: func(r *plannerResult) { r.Manifest[0] ^= 1 }},
		{class: LocalFailure, name: "failed-commit"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newPreviewFlow(t)
			raw := f.ordinary
			if tc.raw != nil {
				raw = tc.raw(f)
			}
			f.core.mutate = tc.mutate
			f.store.setCommitFailureForTest(tc.name == "failed-commit")
			reply, err := f.submit(t.Context(), raw)
			if err == nil || reply != (PassiveSubmitMainMJSV0Reply{}) || f.core.calls != 1 || f.store.count() != 0 || f.store.sequence != 0 {
				t.Fatalf("refusal left state or locator: %v", err)
			}
			if tc.stage != "" {
				if err.Error() != "planner refused at "+tc.stage {
					t.Fatal(err)
				}
			} else if class, ok := ErrorClassification(err); !ok || class != tc.class {
				t.Fatalf("unexpected failure: %v", err)
			}
			t.Logf("Refused %s before commit (%v)", tc.name, err)
			f.core.mutate = nil
			f.store.setCommitFailureForTest(false)
			f.requireRestored(t)
		})
	}
}

func TestOfflinePreviewLostReply(t *testing.T) {
	f := newPreviewFlow(t)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	committed := make(chan struct{})
	release := make(chan struct{})
	done := make(chan struct{})
	f.core.afterCommit = func() {
		close(committed)
		<-release
		close(done)
	}
	result := make(chan error, 1)
	go func() {
		_, err := f.submit(ctx, f.ordinary)
		result <- err
	}()
	select {
	case <-committed:
	case err := <-result:
		close(release)
		t.Fatalf("no commit: %v", err)
	}
	cancel()
	err := <-result
	close(release)
	<-done
	if reason, ok := passiveTransportDisposition(err); !ok || reason != "caller-cancelled-after-dispatch-response-unknown" || f.store.count() != 1 {
		t.Fatalf("lost reply: %v", err)
	}
	f.core.afterCommit = nil
	retry, err := f.submit(t.Context(), f.ordinary)
	if err != nil {
		t.Fatal(err)
	}
	if f.store.count() != 2 || retry.RegistrationID == f.store.records[0].id {
		t.Fatal("retry did not create a fresh registration")
	}
	first := f.fetch(t, f.store.records[0].id)
	second := f.fetch(t, retry.RegistrationID)
	if !bytes.Equal(first.ExactPlanBytes(), second.ExactPlanBytes()) || bytes.Equal(first.PlanRegistrationBytes(), second.PlanRegistrationBytes()) {
		t.Fatal("lost-response readback mismatch")
	}
	t.Log("Lost reply preserved first commit. Retry registered independently.")
}
