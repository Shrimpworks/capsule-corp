package authorityplane

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os/exec"
	"testing"

	v0 "capsule.local/capsule/internal/protocol/v0candidate"
	"github.com/fxamacker/cbor/v2"
)

// Standalone Go tests do not require a TypeScript build. The root test:built
// command and pnpm preview explicitly enable the cross-language test.
var offlinePreview = flag.Bool("offline-preview", false, "exercise compiled planner on public cases")

type plannerResult struct {
	Plan, Manifest, Source, InlineDigest []byte
	Refusal                              string
}

type previewCore struct {
	afterCommit func()
	adapter     *passiveProductAdapterHarness
	supervisor  SupervisorContext
	roles       v0.ExecutionPlanRoleBindings
	calls       int
	mutate      func(*plannerResult)
}

func (c *previewCore) SubmitMainMJSV0(ctx context.Context, raw []byte) (v0.RegistrationID, error) {
	var zero v0.RegistrationID
	c.calls++
	// Static test helper. No proposal field selects the command, path or arguments.
	cmd := exec.CommandContext(ctx, "node", "../../../scripts/offline-preview-planner.mjs")
	cmd.Stdin = bytes.NewReader(raw)
	data, err := cmd.Output()
	if err != nil {
		return zero, fmt.Errorf("fixture planner: %w", err)
	}
	var output plannerResult
	if err = json.Unmarshal(data, &output); err != nil {
		return zero, err
	}
	if output.Refusal != "" {
		return zero, fmt.Errorf("planner refused at %s", output.Refusal)
	}
	manifest, err := v0.DecodeSourceManifest(output.Manifest, v0.SourceManifestMediaType, output.Source)
	if err != nil {
		return zero, err
	}
	roles := c.roles
	roles.SourceManifestDigest = manifest.Digest()
	roles.InlineInputDigest, err = v0.NewInlineInputDigest(output.InlineDigest)
	if err != nil {
		return zero, err
	}
	bindings, err := EncodeRoleBindingsV0(roles)
	if err != nil {
		return zero, err
	}
	if c.mutate != nil {
		c.mutate(&output)
	}
	s := c.supervisor
	request, err := NewPassiveRegisterPlanV0Request(0, PassiveRequestID{2}, s.InstallationID, s.EpochSequence, s.EpochDigest, output.Plan, bindings, output.Manifest, output.Source)
	if err != nil {
		return zero, err
	}
	reply, err := c.adapter.registerPlanV0(ctx, PassiveConnectionID{byte(c.calls)}, ExpectedRegisterPlanV0MethodRecord(), request)
	if err != nil {
		return zero, err
	}
	if reply.RequestID != request.RequestID {
		return zero, errors.New("registration correlation mismatch")
	}
	plan, err := v0.DecodeExecutionPlan(output.Plan, roles)
	if err != nil {
		return zero, err
	}
	id, err := returnedLocator(reply.PlanRegistrationBytes(), plan.Digest(), s)
	if err == nil && c.afterCommit != nil {
		c.afterCommit()
	}
	return id, err
}

// Extract the untrusted locator from key 3, then require the canonical decoder
// to verify the whole returned record against the submitted plan and context.
func returnedLocator(raw []byte, digest v0.ExecutionPlanDigest, s SupervisorContext) (v0.RegistrationID, error) {
	var zero v0.RegistrationID
	if err := v0.PredecodePlanRegistrationCBOR(raw); err != nil {
		return zero, err
	}
	var fields struct {
		ID []byte `cbor:"3,keyasint"`
	}
	if err := cbor.Unmarshal(raw, &fields); err != nil {
		return zero, err
	}
	id, err := v0.NewRegistrationID(fields.ID)
	if err != nil {
		return zero, err
	}
	registration, err := v0.DecodePlanRegistration(raw, v0.PlanRegistrationRoleBindings{
		RegistrationID: id, PlanDigest: digest, InstallationID: s.InstallationID, EpochDigest: s.EpochDigest, SupervisorID: s.SupervisorID,
	})
	if err != nil {
		return zero, err
	}
	if registration.View().EpochSequence != s.EpochSequence {
		return zero, errors.New("registration epoch mismatch")
	}
	return registration.View().RegistrationID, nil
}

