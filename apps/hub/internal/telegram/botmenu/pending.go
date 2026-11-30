package botmenu

import (
	"sync"
	"time"
)

// PendingFor is how long a start link waits for the selection of a workspace.
const PendingFor = 10 * time.Minute

type pendingKey struct {
	telegramUserID int64
	chatID         int64
}

type pendingCode struct {
	code  string
	since time.Time
}

// Pending keeps the link code of a start link that waits for the selection of a
// workspace, for each pair of person and chat. A restart forgets it, and the person
// opens the link again.
type Pending struct {
	mu    sync.Mutex
	codes map[pendingKey]pendingCode
	now   func() time.Time
}

// NewPending creates a Pending that reads the time from now.
func NewPending(now func() time.Time) *Pending {
	return &Pending{codes: map[pendingKey]pendingCode{}, now: now}
}

// Put keeps the link code for the person in the chat, in place of an earlier one.
func (p *Pending) Put(telegramUserID, chatID int64, code string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	now := p.now()

	for key, held := range p.codes {
		if now.Sub(held.since) > PendingFor {
			delete(p.codes, key)
		}
	}

	p.codes[pendingKey{telegramUserID, chatID}] = pendingCode{code: code, since: now}
}

// Take removes the link code of the person in the chat, and answers it while it is
// younger than PendingFor.
func (p *Pending) Take(telegramUserID, chatID int64) (string, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()

	key := pendingKey{telegramUserID, chatID}
	held, found := p.codes[key]

	delete(p.codes, key)

	if !found || p.now().Sub(held.since) > PendingFor {
		return "", false
	}

	return held.code, true
}
