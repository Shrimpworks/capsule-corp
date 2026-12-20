package hostrunnerprelude

import (
	"bytes"
	"encoding/hex"
	"sync"
	"testing"
	"time"

	"capsule.local/capsule/internal/execution/approvalattempt"
)

var nonce = approvalattempt.AttemptNonce{10}
var start = time.Unix(100, 0)
var end = start.Add(time.Second)

func fixture() (*ledger, custody) {
	var c custody
	c.installation[0] = 1
	c.epoch[0] = 2
	c.supervisor[0] = 3
	c.registration[0] = 4
	c.attempt[0] = 5
	c.profile[0] = 6
	c.child[0] = 7
	c.session[0] = 8
	c.issuerAuthenticated, c.ownChild, c.exclusive = true, true, true
	for i := range c.pipes {
		c.pipes[i][0] = byte(i + 1)
	}
	return &ledger{now: func() time.Time { return start }, random: bytes.NewReader(bytes.Repeat([]byte{9}, 16))}, c
}

func check(t *testing.T, got, want verdict) {
	t.Helper()
	if got != want {
		t.Fatalf("got %d want %d", got, want)
	}
}

func TestVectorAndReplay(t *testing.T) {
	l, c := fixture()
	f, v := l.issue(c, c, nonce, end)
	check(t, v, matched)
	const body = "01000000000000000000000000000000" +
		"0200000000000000000000000000000000000000000000000000000000000000" +
		"03000000000000000000000000000000" + "04000000000000000000000000000000" +
		"05000000000000000000000000000000" +
		"0600000000000000000000000000000000000000000000000000000000000000" +
		"0700000000000000000000000000000000000000000000000000000000000000" +
		"08000000000000000000000000000000" + "09090909090909090909090909090909"
	ch := child{expected: c}
	r, v := ch.answer(c, f[:])
	check(t, v, matched)
	if hex.EncodeToString(f[:]) != "43483032"+body || hex.EncodeToString(r[:]) != "52533032"+body {
		t.Fatal("vector drift")
	}
	_, v = ch.answer(c, f[:])
	check(t, v, spent)
	check(t, l.finish(c.attempt, c, r[:]), matched)
	check(t, l.finish(c.attempt, c, r[:]), spent)
}

func TestWrongFirstAndCustodyLoss(t *testing.T) {
	for i := range 11 {
		l, c := fixture()
		other := c
		switch i {
		case 6:
			other.child[0]++
		case 7:
			other.session[0]++
		case 8:
			other.exclusive = false
		case 9:
			other.issuerAuthenticated = false
		case 10:
			other.ownChild = false
		default:
			other.pipes[i][1]++
		}
		f, v := l.issue(c, other, nonce, end)
		check(t, v, custodyUnknown)
		if f != (frame{}) || l.random.(*bytes.Reader).Len() != 16 {
			t.Fatal("wrong peer received challenge")
		}
		_, v = l.issue(c, c, nonce, end)
		check(t, v, spent)
		l, c = fixture()
		f, v = l.issue(c, c, nonce, end)
		check(t, v, matched)
		ch := child{expected: c}
		reply, v := ch.answer(other, f[:])
		check(t, v, custodyUnknown)
		if reply != (frame{}) {
			t.Fatal("answered substituted issuer")
		}
		r := response(f)
		check(t, l.finish(c.attempt, other, r[:]), custodyUnknown)
		check(t, l.finish(c.attempt, c, r[:]), spent)
	}
}

func TestMutationAndCrossBinding(t *testing.T) {
	for i := range len(frame{}) + 2 {
		l, c := fixture()
		f, v := l.issue(c, c, nonce, end)
		check(t, v, matched)
		mutate := func(x frame) []byte {
			switch i {
			case len(x):
				return x[:len(x)-1]
			case len(x) + 1:
				return append(x[:], 0)
			}
			x[i] ^= 128
			return x[:]
		}
		ch := child{expected: c}
		r, v := ch.answer(c, mutate(f))
		// A changed random value is detectable only by its issuer.
		if i >= len(f)-16 && i < len(f) {
			check(t, v, matched)
			check(t, l.finish(c.attempt, c, r[:]), malformed)
		} else {
			check(t, v, malformed)
			check(t, l.finish(c.attempt, c, mutate(response(f))), malformed)
		}
		correct := response(f)
		check(t, l.finish(c.attempt, c, correct[:]), spent)
	}
}

