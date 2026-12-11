// Package simledger provides deterministic simulated external targets
// (a settlement ledger and an idempotent receipt notifier) so Scenario B
// demonstrates crash-after-mutation recovery without external cloud services.
package simledger

import (
	"fmt"
	"sync"
)

type Ledger struct {
	mu          sync.Mutex
	entries     map[string]string // payout_id -> ledger_ref
	writeCalls  int
	reconciles  int
	DropWrites  bool // Simulates a timeout before the remote write commits
	OutageCheck bool // Simulates remote outage during reconciliation
}

type Notifier struct {
	mu       sync.Mutex
	sent     map[string]string // idempotency_key -> receipt_id
	attempts int
}

var (
	DefaultLedger   = &Ledger{entries: make(map[string]string)}
	DefaultNotifier = &Notifier{sent: make(map[string]string)}
)

func (l *Ledger) Reset() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.entries = make(map[string]string)
	l.writeCalls = 0
	l.reconciles = 0
	l.DropWrites = false
	l.OutageCheck = false
}

func (l *Ledger) Post(payoutID string) (ref string, dropped bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.writeCalls++
	if l.DropWrites {
		return "", true
	}
	ref = fmt.Sprintf("LEDGER-%s-%d", payoutID, l.writeCalls)
	l.entries[payoutID] = ref
	return ref, false
}

func (l *Ledger) Lookup(payoutID string) (ref string, found bool, outage bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.reconciles++
	if l.OutageCheck {
		return "", false, true
	}
	ref, ok := l.entries[payoutID]
	return ref, ok, false
}

func (l *Ledger) Stats() (uniqueTransfers, writeCalls, reconciles int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.entries), l.writeCalls, l.reconciles
}

func (n *Notifier) Reset() {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.sent = make(map[string]string)
	n.attempts = 0
}

func (n *Notifier) Deliver(idempotencyKey, payoutID string) (receiptID string, deduplicated bool) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.attempts++
	if existing, ok := n.sent[idempotencyKey]; ok {
		return existing, true
	}
	rcpt := fmt.Sprintf("RCPT-%s-%d", payoutID, len(n.sent)+1)
	n.sent[idempotencyKey] = rcpt
	return rcpt, false
}

func (n *Notifier) Stats() (uniqueReceipts, attempts int) {
	n.mu.Lock()
	defer n.mu.Unlock()
	return len(n.sent), n.attempts
}
