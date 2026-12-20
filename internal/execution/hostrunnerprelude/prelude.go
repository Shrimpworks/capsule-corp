// Package hostrunnerprelude models the proposed v2 handshake with offline
// fixtures only. It supplies neither peer evidence nor authority to start.
package hostrunnerprelude

import (
	"crypto/subtle"
	"io"
	"sync"
	"time"

	"capsule.local/capsule/internal/execution/approvalattempt"
	"capsule.local/capsule/internal/execution/lifecyclestate"
	"capsule.local/capsule/internal/protocol/v0candidate"
)

type verdict uint8

const (
	invalid verdict = iota
	matched
	spent
	custodyUnknown
	expired
	entropyFailure
	malformed
	lost
)

// binding is an immutable projection from the sole fresh consume/create
// result and the published child record. Never reconstruct it on recovery.
type binding struct {
	installation   v0candidate.InstallationID
	epoch          v0candidate.TrustEpochDigest
	supervisor     v0candidate.SupervisorID
	registration   v0candidate.RegistrationID
	attempt        approvalattempt.AttemptID
	profile, child [32]byte
	session        lifecyclestate.OwnerSessionID
}

// Independent observations, never fields supplied by a peer. Each token
// identifies an ordered pair of ends with their designated holders.
type custody struct {
	binding
	pipes                                    [6][32]byte // slots 1,2,3,5,6,7
	issuerAuthenticated, ownChild, exclusive bool
}

func (c custody) valid() bool {
	if !c.issuerAuthenticated || !c.ownChild || !c.exclusive ||
		c.installation == [16]byte{} || c.epoch == [32]byte{} || c.supervisor == [16]byte{} ||
		c.registration == [16]byte{} || c.attempt == [16]byte{} || c.profile == [32]byte{} ||
		c.child == [32]byte{} || c.session == [16]byte{} {
		return false
	}
	for i, p := range c.pipes {
		if p == [32]byte{} {
			return false
		}
		for _, q := range c.pipes[:i] {
			if p == q {
				return false
			}
		}
	}
	return true
}

type frame [196]byte

func encode(b binding, random [16]byte) frame {
	var f frame
	n := 0
	for _, field := range [][]byte{[]byte("CH02"), b.installation[:], b.epoch[:], b.supervisor[:], b.registration[:], b.attempt[:], b.profile[:], b.child[:], b.session[:], random[:]} {
		n += copy(f[n:], field)
	}
	return f
}

func response(f frame) frame {
	copy(f[:4], "RS02")
	return f
}

// ledger belongs to one Supervisor installation. Entries are tombstoned
// before any fallible check. A nil entry can never be reopened.
type ledger struct {
	mu       sync.Mutex
	now      func() time.Time
	random   io.Reader
	attempts map[approvalattempt.AttemptID]*pending
}
type pending struct {
	expected         custody
	issued, deadline time.Time
	reply            frame
}

func (l *ledger) issue(expected, observed custody, nonce approvalattempt.AttemptNonce, deadline time.Time) (frame, verdict) {
	l.mu.Lock()
	defer l.mu.Unlock()
	id := expected.attempt
	if _, ok := l.attempts[id]; ok {
		return frame{}, spent
	}
	if l.attempts == nil {
		l.attempts = make(map[approvalattempt.AttemptID]*pending)
	}
	l.attempts[id] = nil
	if !expected.valid() || observed != expected {
		return frame{}, custodyUnknown
	}
	if nonce == [16]byte{} || l.now == nil || l.random == nil {
		return frame{}, invalid
	}
	start := l.now()
	if !start.Before(deadline) {
		return frame{}, expired
	}
	var random [16]byte
	if _, err := io.ReadFull(l.random, random[:]); err != nil || random == [16]byte{} || random == nonce {
		return frame{}, entropyFailure
	}
	now := l.now()
	if now.Before(start) || !now.Before(deadline) {
		return frame{}, expired
	}
	f := encode(expected.binding, random)
	l.attempts[id] = &pending{expected, now, deadline, response(f)}
	return f, matched
}

// finish takes the local attempt handle, never an ID decoded from the wire.
// A nil reply models cancellation, loss or uncertain delivery.
func (l *ledger) finish(id approvalattempt.AttemptID, observed custody, reply []byte) verdict {
	l.mu.Lock()
	defer l.mu.Unlock()
	p := l.attempts[id]
	if p == nil {
		return spent
	}
	l.attempts[id] = nil
	if reply == nil {
		return lost
	}
	if observed != p.expected {
		return custodyUnknown
	}
	if now := l.now(); now.Before(p.issued) || !now.Before(p.deadline) {
		return expired
	}
	if subtle.ConstantTimeCompare(reply, p.reply[:]) != 1 {
		return malformed
	}
	return matched
}

// child represents one exact runner instance, single-threaded at startup.
type child struct {
	expected custody
	used     bool
}

func (c *child) answer(observed custody, challenge []byte) (frame, verdict) {
	if c.used {
		return frame{}, spent
	}
	c.used = true
	if !c.expected.valid() || observed != c.expected {
		return frame{}, custodyUnknown
	}
	if len(challenge) != len(frame{}) {
		return frame{}, malformed
	}
	var random [16]byte
	copy(random[:], challenge[len(challenge)-len(random):])
	expected := encode(c.expected.binding, random)
	if random == [16]byte{} || subtle.ConstantTimeCompare(challenge, expected[:]) != 1 {
		return frame{}, malformed
	}
	return response(expected), matched
}