type previewIDs byte

func (n *previewIDs) NewRegistrationID(context.Context) (v0.RegistrationID, error) {
	*n++
	return v0.RegistrationID{byte(*n)}, nil
}

type previewRoles []v0.ExecutionPlanRoleBindings

func (allowed previewRoles) ResolvePlanRoles(_ context.Context, got v0.ExecutionPlanRoleBindings) (v0.ExecutionPlanRoleBindings, error) {
	for _, role := range allowed {
		if EqualRoleBindings(got, role) {
			return role, nil
		}
	}
	return v0.ExecutionPlanRoleBindings{}, errors.New("unrecognized fixture roles")
}

type previewFlow struct {
	next                byte
	core                *previewCore
	store               *FixedStore
	ordinary, alternate []byte
	expected            previewRoles
}

func newPreviewFlow(t *testing.T) *previewFlow {
	return previewFlowWithIDs(t, new(previewIDs))
}

func previewFlowWithIDs(t *testing.T, ids IdentifierSource) *previewFlow {
	t.Helper()
	if !*offlinePreview {
		t.Skip("pnpm preview builds the TypeScript planner first")
	}
	raw := readFixture(t, "job-proposal/ordinary.json")
	alternate := bytes.Replace(raw, []byte("return value;"), []byte("return 1 < 2;"), 1)
	roles := ordinaryBindings(t)
	alternate = bytes.Replace(alternate, []byte("rocket:"), []byte("planet:"), 1)
	second := roles
	canonical := readFixture(t, "canonical-inline-input/ordinary.json")
	second.InlineInputDigest = sha256.Sum256(bytes.Replace(canonical, []byte("rocket:"), []byte("planet:"), 1))
	if second.InlineInputDigest == roles.InlineInputDigest {
		t.Fatal("expected distinct canonical inputs")
	}
	source, err := v0.NewMJSMainSource([]byte("export default function (value) { return 1 < 2; }\n"))
	if err != nil {
		t.Fatal(err)
	}
	wire, err := v0.EncodeSourceManifest(source)
	if err != nil {
		t.Fatal(err)
	}
	manifest, err := v0.DecodeSourceManifest(wire, v0.SourceManifestMediaType, source.AuthoritativeBytes())
	if err != nil {
		t.Fatal(err)
	}
	second.SourceManifestDigest = manifest.Digest()
	allowed := previewRoles{roles, second}
	store := &FixedStore{}
	s := passiveProductSupervisor()
	facade, err := NewFacade(store, allowed, ids, s)
	if err != nil {
		t.Fatal(err)
	}
	boundary, err := newPassiveIPCBoundary(facade, s)
	if err != nil {
		t.Fatal(err)
	}
	core := &previewCore{supervisor: s, roles: roles}
	core.adapter, err = newPassiveProductAdapterHarness(core, boundary)
	if err != nil {
		t.Fatal(err)
	}
	return &previewFlow{core: core, store: store, ordinary: raw, alternate: alternate, expected: allowed}
}

func (f *previewFlow) submit(ctx context.Context, raw []byte) (PassiveSubmitMainMJSV0Reply, error) {
	s := f.core.supervisor
	request, err := NewPassiveSubmitMainMJSV0Request(0, PassiveRequestID{1}, s.InstallationID, s.EpochSequence, s.EpochDigest, raw)
	if err != nil {
		return PassiveSubmitMainMJSV0Reply{}, err
	}
	f.next++
	return f.core.adapter.submitMainMJSV0(ctx, PassiveConnectionID{f.next}, ExpectedSubmitMainMJSV0MethodRecord(), request)
}

