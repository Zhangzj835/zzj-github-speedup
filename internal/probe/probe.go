package probe

import (
	"net"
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

// PickBest tests TCP/443 for each candidate IP and returns the lowest-latency one.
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
	for _, ip := range candidates {
		wg.Add(1)
		go func(ip string) {
			defer wg.Done()
			rtt, err := tcpProbe(ip, 443, config.ProbeTimeout)
			if err != nil {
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

func tcpProbe(ip string, port int, timeout time.Duration) (time.Duration, error) {
	addr := net.JoinHostPort(ip, itoa(port))
	start := time.Now()
	conn, err := net.DialTimeout("tcp", addr, timeout)
	if err != nil {
		return 0, err
	}
	rtt := time.Since(start)
	_ = conn.Close()
	return rtt, nil
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [16]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
