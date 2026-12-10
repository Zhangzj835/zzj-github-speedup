package dns

import (
	"encoding/binary"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/zzj/github-speedup/internal/config"
)

// ResolveA queries multiple public DNS servers and returns unique IPv4 addresses.
func ResolveA(domain string) ([]string, error) {
	type result struct {
		ips []string
		err error
	}

	ch := make(chan result, len(config.DNSServers))
	var wg sync.WaitGroup
	for _, server := range config.DNSServers {
		wg.Add(1)
		go func(server string) {
			defer wg.Done()
			ips, err := queryA(server, domain, config.DNSTimeout)
			ch <- result{ips: ips, err: err}
		}(server)
	}
	wg.Wait()
	close(ch)

	seen := make(map[string]struct{})
	var all []string
	var lastErr error
	for r := range ch {
		if r.err != nil {
			lastErr = r.err
			continue
		}
		for _, ip := range r.ips {
			if _, ok := seen[ip]; ok {
				continue
			}
			seen[ip] = struct{}{}
			all = append(all, ip)
		}
	}
	if len(all) == 0 {
		if lastErr != nil {
			return nil, lastErr
		}
		return nil, fmt.Errorf("no A records for %s", domain)
	}
	return all, nil
}

func queryA(server, domain string, timeout time.Duration) ([]string, error) {
	conn, err := net.DialTimeout("udp", server, timeout)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(timeout))

	msg := buildQuery(domain)
	if _, err := conn.Write(msg); err != nil {
		return nil, err
	}

	buf := make([]byte, 1500)
	n, err := conn.Read(buf)
	if err != nil {
		return nil, err
	}
	return parseAAnswers(buf[:n])
}

func buildQuery(domain string) []byte {
	// Fixed header: ID=0x1234, RD=1, QDCOUNT=1
	msg := []byte{
		0x12, 0x34,
		0x01, 0x00,
		0x00, 0x01,
		0x00, 0x00,
		0x00, 0x00,
		0x00, 0x00,
	}
	for _, label := range splitDomain(domain) {
		msg = append(msg, byte(len(label)))
		msg = append(msg, label...)
	}
	msg = append(msg, 0x00)       // root
	msg = append(msg, 0x00, 0x01) // type A
	msg = append(msg, 0x00, 0x01) // class IN
	return msg
}

func splitDomain(domain string) [][]byte {
	var parts [][]byte
	start := 0
	for i := 0; i <= len(domain); i++ {
		if i == len(domain) || domain[i] == '.' {
			if i > start {
				parts = append(parts, []byte(domain[start:i]))
			}
			start = i + 1
		}
	}
	return parts
}

func parseAAnswers(msg []byte) ([]string, error) {
	if len(msg) < 12 {
		return nil, fmt.Errorf("dns response too short")
	}
	ancount := binary.BigEndian.Uint16(msg[6:8])
	offset := 12
	// skip question
	for {
		if offset >= len(msg) {
			return nil, fmt.Errorf("malformed dns question")
		}
		if msg[offset] == 0 {
			offset++
			break
		}
		if msg[offset]&0xC0 == 0xC0 {
			offset += 2
			break
		}
		offset += int(msg[offset]) + 1
	}
	offset += 4 // type + class

	var ips []string
	for i := 0; i < int(ancount); i++ {
		if offset >= len(msg) {
			break
		}
		// name
		if msg[offset]&0xC0 == 0xC0 {
			offset += 2
		} else {
			for offset < len(msg) && msg[offset] != 0 {
				offset += int(msg[offset]) + 1
			}
			offset++
		}
		if offset+10 > len(msg) {
			break
		}
		typ := binary.BigEndian.Uint16(msg[offset : offset+2])
		rdlength := binary.BigEndian.Uint16(msg[offset+8 : offset+10])
		offset += 10
		if offset+int(rdlength) > len(msg) {
			break
		}
		if typ == 1 && rdlength == 4 { // A
			ip := net.IP(msg[offset : offset+4]).String()
			ips = append(ips, ip)
		}
		offset += int(rdlength)
	}
	if len(ips) == 0 {
		return nil, fmt.Errorf("no A answers")
	}
	return ips, nil
}
