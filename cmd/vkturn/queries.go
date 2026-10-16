package main

// The lookups the interceptor answered, the last queryKeep of them, for the
// window's "Запросы" tab — what Clash calls its connection log, seen from
// DNS: the app never sees the connections themselves (they are the daemon's
// packets), but in the domain mode a name's route is decided by its lookup,
// so each line says where the name went, by which rule and to what addresses.
// Numbered like the log (logring.go): the page asks only for what is new.

import (
	"sync"
	"time"
)

const queryKeep = 1000

// Where a lookup went.
const (
	viaTunnel  = "tunnel"  // asked through the tunnel; in "domains" its A records routed into it
	viaDirect  = "direct"  // asked of the physical network's resolvers
	viaBlocked = "blocked" // answered empty by us (AAAA of a tunnel name, the Firefox canary)
	viaFailed  = "failed"  // no resolver answered
)

type queryEntry struct {
	Seq  int64    `json:"seq"`
	Time string   `json:"time"` // 15:04:05
	Name string   `json:"name"`
	Type string   `json:"type"` // A, AAAA, HTTPS, …
	Via  string   `json:"via"`
	Rule string   `json:"rule,omitempty"` // what matched: a list, an own domain, "весь трафик"
	IPs  []string `json:"ips,omitempty"`  // the A records of the answer
	Ms   int64    `json:"ms"`             // the upstream's time
	Err  string   `json:"err,omitempty"`
}

type queryLog struct {
	mu   sync.Mutex
	ents []queryEntry
	next int64
}

func (l *queryLog) add(e queryEntry) {
	if l == nil {
		return
	}
	e.Time = time.Now().Format("15:04:05")
	l.mu.Lock()
	defer l.mu.Unlock()
	e.Seq = l.next
	l.next++
	l.ents = append(l.ents, e)
	if len(l.ents) > queryKeep {
		l.ents = append(l.ents[:0:0], l.ents[len(l.ents)-queryKeep:]...)
	}
}

// since returns the entries after sequence number after (-1: all kept), and
// the number to ask from next time.
func (l *queryLog) since(after int64) ([]queryEntry, int64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	first := l.next - int64(len(l.ents))
	from := max(after+1, first)
	if from >= l.next {
		return []queryEntry{}, l.next - 1
	}
	return append([]queryEntry(nil), l.ents[from-first:]...), l.next - 1
}
