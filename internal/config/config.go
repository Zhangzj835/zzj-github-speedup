package config

import "time"

const (
	AppName      = "ZZJ GitHub Speedup"
	HostsStart   = "# === ZZJ GitHub Speedup Start ==="
	HostsEnd     = "# === ZZJ GitHub Speedup End ==="
	HostsPath    = `C:\Windows\System32\drivers\etc\hosts`
	ProbeTimeout = 2500 * time.Millisecond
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

// DNSServers are public resolvers queried directly (bypass local polluted DNS).
var DNSServers = []string{
	"223.5.5.5:53",     // AliDNS
	"119.29.29.29:53",  // DNSPod
	"114.114.114.114:53",
	"8.8.8.8:53",
	"1.1.1.1:53",
}

// FallbackHostsURL is used when direct DNS resolution fails for many domains.
const FallbackHostsURL = "https://raw.hellogithub.com/hosts"
