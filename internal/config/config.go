package config

import "time"

const (
	AppName      = "ZZJ GitHub Speedup"
	HostsStart   = "# === ZZJ GitHub Speedup Start ==="
	HostsEnd     = "# === ZZJ GitHub Speedup End ==="
	HostsPath    = `C:\Windows\System32\drivers\etc\hosts`
	ProbeTimeout = 5 * time.Second
	DNSTimeout   = 2500 * time.Millisecond
	AutoRefresh  = 6 * time.Hour
	MaxBackups   = 5
)

// Domains are GitHub-related hosts that commonly need acceleration in China.
var Domains = []string{
	"github.com",
	"www.github.com",
	"api.github.com",
	"gist.github.com",
	"alive.github.com",
	"live.github.com",
	"central.github.com",
	"collector.github.com",
	"education.github.com",
	"codeload.github.com",
	"raw.githubusercontent.com",
	"objects.githubusercontent.com",
	"media.githubusercontent.com",
	"cloud.githubusercontent.com",
	"camo.githubusercontent.com",
	"avatars.githubusercontent.com",
	"avatars0.githubusercontent.com",
	"avatars1.githubusercontent.com",
	"avatars2.githubusercontent.com",
	"avatars3.githubusercontent.com",
	"avatars4.githubusercontent.com",
	"avatars5.githubusercontent.com",
	"user-images.githubusercontent.com",
	"private-user-images.githubusercontent.com",
	"desktop.githubusercontent.com",
	"favicons.githubusercontent.com",
	"github.githubassets.com",
	"github.io",
	"githubstatus.com",
	"ghcr.io",
	"npm.pkg.github.com",
	"packages.github.com",
}

// CriticalDomains must pass HTTPS probe; otherwise accelerate fails instead of writing bad IPs.
// CDN hosts (raw/assets) are best-effort: Fastly anycast is often flaky on CN links.
var CriticalDomains = []string{
	"github.com",
	"api.github.com",
	"codeload.github.com",
}

// FastlyIPs are shared edges for *.githubusercontent.com / github.githubassets.com.
// .133 (raw) is frequently unreachable in CN; .153/.154 are usually healthier.
var FastlyIPs = []string{
	"185.199.108.133",
	"185.199.109.133",
	"185.199.110.133",
	"185.199.111.133",
	"185.199.108.153",
	"185.199.109.153",
	"185.199.110.153",
	"185.199.111.153",
	"185.199.108.154",
	"185.199.109.154",
	"185.199.110.154",
	"185.199.111.154",
}

// SeedIPs are known Asia/global edges used when DNS/lists are incomplete.
var SeedIPs = map[string][]string{
	"github.com": {
		"20.205.243.166",
		"20.27.177.113",
		"20.200.163.132",
	},
	"www.github.com": {
		"20.205.243.166",
		"20.27.177.113",
		"20.200.163.132",
	},
	"api.github.com": {
		"20.205.243.168",
		"20.27.177.116",
	},
	"gist.github.com": {
		"20.205.243.166",
		"20.27.177.113",
	},
	"codeload.github.com": {
		"20.205.243.165",
		"20.27.177.114",
		"20.205.243.166",
		"20.6.7.16",
	},
	"raw.githubusercontent.com": {
		"185.199.108.153",
		"185.199.109.153",
		"185.199.110.153",
		"185.199.111.153",
		"185.199.108.133",
		"185.199.109.133",
		"185.199.110.133",
		"185.199.111.133",
	},
	"objects.githubusercontent.com": {
		"185.199.108.153",
		"185.199.109.153",
		"185.199.110.153",
		"185.199.111.153",
		"185.199.108.133",
		"185.199.109.133",
		"185.199.110.133",
		"185.199.111.133",
	},
	"github.githubassets.com": {
		"185.199.108.154",
		"185.199.109.154",
		"185.199.110.154",
		"185.199.111.154",
		"185.199.108.153",
		"185.199.109.153",
		"185.199.110.153",
		"185.199.111.153",
	},
}

// DNSServers are public resolvers queried directly (bypass local polluted DNS).
var DNSServers = []string{
	"223.5.5.5:53",
	"119.29.29.29:53",
	"114.114.114.114:53",
	"8.8.8.8:53",
	"1.1.1.1:53",
}

// HostsSources provide candidate IP lists. Prefer CDNs that do not depend on github.com.
var HostsSources = []string{
	"https://cdn.jsdelivr.net/gh/521xueweihan/GitHub520@main/hosts",
	"https://raw.hellogithub.com/hosts",
}
