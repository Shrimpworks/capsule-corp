package registrationstate

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"capsule.local/capsule/internal/execution/approvalattempt"
	"capsule.local/capsule/internal/execution/authorityplane"
	"capsule.local/capsule/internal/execution/brokerapproval"
	transport "capsule.local/capsule/internal/protocol/typedguesttransportpassive"
	v0 "capsule.local/capsule/internal/protocol/v0candidate"
)

// One serial owner in t.TempDir. This private conformance envelope cannot
// be opened as an installed store or an authenticated IPC method.
const custodyVersion = "capsule.test.input-custody/v1"

type custodyPayload struct{ Manifest, Source, Input []byte }
type custodyEntry struct {
	ID v0.RegistrationID
	custodyPayload
}
type custodyImage struct {
	Version  string
	State    installationState
	Payloads []custodyEntry
	Workflow *workflowState `json:",omitempty"`
}

var errCustody = errors.New("offline custody mismatch")

// Independent known answers. No digest or policy from the planner can
// select an arbitrary third plan, even on reopen.
func fixtureRoles(plan []byte) (v0.ExecutionPlanRoleBindings, error) {
	roles := ordinaryPlanBindings()
	switch v0.ExecutionPlanDigest(sha256.Sum256(plan)) {
	case ordinaryRegistrationBindings(0x33).PlanDigest:
	case mustHex32WithoutTest[v0.ExecutionPlanDigest]("d9a54756c991b8abba2b1deb3b5322cc60a8a45da2851faadab5a3c514723171"):
		roles.SourceManifestDigest = mustHex32WithoutTest[v0.SourceManifestDigest]("de1f0e5f881103e01b67a941cd291bdaa530008d37a4a666b0f8a0af42ca6de9")
		roles.InlineInputDigest = mustHex32WithoutTest[v0.InlineInputDigest]("6b2e2b53937099a057349dfe6834a868aa5a84114b69c014a2457410b74c9c9c")
	default:
		return roles, errCustody
	}
	return roles, nil
}

func (p custodyPayload) validate(plan []byte) (v0.ExecutionPlanRoleBindings, error) {
	roles, err := fixtureRoles(plan)
	if err != nil {
		return roles, err
	}
	return roles, p.validateAgainst(plan, roles)
}

// validateAgainst has no locator, storage, grant or execution authority.
// The caller independently selects trusted role bindings.
func (p custodyPayload) validateAgainst(plan []byte, roles v0.ExecutionPlanRoleBindings) error {
	if len(p.Source) == 0 || len(p.Source) > 262144 || len(p.Input) == 0 || len(p.Input) > transport.PayloadMaximumBytes {
		return errCustody
	}
	decoded, err := v0.DecodeExecutionPlan(plan, roles)
	if err != nil {
		return err
	}
	view := decoded.View()
	if uint64(len(p.Source)) != uint64(view.SourceByteLength) || uint64(len(p.Input)) != uint64(view.InlineInputByteLength) ||
		transport.ValidateCanonicalJSON(p.Input) != nil || sha256.Sum256(p.Input) != view.InlineInputDigest {
		return errCustody
	}
	manifest, err := v0.DecodeSourceManifest(p.Manifest, v0.SourceManifestMediaType, p.Source)
	if err != nil || manifest.Digest() != view.SourceManifestDigest {
		return errCustody
	}
	return nil
}

func (image custodyImage) validate() error {
	s := image.State
	trusted := ordinaryInitialState()
	if image.Workflow != nil {
		if image.Version != workflowVersion || image.Workflow.validate(s) != nil {
			return errCustody
		}
	} else if image.Version != custodyVersion {
		return errCustody
	}
	if len(s.Registrations) > 2 || len(s.Registrations) != len(image.Payloads) ||
		s.InstallationID != trusted.InstallationID || s.SupervisorID != trusted.SupervisorID ||
		s.EpochSequence != trusted.EpochSequence || s.EpochDigest != trusted.EpochDigest ||
		s.TimeHighWaterUnixSeconds < trusted.TimeHighWaterUnixSeconds || validateTrustAdmission(&s) != nil {
		return errCustody
	}
	if err := validateState(s); err != nil {
		return err
	}
	// No pruning or migration. Every issued sequence is still present.
	if uint64(s.LastRegistrationSequence) != uint64(len(s.Registrations)) || validateV2RegistrationSetDigest(s) != nil {
		return errCustody
	}
	for i, r := range s.Registrations {
		p := image.Payloads[i]
		if p.ID != r.Index.RegistrationID || r.Index.EpochSequence != s.EpochSequence || r.Index.EpochDigest != s.EpochDigest ||
			r.Index.InstallationID != s.InstallationID || r.Index.SupervisorID != s.SupervisorID {
			return errCustody
		}
		if _, err := p.validate(r.Record.ExactPlanBytes); err != nil {
			return err
		}
	}
	return nil
}

