package registrationstate

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"capsule.local/capsule/internal/execution/authorityplane"
	v0 "capsule.local/capsule/internal/protocol/v0candidate"
)

// Field notation is local to the corpus. No native framing is modeled.
type inlineField struct{ Key, Value string }
type inlinePair struct {
	Request, Reply []inlineField
	Locator        string
}
type inlineVectors struct {
	Retry, Refusal []inlineField
	A, B           inlinePair
	Capacity       []struct {
		Name                         string
		Held, Count, Service, Charge int
		Busy, Accept                 bool
	}
	Cases []struct {
		Name, Side, Expected string
		Patch                []inlineField
	}
	Flows []struct {
		Name, Cancel                string
		Elapsed, Commits, Delivered int
		Lost, Retry                 bool
	}
}

func inlineData(b []byte) string { return "d:" + hex.EncodeToString(b) }
func inlineHeaders(reply bool) []inlineField {
	h := []inlineField{{"capsule.protocol-version", "u:0"}, {"capsule.method-version", "u:1"}, {"capsule.message-tag", "u:6"}, {"capsule.request-id", inlineData(bytes.Repeat([]byte{1}, 16))}}
	if reply {
		return append(h, inlineField{"capsule.status", "u:0"}, inlineField{"capsule.reason", "u:0"})
	}
	initial := ordinaryInitialState()
	return append(h, inlineField{"capsule.installation-id", inlineData(initial.InstallationID[:])}, inlineField{"capsule.epoch-sequence", "u:7"}, inlineField{"capsule.epoch-digest", inlineData(initial.EpochDigest[:])}, inlineField{"capsule.audience", "s:capsule.execution-supervisor.local.v0"}, inlineField{"capsule.purpose", "s:capsule.ipc.register-plan.v1"})
}

func inlinePatch(t *testing.T, in, patch []inlineField) []inlineField {
	out := slices.Clone(in)
	for _, p := range patch {
		i := slices.IndexFunc(out, func(f inlineField) bool { return f.Key == p.Key })
		switch p.Value {
		case "omit":
			out = slices.Delete(out, i, i+1)
		case "duplicate":
			out = append(out, out[i])
		default:
			if n, ok := strings.CutPrefix(p.Value, "zero:"); ok {
				size, err := strconv.Atoi(n)
				if err != nil || size < 0 || size > 262145 {
					t.Fatal("invalid synthetic size")
				}
				p.Value = inlineData(make([]byte, size))
			}
			if i < 0 {
				out = append(out, p)
			} else {
				out[i] = p
			}
		}
	}
	return out
}

func inlineBody(fields []inlineField, reply bool) map[string][]byte {
	bounds := map[string][2]int{"execution-plan": {1, 65536}, "role-bindings": {562, 562}, "source-manifest": {87, 95}, "source": {0, 262144}, "inline-input": {1, 262144}}
	limit := 590481
	if reply {
		bounds = map[string][2]int{"plan-registration": {1, 4096}}
		limit = 4096
	}
	headers := inlineHeaders(reply)
	if len(fields) != len(headers)+len(bounds) {
		return nil
	}
	values := map[string]string{}
	for _, f := range fields {
		if _, ok := values[f.Key]; ok {
			return nil
		}
		values[f.Key] = f.Value
	}
	for _, h := range headers {
		if values[h.Key] != h.Value {
			return nil
		}
	}
	for k, r := range bounds {
		v, ok := strings.CutPrefix(values["capsule."+k], "d:")
		n := len(v) / 2
		if !ok || len(v)%2 != 0 || n < r[0] || n > r[1] || n > limit {
			return nil
		}
		limit -= n
	}
	body := map[string][]byte{}
	for k := range bounds {
		b, err := hex.DecodeString(values["capsule."+k][2:])
		if err != nil {
			return nil
		}
		body[k] = b
	}
	return body
}

