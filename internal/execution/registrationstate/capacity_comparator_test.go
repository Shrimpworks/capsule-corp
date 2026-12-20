package registrationstate

import (
	"slices"
	"testing"
	"time"
)

// Synthetic, disjoint allocations at peak coexistence. A zero value cannot
// establish that recovery, custody and all future growth are bounded.
type capacityPeak struct {
	complete                                                  bool
	primary, candidate, pending, temporary, ledger, remaining uint64
}

func (p capacityPeak) total() (uint64, bool) {
	if !p.complete || p.primary == 0 || p.candidate == 0 {
		return 0, false
	}
	var total uint64
	for _, n := range []uint64{p.primary, p.candidate, p.pending, p.temporary, p.ledger, p.remaining} {
		if n > ^uint64(0)-total {
			return 0, false
		}
		total += n
	}
	return total, true
}

// Injected comparator records only. The expected session and publication
// count come from the test scenario, independently of the samples.
type injectedCommit struct {
	sequence, session int
	elapsed           time.Duration
	phase             string
}

type injectedHistory struct {
	expectedSessions []int
	samples          []injectedCommit
	trip             InternalAlphaStoreStopReason
}

func (h *injectedHistory) compare(f internalAlphaStoreFacts, peak capacityPeak) InternalAlphaStoreStopReason {
	const unknown = InternalAlphaStoreStopUnknownState
	total, ok := peak.total()
	if !ok || !f.known || !f.startupVerificationObserved || f.startupVerification <= 0 || len(h.samples) == 0 || len(h.samples) != len(h.expectedSessions) {
		return unknown
	}
	times := make([]time.Duration, len(h.samples))
	for i, s := range h.samples {
		if s.sequence != i+1 || s.session <= 0 || s.session != h.expectedSessions[i] || s.elapsed <= 0 || s.phase != "closed" {
			return unknown
		}
		times[i] = s.elapsed
	}
	if h.trip != "" {
		return h.trip
	}
	slices.Sort(times)
	rank := (95*len(times) + 99) / 100
	f.activeStoreBytes = total
	f.durableCommitP95Observed = true
	f.durableCommitP95 = times[rank-1]
	h.trip = evaluateInternalAlphaFixedStoreFacts(f).StopReason
	return h.trip
}

func injectedGenesis() injectedHistory {
	return injectedHistory{expectedSessions: []int{1}, samples: []injectedCommit{{1, 1, 250 * time.Millisecond, "closed"}}}
}

func TestCapacityInjectedRankAndReopen(t *testing.T) {
	f := allowedInternalAlphaFacts()
	f.startupVerification = 2 * time.Second
	f.cumulativeAttempts = 127
	f.archiveSegments = 15
	p := capacityPeak{complete: true, primary: 1, candidate: 1}
	h := injectedGenesis()
	h.samples[0].elapsed++ // genesis is the first slow publication
	for i := 2; i <= 20; i++ {
		session := 1
		if i > 10 {
			session = 2
		}
		h.expectedSessions = append(h.expectedSessions, session)
		h.samples = append(h.samples, injectedCommit{i, session, 250 * time.Millisecond, "closed"})
	}
	if got := h.compare(f, p); got != "" {
		t.Fatalf("rank 19 equality: %s", got)
	}
	h.samples[1].elapsed++
	if got := h.compare(f, p); got != InternalAlphaStoreStopDurableCommitP95 {
		t.Fatalf("two slow samples before reopen: %s", got)
	}
}

func TestCapacityInjectedRestart(t *testing.T) {
	for _, reason := range []InternalAlphaStoreStopReason{
		InternalAlphaStoreStopCumulativeAttempts, InternalAlphaStoreStopActiveStoreBytes, InternalAlphaStoreStopArchiveSegments, InternalAlphaStoreStopStartupVerification, InternalAlphaStoreStopDurableCommitP95,
	} {
		t.Run(string(reason), func(t *testing.T) {
			h := injectedGenesis()
			f := allowedInternalAlphaFacts()
			f.startupVerification = 2 * time.Second
			f.cumulativeAttempts = 127
			p := capacityPeak{complete: true, primary: 1, candidate: 1, temporary: 1, ledger: 512, pending: 1, remaining: 8388608 - 517}
			if got := h.compare(f, p); got != "" {
				t.Fatalf("last fitting: %s", got)
			}
			switch reason {
			case InternalAlphaStoreStopCumulativeAttempts:
				f.cumulativeAttempts++
			case InternalAlphaStoreStopActiveStoreBytes:
				p.ledger++
			case InternalAlphaStoreStopArchiveSegments:
				f.archiveSegments = 16
			case InternalAlphaStoreStopStartupVerification:
				f.startupVerification++
			case InternalAlphaStoreStopDurableCommitP95:
				h.samples[0].elapsed++
			}
			if got := h.compare(f, p); got != reason {
				t.Fatalf("got %s", got)
			}
			// Model loading the retained trip with a fresh, fast startup observation.
			reopened := h
			f.startupVerification = time.Millisecond
			if got := reopened.compare(f, p); got != reason {
				t.Fatalf("restart: %s", got)
			}
			reopened.samples = nil
			if got := reopened.compare(f, p); got != InternalAlphaStoreStopUnknownState {
				t.Fatal("trip masked uncertainty")
			}
		})
	}
}

func TestCapacityInjectedUncertainty(t *testing.T) {
	for _, fault := range []string{"intent", "publication", "sample-closure", "empty", "missing", "gap", "session", "clock", "startup", "unbounded", "overflow"} {
		t.Run(fault, func(t *testing.T) {
			h := injectedGenesis()
			p := capacityPeak{complete: true, primary: 1, candidate: 1}
			f := allowedInternalAlphaFacts()
			f.startupVerification = time.Second
			switch fault {
			case "empty":
				h = injectedHistory{}
			case "missing":
				h.samples = nil
			case "gap":
				h.samples[0].sequence++
			case "session":
				h.samples[0].session++
			case "clock":
				h.samples[0].elapsed = -1
			case "startup":
				f.startupVerification = -1
			case "unbounded":
				p.complete = false
			case "overflow":
				p.temporary = ^uint64(0)
			default:
				h.samples[0].phase = fault
			}
			if got := h.compare(f, p); got != InternalAlphaStoreStopUnknownState {
				t.Fatalf("got %s", got)
			}
		})
	}
}