type custodyStore struct {
	path     string
	workflow bool
	fenced   bool
	// Test faults apply to named commits, never to time advancement.
	abort, lose string
}

func newCustodyStore(t *testing.T) *custodyStore {
	t.Helper()
	return newFixtureStore(t, false)
}
func newFixtureStore(t *testing.T, workflow bool) *custodyStore {
	t.Helper()
	s := &custodyStore{path: filepath.Join(t.TempDir(), "custody.json"), workflow: workflow}
	genesis := custodyImage{Version: custodyVersion, State: installationState{
		InitialState: ordinaryInitialState(), RegistrationSetDigest: emptyRegistrationSetDigest(),
		ApprovalSetDigest: emptyApprovalSetDigest(), AttemptSetDigest: emptyAttemptSetDigest(),
	}}
	if workflow {
		genesis.Version = workflowVersion
		genesis.Workflow = &workflowState{Digest: lifecycleSetDigest(nil)}
	}
	if err := s.publish(genesis, "genesis"); err != nil {
		t.Fatal(err)
	}
	return s
}

func (s *custodyStore) load(ctx context.Context) (custodyImage, error) {
	if s.fenced {
		return custodyImage{}, ErrCommitOutcomeIndeterminate
	}
	if err := ctx.Err(); err != nil {
		return custodyImage{}, err
	}
	image, err := readImage(s.path, s.workflow)
	if err != nil {
		s.fenced = true
		return custodyImage{}, err
	}
	return image, nil
}

func readCustodyImage(path string) (custodyImage, error) {
	return readImage(path, false)
}
func readImage(path string, workflow bool) (custodyImage, error) {
	var empty custodyImage
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm() != 0600 || !custodySizeAllowed(info.Size()) {
		return empty, errCustody
	}
	f, err := os.Open(path) //nolint:gosec // fixed test-owned snapshot under t.TempDir
	if err != nil {
		return empty, err
	}
	opened, statErr := f.Stat()
	raw, readErr := io.ReadAll(io.LimitReader(f, int64(InternalAlphaMaxActiveStoreBytes)))
	closeErr := f.Close()
	if statErr != nil || !os.SameFile(info, opened) || readErr != nil || closeErr != nil || int64(len(raw)) != info.Size() {
		return empty, errCustody
	}
	var image custodyImage
	if decodeOneClosedJSON(raw, &image) != nil || (image.Workflow != nil) != workflow || image.validate() != nil {
		return empty, errCustody
	}
	exact, err := json.Marshal(image)
	if err != nil || !bytes.Equal(raw, exact) {
		return empty, errCustody
	}
	return image, nil
}

func custodySizeAllowed(size int64) bool {
	return size > 0 && size < int64(InternalAlphaMaxActiveStoreBytes)
}

func (s *custodyStore) publish(image custodyImage, kind string) error {
	if (image.Workflow != nil) != s.workflow {
		return errCustody
	}
	if err := image.validate(); err != nil {
		return err
	}
	raw, err := json.Marshal(image)
	if err != nil || !custodySizeAllowed(int64(len(raw))) || s.abort == kind {
		return errCustody
	}
	var fault error
	if s.lose == kind {
		fault = errCustody
	}
	// Reuse the raw byte writer only. This is not a V2 store.
	err = persistV2Mutation(s.path, raw, fault)
	if errors.Is(err, ErrCommitOutcomeIndeterminate) {
		s.fenced = true
	}
	return err
}

