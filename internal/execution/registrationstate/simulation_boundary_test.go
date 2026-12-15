package registrationstate

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"capsule.local/capsule/internal/execution/approvalattempt"
)

// These are public, unsigned known answers, never credentials or a wire codec.
// The independent expected bytes and checkpoint survive a modeled reopen.
type simulationDecision struct {
	Object, Purpose, Audience, KeyDomain                 string
	Installation, Epoch, Registration, PlanDigest, Nonce string
	Expires                                              uint64
}

type simulationImage struct {
	Schema      string
	Generation  int
	Phase       string
	Decision    simulationDecision
	Plan        []byte
	Payload     custodyPayload
	Run, Result string
}

type simulationFixture struct {
	generation int
	decision   simulationDecision
	payload    custodyPayload
	plan       []byte
}

func newSimulationFixture(t *testing.T) simulationFixture {
	t.Helper()
	if !*offlineCustody {
		t.Skip("pnpm simulation:boundary builds the planner")
	}
	p := planCustody(t, false)
	if err := p.validateAgainst(p.Plan, ordinaryPlanBindings()); err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(p.Plan)
	return simulationFixture{generation: simRegistered,
		decision: simulationDecision{
			Object: "test.simulation-decision", Purpose: "test.simulate", Audience: "test.simulation-only",
			KeyDomain: "test.simulation-key", Installation: "test.simulation-installation", Epoch: "test.simulation-epoch-1",
			Registration: "test.simulation-registration-1", PlanDigest: hex.EncodeToString(digest[:]), Nonce: "test.nonce-1", Expires: 200,
		}, payload: p.custodyPayload, plan: p.Plan,
	}
}

func simulationBytes(value any) []byte {
	raw, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	return raw
}

const (
	simRegistered = 1
	simConsumed   = 2
	simCompleted  = 3
)

func (f simulationFixture) image(generation int) []byte {
	image := simulationImage{Schema: "test.simulation-store/1", Generation: generation, Phase: "registered", Plan: f.plan, Payload: f.payload}
	// A registration has commitments but no decision. A consumed decision and
	// its run are published in one replacement, never in separate writes.
	image.Decision = simulationDecision{Installation: f.decision.Installation, Epoch: f.decision.Epoch,
		Registration: f.decision.Registration, PlanDigest: f.decision.PlanDigest}
	if generation >= simConsumed {
		image.Decision = f.decision
		image.Phase = "consumed"
		image.Run = "test.simulation-run-1"
	}
	if generation == simCompleted {
		image.Phase = "completed"
		image.Result = "SIMULATED: no source executed"
	}
	return simulationBytes(image)
}

var errSimulationRefused = errors.New("simulation fixture refused")

func (f simulationFixture) open(raw []byte, expected int) error {
	if expected != f.generation || expected < simRegistered || expected > simCompleted || !bytes.Equal(raw, f.image(expected)) {
		return errSimulationRefused
	}
	return nil
}

// This table models hypothetical trust and capacity. A true fact stands for hypothetical
// evidence, never observation of this machine. No return value is a permit.
type simulationFacts struct {
	store                                 internalAlphaStoreFacts
	reserve                               uint64
	identity, bootstrap, peer             bool
	owner, verified, broker               bool
	present, attemptsDisabled, noLauncher bool
}

func (f simulationFixture) syntheticReadyFacts() simulationFacts {
	return simulationFacts{
		reserve: uint64(len(f.image(simCompleted)) - len(f.image(simConsumed))),
		store: internalAlphaStoreFacts{known: true, activeStoreBytes: uint64(len(f.image(simRegistered))), startupVerificationObserved: true, durableCommitP95Observed: true,
			startupVerification: 2 * time.Second, durableCommitP95: 250 * time.Millisecond},
		identity: true, bootstrap: true, peer: true,
		owner: true, verified: true, broker: true, present: true, attemptsDisabled: true, noLauncher: true,
	}
}

// Capacity limits can block new work without preventing recovery. A loss
// of trust fences both transitions, even with a byte-perfect checkpoint.
func (v simulationFacts) trusted() bool {
	return v.identity && v.bootstrap && v.peer && v.owner && v.verified && v.attemptsDisabled && v.noLauncher
}

func (f *simulationFixture) consume(raw, decision []byte, now uint64, facts simulationFacts) ([]byte, error) {
	if f.open(raw, simRegistered) != nil || !bytes.Equal(decision, simulationBytes(f.decision)) ||
		now >= f.decision.Expires || facts.store.startupVerification < 0 || facts.store.durableCommitP95 < 0 ||
		facts.store.activeStoreBytes != uint64(len(raw)) ||
		!facts.trusted() || !facts.broker || !facts.present {
		return nil, errSimulationRefused
	}
	candidate := f.image(simConsumed)
	size := uint64(len(candidate))
	// Compare the modeled resulting image plus all outstanding growth. Avoid
	// arithmetic wrap even on a nonsensical reserve from a broken measurement.
	if size >= InternalAlphaMaxActiveStoreBytes || facts.reserve >= InternalAlphaMaxActiveStoreBytes-size ||
		size+facts.reserve < uint64(len(f.image(simCompleted))) ||
		!evaluateInternalAlphaFixedStoreFacts(facts.store).Allowed {
		return nil, errSimulationRefused
	}
	f.generation = simConsumed
	return candidate, nil
}