func inlineDecode(fields []inlineField) (custodyProposal, string) {
	m := inlineBody(fields, false)
	if m == nil {
		return custodyProposal{}, "header"
	}
	p := custodyProposal{Plan: m["execution-plan"], custodyPayload: custodyPayload{Manifest: m["source-manifest"], Source: m["source"], Input: m["inline-input"]}}
	// Fixed public context. Recompute both payload roles without trusting
	// caller labels or the M8 known-plan allowlist.
	roles := ordinaryPlanBindings()
	roles.SourceManifestDigest = sha256.Sum256(p.Manifest)
	roles.InlineInputDigest = sha256.Sum256(p.Input)
	nominal, err := authorityplane.DecodeRoleBindingsV0(m["role-bindings"])
	if err != nil || !reflect.DeepEqual(nominal, roles) || !utf8.Valid(p.Source) || p.validateAgainst(p.Plan, roles) != nil {
		return custodyProposal{}, "refuse"
	}
	plan, err := v0.DecodeExecutionPlan(p.Plan, roles)
	if err != nil {
		return custodyProposal{}, "refuse"
	}
	v := plan.View()
	if v.WallTimeMS > 10000 || v.OutputMaxJSONBytes > 65536 || v.EpochSequence != 7 || v.ExpiresAt <= 1785456000 {
		return custodyProposal{}, "refuse"
	}
	p.InlineDigest = roles.InlineInputDigest[:]
	return p, "accept"
}

func inlineReply(fields []inlineField, plan []byte, sequence byte) (string, string) {
	m := inlineBody(fields, true)
	if m == nil {
		return "", "header"
	}
	roles := ordinaryRegistrationBindings(0x32 + sequence)
	roles.PlanDigest = sha256.Sum256(plan)
	reg, err := v0.DecodePlanRegistration(m["plan-registration"], roles)
	if err != nil {
		return "", "refuse"
	}
	v := reg.View()
	if v.EpochSequence != 7 || v.ExpiresAt != 1785456300 || uint64(v.RegistrationSequence) != uint64(sequence) {
		return "", "refuse"
	}
	return inlineData(v.RegistrationID[:]), "accept"
}

