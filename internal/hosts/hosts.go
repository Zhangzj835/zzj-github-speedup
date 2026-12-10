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
	"sync"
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
	Active  bool
	Count   int
	Updated time.Time
	Message string
}

// Accelerate collects candidates, HTTPS-probes them, and writes only verified mappings.
func Accelerate() ([]Mapping, error) {
	candidates := collectCandidates()
	mappings := pickVerified(candidates)

	// Keep www.github.com aligned with github.com when possible.
	mappings = ensureWWW(mappings)

	if err := requireCritical(mappings); err != nil {
		return nil, err
	}
	if len(mappings) == 0 {
		return nil, fmt.Errorf("no HTTPS-verified github hosts")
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

func collectCandidates() map[string][]string {
	out := make(map[string][]string)
	var mu sync.Mutex
	add := func(domain, ip string) {
		if domain == "" || ip == "" || isUnstableIP(ip) {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		for _, existing := range out[domain] {
			if existing == ip {
				return
			}
		}
		out[domain] = append(out[domain], ip)
	}

	// 1) Built-in seeds (reliable Asia edges).
	for domain, ips := range config.SeedIPs {
		for _, ip := range ips {
			add(domain, ip)
		}
	}

	// 2) Remote curated hosts lists (prefer CDN that does not need github.com).
	for _, url := range config.HostsSources {
		for domain, ip := range fetchRemoteHosts(url) {
			add(domain, ip)
		}
	}

	// 3) Direct public DNS A records.
	var wg sync.WaitGroup
	sem := make(chan struct{}, 8)
	for _, domain := range config.Domains {
		wg.Add(1)
		sem <- struct{}{}
		go func(domain string) {
			defer wg.Done()
			defer func() { <-sem }()
			ips, err := dns.ResolveA(domain)
			if err != nil {
				return
			}
			for _, ip := range ips {
				add(domain, ip)
			}
		}(domain)
	}
	wg.Wait()

	for _, domain := range config.Domains {
		mu.Lock()
		if _, ok := out[domain]; !ok {
			out[domain] = nil
		}
		mu.Unlock()
	}

	// Share Fastly anycast candidates across CDN hostnames — a POP that answers
	// githubassets may also answer raw/objects when .133 is blackholed.
	shareFastlyCandidates(out, add)
	return out
}

func shareFastlyCandidates(out map[string][]string, add func(domain, ip string)) {
	pool := make([]string, 0, len(config.FastlyIPs)+16)
	seen := map[string]struct{}{}
	addPool := func(ip string) {
		if ip == "" {
			return
		}
		if _, ok := seen[ip]; ok {
			return
		}
		seen[ip] = struct{}{}
		pool = append(pool, ip)
	}
	for _, ip := range config.FastlyIPs {
		addPool(ip)
	}
	fastlyDomains := make([]string, 0, 16)
	for domain, ips := range out {
		if !isFastlyDomain(domain) {
			continue
		}
		fastlyDomains = append(fastlyDomains, domain)
		for _, ip := range ips {
			addPool(ip)
		}
	}
	for _, domain := range fastlyDomains {
		for _, ip := range pool {
			add(domain, ip)
		}
	}
}

func isFastlyDomain(domain string) bool {
	if domain == "github.githubassets.com" {
		return true
	}
	return strings.HasSuffix(domain, ".githubusercontent.com") || domain == "githubusercontent.com"
}

func pickVerified(candidates map[string][]string) []Mapping {
	type item struct {
		m  Mapping
		ok bool
	}
	ch := make(chan item, len(config.Domains))
	sem := make(chan struct{}, 4)
	for _, domain := range config.Domains {
		sem <- struct{}{}
		go func(domain string) {
			defer func() { <-sem }()
			best := probe.PickBest(domain, candidates[domain])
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
	return mappings
}

func ensureWWW(mappings []Mapping) []Mapping {
	var githubIP string
	var githubLatency time.Duration
	hasWWW := false
	for _, m := range mappings {
		if m.Domain == "github.com" {
			githubIP = m.IP
			githubLatency = m.Latency
		}
		if m.Domain == "www.github.com" {
			hasWWW = true
		}
	}
	if githubIP == "" {
		return mappings
	}
	if !hasWWW {
		mappings = append(mappings, Mapping{Domain: "www.github.com", IP: githubIP, Latency: githubLatency})
		sort.Slice(mappings, func(i, j int) bool {
			return mappings[i].Domain < mappings[j].Domain
		})
		return mappings
	}
	for i := range mappings {
		if mappings[i].Domain == "www.github.com" {
			mappings[i].IP = githubIP
			mappings[i].Latency = githubLatency
		}
	}
	return mappings
}

func requireCritical(mappings []Mapping) error {
	have := make(map[string]string, len(mappings))
	for _, m := range mappings {
		have[m.Domain] = m.IP
	}
	var missing []string
	for _, d := range config.CriticalDomains {
		if _, ok := have[d]; !ok {
			missing = append(missing, d)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("关键域名 HTTPS 探测失败: %s", strings.Join(missing, ", "))
	}
	return nil
}

// isUnstableIP filters edges that often pass tiny TLS probes but stall real page loads.
func isUnstableIP(ip string) bool {
	// Oracle Cloud / transient GitHub edges frequently seen as "假活" in CN networks.
	prefixes := []string{
		"57.155.",
		"152.70.",
		"129.146.",
		"129.159.",
		"130.162.",
		"132.145.",
		"138.2.",
		"141.148.",
		"150.230.",
		"158.101.",
	}
	for _, p := range prefixes {
		if strings.HasPrefix(ip, p) {
			return true
		}
	}
	return false
}

func fetchRemoteHosts(url string) map[string]string {
	wanted := make(map[string]struct{}, len(config.Domains))
	for _, d := range config.Domains {
		wanted[d] = struct{}{}
	}

	client := &http.Client{Timeout: 12 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil
	}

	out := make(map[string]string)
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
		// Keep first IP from list; probing will decide the winner with other candidates.
		if _, exists := out[domain]; !exists {
			out[domain] = ip
		}
	}
	return out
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
	b.WriteString(fmt.Sprintf("# Updated: %s (HTTPS verified)\r\n", time.Now().Format("2006-01-02 15:04:05")))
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