func (f *simulationFixture) finish(raw []byte, facts simulationFacts) ([]byte, error) {
	if !facts.trusted() || f.open(raw, simConsumed) != nil {
		return nil, errSimulationRefused
	}
	f.generation = simCompleted
	return f.image(simCompleted), nil
}

func TestSimulationSeparation(t *testing.T) {
	f := newSimulationFixture(t)
	before := f.image(simRegistered)
	decision := simulationBytes(f.decision)
	facts := f.syntheticReadyFacts()
	for name, change := range map[string]func(*simulationDecision){
		"object":       func(d *simulationDecision) { d.Object = approvalattempt.ApprovalGrantObjectType },
		"purpose":      func(d *simulationDecision) { d.Purpose = approvalattempt.ApprovalGrantPurpose },
		"audience":     func(d *simulationDecision) { d.Audience = approvalattempt.ApprovalGrantAudience },
		"key":          func(d *simulationDecision) { d.KeyDomain = "execution" },
		"installation": func(d *simulationDecision) { d.Installation = "execution" },
		"epoch":        func(d *simulationDecision) { d.Epoch = "test.simulation-epoch-2" },
		"registration": func(d *simulationDecision) { d.Registration = "other" },
		"plan":         func(d *simulationDecision) { d.PlanDigest = "other" },
		"nonce":        func(d *simulationDecision) { d.Nonce = "reused" },
		"expiry":       func(d *simulationDecision) { d.Expires++ },
	} {
		t.Run(name, func(t *testing.T) {
			d := f.decision
			change(&d)
			if out, err := f.consume(before, simulationBytes(d), 100, facts); err == nil || out != nil {
				t.Fatal("mixed domain accepted")
			}
		})
	}
	// Exercise the existing execution verifier with a positive control and
	// crossed bytes. No new signer and no changes to the execution audience.
	ctx := t.Context()
	store := newCustodyStore(t)
	a, execution := custodyVerifier(t, store)
	if _, err := a.verifier.VerifyCandidate(ctx, execution); err != nil {
		t.Fatal(err)
	}
	if grant, err := a.verifier.VerifyCandidate(ctx, decision); err == nil || grant != nil {
		t.Fatal("execution accepted simulation")
	}
	for _, wrong := range [][]byte{execution, nil, append(bytes.Clone(decision), ' '), before} {
		if out, err := f.consume(before, wrong, 100, facts); err == nil || out != nil {
			t.Fatal("unexpected decision")
		}
	}
	if out, err := f.consume(before, decision, 200, facts); err == nil || out != nil {
		t.Fatal("expired")
	}
}