func (s *custodyStore) recoveryFenced() bool { return s.fenced }
func (s *custodyStore) snapshot(ctx context.Context) (installationState, error) {
	image, err := s.load(ctx)
	return image.State, err
}
func (s *custodyStore) persistTimeHighWater(ctx context.Context, now v0.UInt53) error {
	image, err := s.load(ctx)
	if err != nil || now <= image.State.TimeHighWaterUnixSeconds {
		return err
	}
	image.State.TimeHighWaterUnixSeconds = now
	return s.publish(image, "time")
}
func (s *custodyStore) change(ctx context.Context, kind string, fn func(*installationState) error) error {
	image, err := s.load(ctx)
	if err != nil {
		return err
	}
	if err = fn(&image.State); errors.Is(err, errNoStoreMutation) {
		return nil
	} else if err != nil {
		return err
	}
	return s.publish(image, kind)
}
func (s *custodyStore) commitApproval(ctx context.Context, fn func(*installationState) error) error {
	return s.change(ctx, "approval", fn)
}
func (s *custodyStore) commitAttempt(ctx context.Context, fn func(*installationState) error) error {
	return s.change(ctx, "attempt", fn)
}
func (s *custodyStore) update(context.Context, func(*installationState) error) error {
	return errCustody
}

// Only this per-call adapter can append a registration. The existing
// component allocates its ID and sequence inside the same transaction.
type custodyRegistration struct {
	*custodyStore
	payload custodyPayload
}

func (r custodyRegistration) update(ctx context.Context, fn func(*installationState) error) error {
	image, err := r.load(ctx)
	if err != nil {
		return err
	}
	if err = fn(&image.State); err != nil {
		return err
	}
	n := len(image.Payloads)
	if len(image.State.Registrations) != n+1 {
		return errCustody
	}
	id := image.State.Registrations[n].Index.RegistrationID
	image.Payloads = append(image.Payloads, custodyEntry{id, r.payload})
	return r.publish(image, "registration")
}

type custodyReadback struct{ plan, roles, registration, manifest, source []byte }

func (b custodyReadback) ExactPlanBytes() []byte           { return bytes.Clone(b.plan) }
func (b custodyReadback) ResolvedRoleBindingBytes() []byte { return bytes.Clone(b.roles) }
func (b custodyReadback) PlanRegistrationBytes() []byte    { return bytes.Clone(b.registration) }
func (b custodyReadback) SourceManifestBytes() []byte      { return bytes.Clone(b.manifest) }
func (b custodyReadback) SourceBytes() []byte              { return bytes.Clone(b.source) }

func (s *custodyStore) review(ctx context.Context, id v0.RegistrationID) (brokerapproval.Projection, error) {
	image, err := s.load(ctx)
	if err != nil {
		return brokerapproval.Projection{}, err
	}
	i := findRegistration(image.State.Registrations, id)
	if i < 0 {
		return brokerapproval.Projection{}, errCustody
	}
	r, p := image.State.Registrations[i], image.Payloads[i]
	roles, err := authorityplane.EncodeRoleBindingsV0(r.PlanBindings)
	if err != nil {
		return brokerapproval.Projection{}, err
	}
	b := custodyReadback{r.Record.ExactPlanBytes, roles, r.Record.WireRegistrationBytes, p.Manifest, p.Source}
	initial := ordinaryInitialState()
	trusted := brokerapproval.TrustedSupervisorContext{
		InstallationID: initial.InstallationID, EpochSequence: initial.EpochSequence,
		EpochDigest: initial.EpochDigest, SupervisorID: initial.SupervisorID,
	}
	return brokerapproval.BuildProjection(id, b, trusted, image.State.TimeHighWaterUnixSeconds)
}

// ResolveCreated and payload selection share exactly one decoded generation.
type custodyRead struct {
	*custodyStore
	image custodyImage
}

func (r *custodyRead) snapshot(ctx context.Context) (installationState, error) {
	image, err := r.load(ctx)
	r.image = image
	return image.State, err
}

func (a *custodyAttempts) selectBytes(ctx context.Context, id approvalattempt.AttemptID) (custodyPayload, error) {
	read := &custodyRead{custodyStore: a.store}
	resolver := *a.ApprovalAttemptComponent
	resolver.store = read
	created, err := resolver.ResolveCreated(ctx, id)
	if err != nil {
		return custodyPayload{}, err
	}
	image := read.image
	// Expiry gates new admissions, never recovery of a committed attempt.
	i := findRegistration(image.State.Registrations, created.Attempt.RegistrationID)
	if i < 0 || !recordsEqual(created.Registration, image.State.Registrations[i].Record) {
		return custodyPayload{}, errCustody
	}
	return image.Payloads[i].custodyPayload, nil
}

type custodyAttempts struct {
	*ApprovalAttemptComponent
	store *custodyStore
}
