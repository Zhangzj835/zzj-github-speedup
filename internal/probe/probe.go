package probe

import (
	"bufio"
	"crypto/tls"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/zzj/github-speedup/internal/config"
)

// Result holds the best reachable IP for a domain.
type Result struct {
	Domain  string
	IP      string
	Latency time.Duration
	OK      bool
	Err     string
}

// PickBest TLS+SNI probes each candidate and returns the lowest-latency stable IP.
// TCP-only checks are intentionally avoided: many IPs accept 443 but fail real HTTPS.
func PickBest(domain string, candidates []string) Result {
	if len(candidates) == 0 {
		return Result{Domain: domain, Err: "no candidates"}
	}

	type hit struct {
		ip  string
		rtt time.Duration
	}
	ch := make(chan hit, len(candidates))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 4) // avoid flooding the NIC / middleboxes
	for _, ip := range candidates {
		wg.Add(1)
		sem <- struct{}{}
		go func(ip string) {
			defer wg.Done()
			defer func() { <-sem }()
			rtt, ok := stableProbe(ip, domain)
			if !ok {
				return
			}
			ch <- hit{ip: ip, rtt: rtt}
		}(ip)
	}
	wg.Wait()
	close(ch)

	best := Result{Domain: domain, Err: "all probes failed"}
	for h := range ch {
		if !best.OK || h.rtt < best.Latency {
			best = Result{
				Domain:  domain,
				IP:      h.ip,
				Latency: h.rtt,
				OK:      true,
			}
		}
	}
	return best
}

// stableProbe tries up to 2 HTTPS probes; one success is enough (CN links are lossy).
func stableProbe(ip, domain string) (time.Duration, bool) {
	rtt, err := HTTPSProbe(ip, domain, config.ProbeTimeout)
	if err != nil {
		rtt, err = HTTPSProbe(ip, domain, config.ProbeTimeout)
		if err != nil {
			return 0, false
		}
		return rtt, true
	}
	// Optional second sample for a stabler RTT when the first hop was quick.
	if rtt < 1500*time.Millisecond {
		if rtt2, err2 := HTTPSProbe(ip, domain, config.ProbeTimeout); err2 == nil {
			return (rtt + rtt2) / 2, true
		}
	}
	return rtt, true
}

// HTTPSProbe dials ip:443, completes TLS with SNI=serverName, then reads an HTTP response.
func HTTPSProbe(ip, serverName string, timeout time.Duration) (time.Duration, error) {
	dialer := &net.Dialer{Timeout: timeout}
	start := time.Now()
	raw, err := dialer.Dial("tcp", net.JoinHostPort(ip, "443"))
	if err != nil {
		return 0, err
	}
	defer raw.Close()
	deadline := time.Now().Add(timeout)
	_ = raw.SetDeadline(deadline)

	tlsConn := tls.Client(raw, &tls.Config{
		ServerName:         serverName,
		MinVersion:         tls.VersionTLS12,
		InsecureSkipVerify: false,
		NextProtos:         []string{"http/1.1"},
	})
	if err := tlsConn.Handshake(); err != nil {
		return 0, err
	}
	_ = tlsConn.SetDeadline(deadline)

	// GET a small body so intermittent "假活" IPs that only survive HEAD/handshake fail here.
	req := fmt.Sprintf("GET / HTTP/1.1\r\nHost: %s\r\nUser-Agent: ZZJ-GitHub-Speedup/1.0\r\nAccept: */*\r\nConnection: close\r\n\r\n", serverName)
	if _, err := tlsConn.Write([]byte(req)); err != nil {
		return 0, err
	}

	br := bufio.NewReader(tlsConn)
	line, err := br.ReadString('\n')
	if err != nil {
		return 0, err
	}
	line = strings.TrimSpace(line)
	code, ok := parseHTTPStatus(line)
	if !ok {
		return 0, fmt.Errorf("non-http response: %q", line)
	}
	// 400 often means the IP accepted TLS but is the wrong vhost/edge.
	if code == 400 || code == 421 || code >= 500 {
		return 0, fmt.Errorf("bad http status %d", code)
	}
	// Drain headers.
	for {
		h, err := br.ReadString('\n')
		if err != nil {
			return 0, err
		}
		if h == "\r\n" || h == "\n" {
			break
		}
	}
	// 3xx redirects (e.g. codeload.github.com GET / → 301) often have an empty body;
	// that is still a valid proof for github.com edges.
	// But *.githubusercontent.com serving 301→github.com is a classic "假活" wrong edge:
	// real Fastly nodes return 200/404 with an HTML body for GET /.
	if code >= 300 && code < 400 {
		if strings.HasSuffix(serverName, "githubusercontent.com") {
			return 0, fmt.Errorf("unexpected redirect %d for %s", code, serverName)
		}
		return time.Since(start), nil
	}
	buf := make([]byte, 8*1024)
	n, _ := br.Read(buf)
	// Require a non-tiny body for 2xx/404 — catches edges that handshake then stall.
	if n < 64 && (code == 404 || (code >= 200 && code < 300)) {
		return 0, fmt.Errorf("response body too small (%d bytes)", n)
	}
	return time.Since(start), nil
}

func parseHTTPStatus(line string) (int, bool) {
	// HTTP/1.1 200 OK
	if !strings.HasPrefix(line, "HTTP/") {
		return 0, false
	}
	parts := strings.Split(line, " ")
	if len(parts) < 2 {
		return 0, false
	}
	var code int
	for _, ch := range parts[1] {
		if ch < '0' || ch > '9' {
			return 0, false
		}
		code = code*10 + int(ch-'0')
	}
	if code < 100 || code > 599 {
		return 0, false
	}
	return code, true
}
