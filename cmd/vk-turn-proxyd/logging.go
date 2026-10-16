package main

// The log. netifd reads the daemon's stdout and stderr and puts every line
// into syslog itself ("netifd: vkturn (pid): ..."), with the time — so the
// lines carry no timestamp and no colour. At the info level the proxy's
// periodic diagnostics (written for iOS field debugging: memory, path and
// heartbeat lines every few seconds) are dropped: the router's log ring is
// small and shared. log_level=debug keeps everything.

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"sync"

	"golang.zx2c4.com/wireguard/device"
)

// noisy are the substrings of the routine diagnostic lines — measured on the
// router: these made ~90% of 900 lines in the first seven minutes. pion's
// errors ("Fail…") and every line of the proxy's own decisions stay.
var noisy = [][]byte{
	[]byte("proxy: memstats"),
	[]byte("proxy: pathstats"),
	[]byte("proxy: HEARTBEAT"),
	[]byte("proxy: heartbeat"),
	[]byte("proxy: reorder("),
	[]byte("proxy: ALLOC-SPIKE"),
	[]byte("proxy: conn-stats tick"),
	[]byte("SRTP first pong received"),
	[]byte("[HEALTH]"),
	[]byte("sockstats"),
	[]byte("pion/turnc: Refresh timer"),
	[]byte("pion/turnc: Refresh permissions successful"),
	[]byte("pion/turnc: Refresh allocation successful"),
	[]byte("pion/turnc: Updated lifetime"),
	[]byte("pion/turnc: Started refresh"),
	[]byte("pion/turnc: Send refresh request"),
	[]byte("pion/turnc: Refresh request sent"),
	[]byte("pion/turnc: Initial lifetime"),
}

// noisyPrefix: the per-connection block of the conn-stats tick.
var noisyPrefix = []byte("  conn ")

type filterWriter struct {
	mu    sync.Mutex
	out   io.Writer
	debug bool
}

func (f *filterWriter) Write(p []byte) (int, error) {
	if !f.debug {
		if bytes.HasPrefix(p, noisyPrefix) {
			return len(p), nil
		}
		for _, n := range noisy {
			if bytes.Contains(p, n) {
				return len(p), nil
			}
		}
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.out.Write(p)
}

func setupLog(out io.Writer, debug bool) {
	log.SetFlags(0)
	log.SetOutput(&filterWriter{out: out, debug: debug})
}

// wgLogger is wireguard-go's logger through the log package.
func wgLogger(verbose bool) *device.Logger {
	var rep repeats
	l := &device.Logger{
		Verbosef: device.DiscardLogf,
		Errorf: func(format string, args ...any) {
			if msg := rep.next(fmt.Sprintf(format, args...)); msg != "" {
				log.Print("(wireguard) ERROR: " + msg)
			}
		},
	}
	if verbose {
		l.Verbosef = func(format string, args ...any) { log.Printf("(wireguard) "+format, args...) }
	}
	return l
}

// repeats lets an error through once and then counts its copies: WireGuard
// reports every packet it could not send, and a stop (the proxy's sockets
// are gone before the device) wrote ~1850 identical lines in a second on the
// PC — the app's log ring lost all that came before. The count goes out with
// the next different error.
type repeats struct {
	mu   sync.Mutex
	last string
	n    int
}

func (r *repeats) next(msg string) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if msg == r.last {
		r.n++
		return ""
	}
	out := msg
	if r.n > 0 {
		out = fmt.Sprintf("(the one before %d more times) %s", r.n, msg)
	}
	r.last, r.n = msg, 0
	return out
}