func inlineEncode(t *testing.T, s *custodyStore, id v0.RegistrationID) inlinePair {
	image, err := s.load(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	i := findRegistration(image.State.Registrations, id)
	r, p := image.State.Registrations[i], image.Payloads[i]
	roles, err := authorityplane.EncodeRoleBindingsV0(r.PlanBindings)
	if err != nil {
		t.Fatal(err)
	}
	req := append(inlineHeaders(false), inlineField{"capsule.execution-plan", inlineData(r.Record.ExactPlanBytes)}, inlineField{"capsule.role-bindings", inlineData(roles)}, inlineField{"capsule.source-manifest", inlineData(p.Manifest)}, inlineField{"capsule.source", inlineData(p.Source)}, inlineField{"capsule.inline-input", inlineData(p.Input)})
	reply := append(inlineHeaders(true), inlineField{"capsule.plan-registration", inlineData(r.Record.WireRegistrationBytes)})
	return inlinePair{req, reply, inlineData(id[:])}
}

func TestInlineRegistrationV1(t *testing.T) {
	var corpus inlineVectors
	if err := json.Unmarshal(readBytes(t, "../../../schemas/conformance/inline-registration-v1/vectors.json"), &corpus); err != nil {
		t.Fatal(err)
	}
	for _, pair := range []inlinePair{corpus.A, corpus.B} {
		p, status := inlineDecode(pair.Request)
		if status != "accept" {
			t.Fatal(status)
		}
		locator, status := inlineReply(pair.Reply, p.Plan, 1)
		if locator != pair.Locator || status != "accept" {
			t.Fatal("invalid reply", status)
		}
		s := newCustodyStore(t)
		id, err := registerCustody(t, s, p)
		if err != nil {
			t.Fatal(err)
		}
		clear(p.Plan)
		clear(p.Source)
		clear(p.Input)
		clear(p.Manifest)
		got := inlineEncode(t, s, id)
		if !reflect.DeepEqual(got, pair) {
			t.Fatalf("stored bytes differ: request %v reply %v", slices.Equal(got.Request, pair.Request), got.Reply)
		}
		if _, err = s.review(t.Context(), id); err != nil {
			t.Fatal(err)
		}
	}
	base, _ := inlineDecode(corpus.A.Request)
	for _, c := range corpus.Cases {
		t.Run(c.Name, func(t *testing.T) {
			want := c.Expected
			if want == "shape" {
				want = "refuse"
			} // passed length checks, invalid embedded bytes
			if c.Side == "reply" {
				locator, status := inlineReply(inlinePatch(t, corpus.A.Reply, c.Patch), base.Plan, 1)
				if status != want || locator != "" {
					t.Fatalf("reply %s %s", status, locator)
				}
				return
			}
			s := newCustodyStore(t)
			p, status := inlineDecode(inlinePatch(t, corpus.A.Request, c.Patch))
			if status == "accept" {
				_, _ = registerCustody(t, s, p)
			}
			state, err := s.snapshot(t.Context())
			if status != want || err != nil || len(state.Registrations)+len(state.Approvals)+len(state.Attempts) != 0 || state.LastRegistrationSequence != 0 {
				t.Fatalf("got %s, want %s, state error %v", status, want, err)
			}
		})
	}
	for _, c := range corpus.Capacity {
		admitted := !c.Busy && c.Count < 8 && c.Service < 4 && c.Charge <= 2626696-c.Held
		if admitted != c.Accept {
			t.Fatal(c.Name)
		}
	}
	t.Run("publication faults", func(t *testing.T) { testCustodyPublication(t, base) })
	t.Run("retained substitution", func(t *testing.T) {
		s := newCustodyStore(t)
		for _, pair := range []inlinePair{corpus.A, corpus.B} {
			p, status := inlineDecode(pair.Request)
			if status != "accept" {
				t.Fatal(status)
			}
			if _, err := registerCustody(t, s, p); err != nil {
				t.Fatal(err)
			}
		}
		for name, swap := range map[string]func(*custodyImage){
			"input":    func(m *custodyImage) { m.Payloads[0].Input = m.Payloads[1].Input },
			"source":   func(m *custodyImage) { m.Payloads[0].Source = m.Payloads[1].Source },
			"manifest": func(m *custodyImage) { m.Payloads[0].Manifest = m.Payloads[1].Manifest },
			"plan": func(m *custodyImage) {
				m.State.Registrations[0].Record.ExactPlanBytes = m.State.Registrations[1].Record.ExactPlanBytes
			},
			"registration": func(m *custodyImage) {
				m.State.Registrations[0].Record.WireRegistrationBytes = m.State.Registrations[1].Record.WireRegistrationBytes
			},
			"payload": func(m *custodyImage) { m.Payloads[0] = m.Payloads[1] },
		} {
			m, err := s.load(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			swap(&m)
			if m.validate() == nil {
				t.Fatalf("accepted retained %s substitution", name)
			}
		}
	})
	refusal := inlineHeaders(true)
	refusal[4].Value = "u:8"
	refusal[5].Value = "u:12"
	if !slices.Equal(refusal, corpus.Refusal) || inlineBody(corpus.Refusal, true) != nil {
		t.Fatal("invalid capacity refusal")
	}
	for _, f := range corpus.Flows {
		t.Run(f.Name, func(t *testing.T) {
			s := newCustodyStore(t)
			var delivered []v0.RegistrationID
			for i := 0; i < 2; i++ {
				if (i == 1 && !f.Retry) || f.Cancel == "before" || f.Elapsed >= 5000 {
					break
				}
				p, status := inlineDecode(corpus.A.Request)
				if status != "accept" {
					t.Fatal(status)
				}
				id, err := registerCustody(t, s, p)
				if err != nil {
					t.Fatal(err)
				}
				if i == 1 {
					got := inlineEncode(t, s, id)
					if !slices.Equal(got.Reply, corpus.Retry) {
						t.Fatal("fresh registration mismatch")
					}
					if loc, status := inlineReply(corpus.Retry, p.Plan, 2); status != "accept" || loc != got.Locator {
						t.Fatal("retry reply")
					}
					if _, status := inlineReply(corpus.A.Reply, p.Plan, 2); status == "accept" {
						t.Fatal("wrong retained registration")
					}
				}
				if f.Cancel != "after" && (!f.Lost || i == 1) {
					delivered = append(delivered, id)
				}
			}
			state, err := s.snapshot(t.Context())
			if err != nil || len(state.Registrations) != f.Commits || len(delivered) != f.Delivered || len(state.Approvals)+len(state.Attempts) != 0 {
				t.Fatal("delivery or state mismatch", err)
			}
			if f.Retry && delivered[0] != repeated16[v0.RegistrationID](0x34) {
				t.Fatal("retry reused locator")
			}
		})
	}
}