func (f *previewFlow) fetch(t *testing.T, id v0.RegistrationID) PassiveGetRegisteredPlanV0Reply {
	t.Helper()
	s := f.core.supervisor
	request := PassiveGetRegisteredPlanV0Request{RequestID: PassiveRequestID{3}, InstallationID: s.InstallationID, EpochSequence: s.EpochSequence, EpochDigest: s.EpochDigest, RegistrationID: id}
	f.next++
	reply, err := f.core.adapter.getRegisteredPlanV0(t.Context(), PassiveConnectionID{f.next}, ExpectedGetRegisteredPlanV0MethodRecord(), request)
	if err != nil || reply.RequestID != request.RequestID {
		t.Fatalf("fetch failed: %v", err)
	}
	return reply
}

// PreviewRecord exposes only a test fetch to the external Broker test.
type PreviewRecord struct {
	ID v0.RegistrationID
	PassiveGetRegisteredPlanV0Reply
}

// ResolvedRoleBindingBytes adapts the passive reply to the Broker interface.
func (r PreviewRecord) ResolvedRoleBindingBytes() []byte { return r.RoleBindingBytes() }

// PreviewRecords drives the private adapter without changing product visibility.
func PreviewRecords(t *testing.T) (SupervisorContext, []PreviewRecord) {
	t.Helper()
	return previewRecords(t, newPreviewFlow(t))
}

type walkthroughIDs byte

func (n *walkthroughIDs) NewRegistrationID(context.Context) (v0.RegistrationID, error) {
	var id v0.RegistrationID
	for i := range id {
		id[i] = byte(*n)
	}
	*n++
	return id, nil
}

// WalkthroughRecords uses the public envelope's fixed registration sequence.
func WalkthroughRecords(t *testing.T) (SupervisorContext, []PreviewRecord) {
	ids := walkthroughIDs(0x33)
	return previewRecords(t, previewFlowWithIDs(t, &ids))
}

func previewRecords(t *testing.T, f *previewFlow) (SupervisorContext, []PreviewRecord) {
	var records []PreviewRecord
	for i, raw := range [][]byte{f.ordinary, f.alternate} {
		reply, err := f.submit(t.Context(), raw)
		if err != nil {
			t.Fatal(err)
		}
		if reply.RequestID != (PassiveRequestID{1}) || reply.ApplicationDataBytes() != 16 {
			t.Fatal("unexpected submission response")
		}
		clear(raw)
		read := f.fetch(t, reply.RegistrationID)
		expected := f.expected[i]
		bindings, err := EncodeRoleBindingsV0(expected)
		if err != nil {
			t.Fatal(err)
		}
		// Both mutations preserve byte lengths. Only the pair of digests
		// changes in the ordinary plan known answer.
		plan := bytes.Replace(readFixture(t, "execution-plan/ordinary.cbor"), f.expected[0].SourceManifestDigest[:], expected.SourceManifestDigest[:], 1)
		plan = bytes.Replace(plan, f.expected[0].InlineInputDigest[:], expected.InlineInputDigest[:], 1)
		if !bytes.Equal(read.ExactPlanBytes(), plan) || !bytes.Equal(read.RoleBindingBytes(), bindings) {
			t.Fatal("cross-language plan or role mismatch")
		}
		clear(read.SourceBytes())
		again := f.fetch(t, reply.RegistrationID)
		if !bytes.Equal(read.PlanRegistrationBytes(), again.PlanRegistrationBytes()) ||
			!bytes.Equal(read.SourceBytes(), again.SourceBytes()) ||
			!bytes.Equal(read.SourceManifestBytes(), again.SourceManifestBytes()) ||
			!bytes.Equal(plan, again.ExactPlanBytes()) || !bytes.Equal(bindings, again.RoleBindingBytes()) {
			t.Fatal("readback changed")
		}
		records = append(records, PreviewRecord{reply.RegistrationID, again})
	}
	if f.store.count() != 2 || records[0].ID == records[1].ID {
		t.Fatal("distinct submissions did not register independently")
	}
	return f.core.supervisor, records
}