func TestLossAndExpiry(t *testing.T) {
	for _, tc := range []struct {
		at   time.Time
		want verdict
	}{{start, lost}, {end, expired}, {start.Add(-1), expired}} {
		l, c := fixture()
		f, v := l.issue(c, c, nonce, end)
		check(t, v, matched)
		r := response(f)
		reply := r[:]
		if tc.want == lost {
			reply = nil
		}
		l.now = func() time.Time { return tc.at }
		check(t, l.finish(c.attempt, c, reply), tc.want)
		_, v = l.issue(c, c, nonce, end)
		check(t, v, spent)
	}
	for _, data := range [][]byte{nil, {1}, make([]byte, 16), nonce[:]} {
		l, c := fixture()
		l.random = bytes.NewReader(data)
		_, v := l.issue(c, c, nonce, end)
		check(t, v, entropyFailure)
		_, v = l.issue(c, c, nonce, end)
		check(t, v, spent)
	}
}

func TestConcurrentDuplicates(t *testing.T) {
	l, c := fixture()
	race := func(fn func() verdict) {
		results := make(chan verdict, 32)
		var wg sync.WaitGroup
		for range cap(results) {
			wg.Go(func() { results <- fn() })
		}
		wg.Wait()
		close(results)
		wins := 0
		for v := range results {
			if v == matched {
				wins++
			} else {
				check(t, v, spent)
			}
		}
		if wins != 1 {
			t.Fatalf("%d winners", wins)
		}
	}
	var r frame
	race(func() verdict {
		f, v := l.issue(c, c, nonce, end)
		if v == matched {
			r = response(f)
		}
		return v
	})
	race(func() verdict { return l.finish(c.attempt, c, r[:]) })
}

func TestSelectionAndForeignReplies(t *testing.T) {
	for _, field := range []string{"attempt", "child", "session"} {
		t.Run(field, func(t *testing.T) {
			l, c := fixture()
			foreign, other := fixture()
			switch field {
			case "attempt":
				other.attempt[1]++
			case "child":
				other.child[1]++
			case "session":
				other.session[1]++
			}
			// Same arrival order, reversed independent selection.
			reject, _ := fixture()
			empty, v := reject.issue(other, c, nonce, end)
			check(t, v, custodyUnknown)
			if empty != (frame{}) {
				t.Fatal("first arrival selected")
			}
			f, v := l.issue(c, c, nonce, end)
			check(t, v, matched)
			second := child{expected: other}
			empty, v = second.answer(other, f[:])
			check(t, v, malformed)
			if empty != (frame{}) {
				t.Fatal("second child answered")
			}
			g, v := foreign.issue(other, other, nonce, end)
			check(t, v, matched)
			r := response(g)
			check(t, l.finish(c.attempt, c, r[:]), malformed)
		})
	}
}

func TestIssueDeadlineAndAlias(t *testing.T) {
	for _, times := range [][]time.Time{{end}, {start, end}, {start, start.Add(-1)}} {
		l, c := fixture()
		l.now = func() time.Time { now := times[0]; times = times[1:]; return now }
		f, v := l.issue(c, c, nonce, end)
		check(t, v, expired)
		if f != (frame{}) {
			t.Fatal("expired challenge")
		}
		_, v = l.issue(c, c, nonce, end)
		check(t, v, spent)
	}
	l, c := fixture()
	c.pipes[0] = c.pipes[5]
	_, v := l.issue(c, c, nonce, end)
	check(t, v, custodyUnknown)
}

func TestMissingEvidenceAndDowngrade(t *testing.T) {
	for i := range 3 {
		l, c := fixture()
		want := custodyUnknown
		switch i {
		case 0:
			c.child = [32]byte{}
		case 1:
			c.pipes[0] = [32]byte{}
		case 2:
			l.random = nil
			want = invalid
		}
		f, v := l.issue(c, c, nonce, end)
		check(t, v, want)
		if f != (frame{}) {
			t.Fatal("issued without prerequisite")
		}
	}
	l, c := fixture()
	f, v := l.issue(c, c, nonce, end)
	check(t, v, matched)
	ch := child{expected: c}
	_, v = ch.answer(c, []byte{1})
	check(t, v, malformed)
	_, v = ch.answer(c, f[:])
	check(t, v, spent)
	check(t, l.finish(c.attempt, c, []byte{1}), malformed)
}