func TestSimulationRecovery(t *testing.T) {
	f := newSimulationFixture(t)
	decision := simulationBytes(f.decision)
	before := f.image(simRegistered)
	consumed, err := f.consume(before, decision, 199, f.syntheticReadyFacts())
	if err != nil {
		t.Fatal(err)
	}
	if f.open(consumed, simConsumed) != nil {
		t.Fatal("lost committed response")
	}
	for _, raw := range [][]byte{nil, before, consumed[:len(consumed)-1], f.image(simCompleted)} {
		if f.open(raw, simConsumed) == nil {
			t.Fatal("stale, missing or mixed state accepted")
		}
	}
	// Restore from a separate byte copy. Recovery never consumes another grant.
	var committed simulationImage
	if err := json.Unmarshal(consumed, &committed); err != nil {
		t.Fatal(err)
	}
	if committed.Generation != 2 || committed.Phase != "consumed" || committed.Run != "test.simulation-run-1" ||
		committed.Decision != f.decision || committed.Decision.Nonce != "test.nonce-1" || committed.Result != "" {
		t.Fatal("missing or mismatched consumption record")
	}
	corrupt := committed
	corrupt.Payload.Input = bytes.Clone(committed.Payload.Input)
	corrupt.Payload.Input[0] ^= 1
	if out, err := f.finish(simulationBytes(corrupt), f.syntheticReadyFacts()); err == nil || out != nil {
		t.Fatal("corrupt recovery")
	}
	restored := bytes.Clone(consumed)
	if out, err := f.consume(restored, decision, 199, f.syntheticReadyFacts()); err == nil || out != nil {
		t.Fatal("double consumption")
	}
	if f.open(restored, simConsumed) != nil {
		t.Fatal("committed recovery refused")
	}
	if out, err := f.consume(before, decision, 199, f.syntheticReadyFacts()); err == nil || out != nil {
		t.Fatal("old registration reused")
	}
	// Admission has stopped and fresh consent is unavailable. Only finish
	// the already committed simulation, with all trust checks still intact.
	recovery := f.syntheticReadyFacts()
	recovery.store.cumulativeAttempts = 128
	recovery.store.activeStoreBytes = uint64(len(restored))
	recovery.present = false
	recovery.broker = false
	for name, change := range simulationTrustFailures() {
		t.Run(name, func(t *testing.T) {
			bad := recovery
			change(&bad)
			if out, err := f.finish(restored, bad); err == nil || out != nil || f.generation != simConsumed {
				t.Fatal("untrusted recovery")
			}
		})
	}
	completed, err := f.finish(restored, recovery)
	if err != nil {
		t.Fatal(err)
	}
	var final simulationImage
	if err := json.Unmarshal(completed, &final); err != nil {
		t.Fatal(err)
	}
	if final.Generation != 3 || final.Phase != "completed" || final.Run != committed.Run ||
		final.Decision != committed.Decision || final.Result != "SIMULATED: no source executed" ||
		!bytes.Equal(final.Plan, f.plan) || !bytes.Equal(final.Payload.Input, committed.Payload.Input) {
		t.Fatal("completion lost the simulation binding or result")
	}
	if out, err := f.finish(restored, recovery); err == nil || out != nil {
		t.Fatal("repeat completion")
	}
	if f.open(completed, simCompleted) != nil {
		t.Fatal("completion")
	}
	if out, err := f.consume(completed, decision, 199, f.syntheticReadyFacts()); err == nil || out != nil {
		t.Fatal("completed replay")
	}
	// Neither private M8 state nor V1 execution state is a simulation store.
	workflow := newFixtureStore(t, true)
	legacy := newLifecycleTransactionHarness(t, 1)
	fresh := newSimulationFixture(t)
	if fresh.open(readBytes(t, legacy.path), simRegistered) == nil {
		t.Fatal("imported V1")
	}
	if fresh.open(readBytes(t, workflow.path), simRegistered) == nil {
		t.Fatal("imported M8")
	}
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
	const name = "state.json"
	path := filepath.Join(dir, name)
	if err = root.WriteFile(name, completed, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = readImage(path, true); err == nil {
		t.Fatal("M8 accepted simulation")
	}
	if _, err = OpenFixedFileStoreV1(path); err == nil {
		t.Fatal("V1 accepted simulation")
	}
	if f.open(readBytes(t, path), simCompleted) != nil {
		t.Fatal("reader modified foreign state")
	}
}

func simulationTrustFailures() map[string]func(*simulationFacts) {
	return map[string]func(*simulationFacts){
		"identity":         func(v *simulationFacts) { v.identity = false },
		"bootstrap":        func(v *simulationFacts) { v.bootstrap = false },
		"peer":             func(v *simulationFacts) { v.peer = false },
		"unverified":       func(v *simulationFacts) { v.verified = false },
		"owner":            func(v *simulationFacts) { v.owner = false },
		"attempts-enabled": func(v *simulationFacts) { v.attemptsDisabled = false },
		"launcher":         func(v *simulationFacts) { v.noLauncher = false },
	}
}

func TestSimulationAdmission(t *testing.T) {
	f := newSimulationFixture(t)
	facts := f.syntheticReadyFacts()
	facts.store.cumulativeAttempts = 127
	facts.store.archiveSegments = 15
	facts.store.activeStoreBytes = uint64(len(f.image(simRegistered)))
	facts.reserve = InternalAlphaMaxActiveStoreBytes - uint64(len(f.image(simConsumed))) - 1
	consume := func(input simulationFacts) ([]byte, error) {
		copyFixture := f
		return copyFixture.consume(f.image(simRegistered), simulationBytes(f.decision), 199, input)
	}
	if out, err := consume(facts); err != nil || out == nil {
		t.Fatal("last eligible boundary refused")
	}
	failures := simulationTrustFailures()
	for name, change := range map[string]func(*simulationFacts){
		"unknown":         func(v *simulationFacts) { v.store.known = false },
		"broker":          func(v *simulationFacts) { v.broker = false },
		"presence":        func(v *simulationFacts) { v.present = false },
		"attempts":        func(v *simulationFacts) { v.store.cumulativeAttempts++ },
		"segments":        func(v *simulationFacts) { v.store.archiveSegments++ },
		"active":          func(v *simulationFacts) { v.store.activeStoreBytes = InternalAlphaMaxActiveStoreBytes },
		"candidate":       func(v *simulationFacts) { v.reserve++ },
		"no-reserve":      func(v *simulationFacts) { v.reserve = 0 },
		"overflow":        func(v *simulationFacts) { v.reserve = ^uint64(0) },
		"negative":        func(v *simulationFacts) { v.store.startupVerification = -1 },
		"startup":         func(v *simulationFacts) { v.store.startupVerification++ },
		"p95":             func(v *simulationFacts) { v.store.durableCommitP95++ },
		"missing-startup": func(v *simulationFacts) { v.store.startupVerificationObserved = false },
		"missing-p95":     func(v *simulationFacts) { v.store.durableCommitP95Observed = false },
	} {
		failures[name] = change
	}
	for name, change := range failures {
		t.Run(name, func(t *testing.T) {
			bad := facts
			change(&bad)
			if out, err := consume(bad); err == nil || out != nil {
				t.Fatal("admitted")
			}
		})
	}
}
