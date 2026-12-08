package remote

import (
	"errors"
	"io"
	"log/slog"
	"net"
	"strings"
	"sync"
	"time"
)

// One port for the phone (docs/PHONE.md §2.1): the app and its API over
// HTTPS, and the setup page over plain HTTP, which a phone needs before it
// trusts the HTTPS side. A connection's first byte tells them apart.

// handshakeRecord is the first byte of every TLS connection: the type of
// a handshake record (RFC 8446 §5.1), which carries the ClientHello. Plain
// HTTP starts with a method's first letter.
const handshakeRecord = 0x16

// split hands each connection ln accepts to one of two listeners by its
// first byte: a connection that opens with a TLS handshake to tlsSide, any
// other, as plain HTTP, to plainSide. One that sends nothing within wait
// is closed. Closing either listener closes ln, and so both.
func split(ln net.Listener, wait time.Duration) (tlsSide, plainSide net.Listener) {
	s := &splitter{ln: ln, done: make(chan struct{})}
	t := &side{s: s, conns: make(chan net.Conn)}
	p := &side{s: s, conns: make(chan net.Conn)}
	go s.run(t, p, wait)
	return t, p
}

type splitter struct {
	ln   net.Listener
	once sync.Once
	done chan struct{}
	err  error // why accepting ended; set before done is closed
}

func (s *splitter) run(t, p *side, wait time.Duration) {
	var pause time.Duration
	for {
		c, err := s.ln.Accept()
		if err != nil {
			// An error that passes, such as running out of file
			// descriptors, waits a little and tries again, as net/http's
			// own Serve does; any other ends both sides.
			var ne net.Error
			if errors.As(err, &ne) && ne.Temporary() {
				pause = min(max(2*pause, 5*time.Millisecond), time.Second)
				select {
				case <-time.After(pause):
					continue
				case <-s.done:
					return
				}
			}
			s.stop(err)
			return
		}
		pause = 0
		// Each connection waits for its first byte on its own, so a slow
		// one holds up no other.
		go func() {
			first := make([]byte, 1)
			c.SetReadDeadline(time.Now().Add(wait))
			_, err := io.ReadFull(c, first)
			c.SetReadDeadline(time.Time{})
			if err != nil {
				c.Close()
				return
			}
			to := p
			if first[0] == handshakeRecord {
				to = t
			}
			select {
			case to.conns <- &peeked{Conn: c, first: first}:
			case <-s.done:
				c.Close()
			}
		}()
	}
}

func (s *splitter) stop(err error) {
	s.once.Do(func() {
		s.err = err
		close(s.done)
		s.ln.Close()
	})
}

// side is one of the two listeners split makes.
type side struct {
	s     *splitter
	conns chan net.Conn
}

func (l *side) Accept() (net.Conn, error) {
	select {
	case c := <-l.conns:
		return c, nil
	case <-l.s.done:
		return nil, l.s.err
	}
}

func (l *side) Close() error {
	l.s.stop(net.ErrClosed)
	return nil
}

func (l *side) Addr() net.Addr { return l.s.ln.Addr() }

// peeked is a connection whose first byte was read to sort it, and which
// gives that byte back first.
type peeked struct {
	net.Conn
	first []byte
}

func (c *peeked) Read(b []byte) (int, error) {
	if len(c.first) > 0 {
		n := copy(b, c.first)
		c.first = c.first[n:]
		return n, nil
	}
	return c.Conn.Read(b)
}

// CloseWrite half-closes the connection, as its TCP connection would, so
// the HTTP server can still end one with a FIN before it closes it.
func (c *peeked) CloseWrite() error {
	if cw, ok := c.Conn.(interface{ CloseWrite() error }); ok {
		return cw.CloseWrite()
	}
	return nil
}

// handshakeLog is an HTTPS server's error log. A TLS handshake that failed
// goes in remote.log as a warning, at most once a minute for an address, so
// a phone that can't get in says why: a certificate it doesn't trust, or a
// TLS version it doesn't speak. Everything else the server says stays at
// debug, as before.
type handshakeLog struct {
	log  *slog.Logger
	now  func() time.Time
	mu   sync.Mutex
	last map[string]time.Time // when each address's failure was last logged
}

// handshakeQuiet is how long an address's next failed handshake goes
// unlogged after one that was.
const handshakeQuiet = time.Minute

func newHandshakeLog(log *slog.Logger) *handshakeLog {
	return &handshakeLog{log: log, now: time.Now, last: map[string]time.Time{}}
}

func (h *handshakeLog) Write(p []byte) (int, error) {
	line := strings.TrimSpace(string(p))
	rest, ok := strings.CutPrefix(line, "http: TLS handshake error from ")
	if !ok {
		h.log.Debug(line)
		return len(p), nil
	}
	from, why, _ := strings.Cut(rest, ": ")
	host := from
	if hh, _, err := net.SplitHostPort(from); err == nil {
		host = hh
	}
	now := h.now()
	h.mu.Lock()
	quiet := now.Sub(h.last[host]) < handshakeQuiet
	if !quiet {
		h.last[host] = now
		if len(h.last) > 256 {
			for a, at := range h.last {
				if now.Sub(at) >= handshakeQuiet {
					delete(h.last, a)
				}
			}
		}
	}
	h.mu.Unlock()
	if !quiet {
		h.log.Warn("handshake failed", "from", from, "err", why)
	}
	return len(p), nil
}
