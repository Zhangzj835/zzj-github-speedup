package hosts

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/zzj/github-speedup/internal/config"
	"github.com/zzj/github-speedup/internal/dns"
	"github.com/zzj/github-speedup/internal/probe"
)

// Mapping is a domain -> IP entry for hosts.
type Mapping struct {
	Domain  string
	IP      string
	Latency time.Duration
}

// Status describes whether our managed block is present.
type Status struct {
	Active   bool
	Count    int
	Updated  time.Time
	Message  string
}

// Accelerate resolves domains, picks fastest IPs, and writes the managed hosts block.
func Accelerate() ([]Mapping, error) {
	mappings, err := resolveAll()
	if err != nil || len(mappings) == 0 {
		fallback, ferr := fetchFallback()
		if ferr != nil {
			if err != nil {
				return nil, fmt.Errorf("resolve failed: %v; fallback failed: %v", err, ferr)
			}
			return nil, fmt.Errorf("no mappings; fallback failed: %v", ferr)
		}
		mappings = fallback
	}

	if err := writeBlock(mappings); err != nil {
		return nil, err
	}
	_ = FlushDNS()
	return mappings, nil
}

// Restore removes the managed hosts block.
func Restore() error {
	content, err := os.ReadFile(config.HostsPath)
	if err != nil {
		return err
	}
	cleaned := removeBlock(string(content))
	if cleaned == string(content) {
		return nil
	}
	if err := backup(); err != nil {
		return err
	}
	if err := os.WriteFile(config.HostsPath, []byte(cleaned), 0644); err != nil {
		return err
	}
	return FlushDNS()
}

// GetStatus inspects whether the managed block exists.
func GetStatus() Status {
	content, err := os.ReadFile(config.HostsPath)
	if err != nil {
		return Status{Message: err.Error()}
	}
	text := string(content)
	start := strings.Index(text, config.HostsStart)
	end := strings.Index(text, config.HostsEnd)
	if start < 0 || end < 0 || end < start {
		return Status{Active: false, Message: "未加速"}
	}
	block := text[start:end]
	count := 0
	for _, line := range strings.Split(block, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		count++
	}
	return Status{Active: true, Count: count, Message: fmt.Sprintf("已加速 %d 条", count)}
}

// FlushDNS clears the Windows DNS resolver cache.
func FlushDNS() error {
	cmd := exec.Command("ipconfig", "/flushdns")
	cmd.SysProcAttr = hiddenProc()
	return cmd.Run()
}

func resolveAll() ([]Mapping, error) {
	type item struct {
		m  Mapping
		ok bool
	}
	ch := make(chan item, len(config.Domains))
	sem := make(chan struct{}, 8)
	for _, domain := range config.Domains {
		sem <- struct{}{}
		go func(domain string) {
			defer func() { <-sem }()
			ips, err := dns.ResolveA(domain)
			if err != nil || len(ips) == 0 {
				ch <- item{}
				return
			}
			best := probe.PickBest(domain, ips)
			if !best.OK {
				ch <- item{}
				return
			}
			ch <- item{ok: true, m: Mapping{Domain: domain, IP: best.IP, Latency: best.Latency}}
		}(domain)
	}

	var mappings []Mapping
	for i := 0; i < len(config.Domains); i++ {
		it := <-ch
		if it.ok {
			mappings = append(mappings, it.m)
		}
	}
	sort.Slice(mappings, func(i, j int) bool {
		return mappings[i].Domain < mappings[j].Domain
	})
	if len(mappings) == 0 {
		return nil, fmt.Errorf("no reachable github hosts")
	}
	return mappings, nil
}

func fetchFallback() ([]Mapping, error) {
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Get(config.FallbackHostsURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fallback http %d", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	wanted := make(map[string]struct{}, len(config.Domains))
	for _, d := range config.Domains {
		wanted[d] = struct{}{}
	}

	var mappings []Mapping
	scanner := bufio.NewScanner(strings.NewReader(string(body)))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		ip, domain := fields[0], fields[1]
		if _, ok := wanted[domain]; !ok {
			continue
		}
		mappings = append(mappings, Mapping{Domain: domain, IP: ip})
	}
	if len(mappings) == 0 {
		return nil, fmt.Errorf("fallback contained no matching domains")
	}
	sort.Slice(mappings, func(i, j int) bool {
		return mappings[i].Domain < mappings[j].Domain
	})
	return mappings, nil
}

func writeBlock(mappings []Mapping) error {
	content, err := os.ReadFile(config.HostsPath)
	if err != nil {
		return err
	}
	if err := backup(); err != nil {
		return err
	}

	base := removeBlock(string(content))
	base = strings.TrimRight(base, "\r\n") + "\r\n\r\n"

	var b strings.Builder
	b.WriteString(base)
	b.WriteString(config.HostsStart)
	b.WriteString("\r\n")
	b.WriteString(fmt.Sprintf("# Updated: %s\r\n", time.Now().Format("2006-01-02 15:04:05")))
	for _, m := range mappings {
		if m.Latency > 0 {
			b.WriteString(fmt.Sprintf("%-16s %s  # %dms\r\n", m.IP, m.Domain, m.Latency.Milliseconds()))
		} else {
			b.WriteString(fmt.Sprintf("%-16s %s\r\n", m.IP, m.Domain))
		}
	}
	b.WriteString(config.HostsEnd)
	b.WriteString("\r\n")

	return os.WriteFile(config.HostsPath, []byte(b.String()), 0644)
}

func removeBlock(content string) string {
	for {
		start := strings.Index(content, config.HostsStart)
		end := strings.Index(content, config.HostsEnd)
		if start < 0 || end < 0 || end < start {
			break
		}
		end += len(config.HostsEnd)
		// also strip trailing newlines after end marker
		for end < len(content) && (content[end] == '\n' || content[end] == '\r') {
			end++
		}
		content = content[:start] + content[end:]
	}
	return content
}

func backup() error {
	src := config.HostsPath
	dir := filepath.Dir(src)
	name := fmt.Sprintf("hosts.zzj-bak-%s", time.Now().Format("20060102-150405"))
	dst := filepath.Join(dir, name)

	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if err := os.WriteFile(dst, data, 0644); err != nil {
		return err
	}
	return pruneBackups(dir)
}

func pruneBackups(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	var bak []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		n := e.Name()
		if strings.HasPrefix(n, "hosts.zzj-bak-") {
			bak = append(bak, filepath.Join(dir, n))
		}
	}
	sort.Strings(bak)
	for len(bak) > config.MaxBackups {
		_ = os.Remove(bak[0])
		bak = bak[1:]
	}
	return nil
}
