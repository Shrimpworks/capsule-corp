package registrationstate

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

var capacityCampaign = flag.Bool("capacity-campaign", false, "run disposable v2 capacity measurements")

func TestOfflineCapacityCampaign(t *testing.T) {
	if !*capacityCampaign {
		t.Skip("opt in with -args -capacity-campaign")
	}
	// Empirical minimum positive increment, not a claim about timer accuracy.
	tick := time.Second
	prev := time.Now()
	for range 10000 {
		now := time.Now()
		delta := now.Sub(prev)
		if delta < 0 {
			t.Fatal("clock reversal")
		}
		if delta > 0 && delta < tick {
			tick = delta
		}
		prev = now
	}
	if tick == time.Second {
		t.Fatal("no clock observation")
	}
	t.Logf("ENGINEERING ESTIMATES tick_ns=%d", tick)
	for _, c := range []struct {
		name                     string
		attempts, segments, size int
	}{
		{"small", 1, 0, 16}, {"maximum", 1, 0, 262144}, {"hot127", 127, 0, 16}, {"hot128", 128, 0, 16},
		{"segments15", 17, 15, 16}, {"segments16", 17, 16, 16}, {"mixed128", 128, 1, 16}, {"orphan", 2, 0, 16}, {"interrupted", 2, 1, 16},
		{"last", 1, 0, 16}, {"equal", 1, 0, 16}, {"over", 1, 0, 16}, {"missing", 0, 0, 0},
	} {
		for repeat := 1; repeat <= 3; repeat++ {
			name := fmt.Sprintf("%s-%d", c.name, repeat)
			var dir string
			t.Run(name, func(t *testing.T) {
				if c.attempts == 0 {
					dir = t.TempDir()
					path := filepath.Join(dir, "absent")
					owner := archiveOwnerForTest(t)
					if _, err := OpenStoreRoot(path); err == nil {
						t.Fatal("missing root accepted")
					}
					if _, err := OpenFixedFileStoreV2WithOwner(t.Context(), path, owner, FixedFileStoreV1Options{}); err == nil {
						t.Fatal("missing store accepted")
					}
					if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
						t.Fatalf("missing open changed directory: %v %v", entries, err)
					}
					return
				}
				path, store, owner, _ := newEligibleGrowthStoreV2(t, c.attempts)
				dir = filepath.Dir(path)
				if c.name == "orphan" || c.name == "interrupted" {
					fault := FaultArchiveAfterActivation
					if c.name == "orphan" {
						fault = FaultArchiveAfterSegmentPublish
					}
					_, e := store.ActivateArchive(t.Context(), owner, mustPreparedArchive(t, store, owner), archiveFaultStub{point: fault})
					if !errors.Is(e, ErrArchiveOutcomeIndeterminate) {
						t.Fatalf("expected indeterminate publication: %v", e)
					}
					if c.name == "orphan" {
						before := inventoryDigest(t, path)
						root, err := OpenStoreRoot(path)
						if err != nil {
							t.Fatal(err)
						}
						if _, r, err := VerifyInternalAlphaFixedStoreStartup(t.Context(), root, owner); !errors.Is(err, ErrInternalAlphaAttemptRefused) || r.StopReason != InternalAlphaStoreStopUnknownState || inventoryDigest(t, path) != before {
							t.Fatalf("orphan: %+v %v", r, err)
						}
						return
					}
				} else {
					for range c.segments {
						store = activateNextArchiveSegment(t, store, owner)
					}
				}
				target := map[string]int{"last": 8388607, "equal": 8388608, "over": 8388609}[c.name]
				measureCapacityRoot(t, path, owner, c.attempts, c.segments, c.size, target)
			})
			if dir != "" {
				if _, err := os.Lstat(dir); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("%s cleanup: %v", name, err)
				}
				t.Logf("%s cleaned", name)
			}
		}
	}
}

func measureCapacityRoot(t *testing.T, path string, owner *archiveOwnerStub, attempts, segments, size, target int) {
	t.Helper()
	// Pending test inputs only. V2 does not encode these as custody records.
	var pending int64
	for name, data := range map[string][]byte{
		"main.mjs":   append([]byte("//"), bytes.Repeat([]byte("m"), size-2)...),
		"input.json": append(append([]byte{'"'}, bytes.Repeat([]byte("x"), size-2)...), '"'),
	} {
		p := filepath.Join(filepath.Dir(path), name)
		if err := os.WriteFile(p, data, 0600); err != nil {
			t.Fatal(err)
		}
		info, err := os.Stat(p)
		if err != nil || info.Size() != int64(size) {
			t.Fatalf("pending %s: %v", name, err)
		}
		pending += info.Size()
	}
	if target != 0 {
		// Physical stand-ins, never published or interpreted as a real journal.
		active := mustReadFile(t, path)
		room := target - 2*len(active) - int(pending) - 2*512
		if room <= 0 {
			t.Fatal("fixture too large")
		}
		for name, data := range map[string][]byte{"candidate.tmp": active, "timing.reserve": make([]byte, 1024), "growth.reserve": make([]byte, room)} {
			if err := os.WriteFile(filepath.Join(filepath.Dir(path), name), data, 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
	before := inventoryDigest(t, path)
	for _, phase := range []string{"first", "warm"} {
		root, err := OpenStoreRoot(path)
		if err != nil {
			t.Fatal(err)
		}
		start, r, err := VerifyInternalAlphaFixedStoreStartup(t.Context(), root, owner)
		startupTrip := errors.Is(err, ErrInternalAlphaAttemptRefused) && r.StopReason == InternalAlphaStoreStopStartupVerification
		if err != nil && !startupTrip {
			t.Fatal(err)
		}
		primary := len(mustReadFile(t, path))
		if r.CumulativeAttempts != uint64(attempts) || r.ArchiveSegments != uint16(segments) || r.ActiveStoreBytes != uint64(primary) || r.StartupVerification <= 0 {
			t.Fatalf("unexpected verification: %+v", r)
		}
		switch {
		case attempts == 128 && r.StopReason != InternalAlphaStoreStopCumulativeAttempts,
			segments == 16 && r.StopReason != InternalAlphaStoreStopArchiveSegments:
			t.Fatalf("missed stop: %+v", r)
		}
		if target != 0 {
			checkStagedPeak(t, path, primary, pending, target)
		}
		t.Logf("ENGINEERING ESTIMATES %s attempts=%d refs=%d primary=%d pending=%d startup_ns=%d stop=%s", phase, attempts, segments, primary, pending, r.StartupVerification, r.StopReason)
		// Repeat full verification with missing commit history. Never supply a p95.
		if err == nil {
			refusal, e := CheckInternalAlphaFixedStoreAttemptAdmission(t.Context(), root, owner, start, InternalAlphaDurableCommitP95{})
			if !errors.Is(e, ErrInternalAlphaAttemptRefused) || refusal.Allowed || refusal.StopReason != InternalAlphaStoreStopUnknownState {
				t.Fatalf("missing history: %+v %v", refusal, e)
			}
		}
	}
	owner.mu.Lock()
	owner.held = false
	owner.mu.Unlock()
	root, err := OpenStoreRoot(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, r, e := VerifyInternalAlphaFixedStoreStartup(t.Context(), root, owner); !errors.Is(e, ErrInternalAlphaAttemptRefused) || r.Allowed {
		t.Fatalf("lost owner: %+v %v", r, e)
	}
	if before != inventoryDigest(t, path) {
		t.Fatal("verification or refusal changed store")
	}
}

// Check the byte comparator in isolation. The growth allocation is synthetic,
// so even a fitting fixture cannot establish an actual admission bound.
func checkStagedPeak(t *testing.T, path string, primary int, pending int64, target int) {
	t.Helper()
	size := func(name string) uint64 {
		info, err := os.Stat(filepath.Join(filepath.Dir(path), name))
		if err != nil {
			t.Fatal(err)
		}
		return uint64(info.Size())
	}
	peak := capacityPeak{complete: true, primary: uint64(primary), pending: uint64(pending),
		candidate: size("candidate.tmp"), ledger: size("timing.reserve"), temporary: size("growth.reserve")}
	total, ok := peak.total()
	if !ok || total != uint64(target) {
		t.Fatalf("peak=%d want %d", total, target)
	}
	h := injectedGenesis()
	f := allowedInternalAlphaFacts()
	f.startupVerification = time.Millisecond
	want := InternalAlphaStoreStopReason("")
	if target >= 8388608 {
		want = InternalAlphaStoreStopActiveStoreBytes
	}
	if got := h.compare(f, peak); got != want {
		t.Fatalf("projected %d: %s", total, got)
	}
	t.Logf("ENGINEERING ESTIMATES staged=%d injected comparator stop=%s", total, want)
}
