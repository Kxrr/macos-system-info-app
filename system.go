package main

import (
	"net"
	"os"
	"os/exec"
	"os/user"
	"sort"
	"strings"
	"time"
)

// refresh reads the current system information into the app.
func (a *app) refresh() {
	a.ip = currentIP()
	a.hostName = hostName()
	a.hostname = bonjourHostname()
	a.username = currentUsername()
	a.home = currentHome()
	a.resolutions = availableResolutions()
	a.updated = time.Now()
}

// currentIP returns the IPv4 address of the default route, learned without
// sending a packet, and falls back to the first usable address of the
// machine's interfaces.
func currentIP() string {
	if conn, err := net.Dial("udp", "8.8.8.8:80"); err == nil {
		defer conn.Close()
		if addr, ok := conn.LocalAddr().(*net.UDPAddr); ok && addr.IP != nil && !addr.IP.IsLoopback() {
			return addr.IP.String()
		}
	}
	return scanIP()
}

func scanIP() string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return ""
	}
	// Prefer the interfaces that usually carry the default route.
	sort.SliceStable(ifaces, func(i, j int) bool {
		return ifaceRank(ifaces[i].Name) < ifaceRank(ifaces[j].Name)
	})
	var fallback string
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			ipnet, ok := addr.(*net.IPNet)
			if !ok {
				continue
			}
			ip := ipnet.IP
			if ip.IsLoopback() || ip.IsLinkLocalUnicast() {
				continue
			}
			if v4 := ip.To4(); v4 != nil {
				return v4.String()
			}
			if fallback == "" {
				fallback = ip.String()
			}
		}
	}
	return fallback
}

func ifaceRank(name string) int {
	switch name {
	case "en0":
		return 0
	case "en1":
		return 1
	case "bridge0":
		return 2
	}
	return 3
}

// hostName returns the name the system knows itself by, which `hostname`
// shows.
func hostName() string {
	if name, err := os.Hostname(); err == nil {
		if name = strings.TrimSpace(name); name != "" {
			return name
		}
	}
	return ""
}

// bonjourHostname returns the name the Mac advertises on Bonjour, which
// macOS stores as LocalHostName, with the ".local" suffix.
func bonjourHostname() string {
	if out, err := exec.Command("/usr/sbin/scutil", "--get", "LocalHostName").Output(); err == nil {
		if name := strings.TrimSpace(string(out)); name != "" {
			if !strings.HasSuffix(strings.ToLower(name), ".local") {
				name += ".local"
			}
			return name
		}
	}
	if name, err := os.Hostname(); err == nil {
		return strings.TrimSpace(name)
	}
	return ""
}

// currentUsername returns the name of the user logged in, as SSH, Terminal
// and other tools see it.
func currentUsername() string {
	if name := os.Getenv("USER"); name != "" {
		return name
	}
	if u, err := user.Current(); err == nil {
		return u.Username
	}
	return ""
}

// currentHome returns the home directory of the user logged in.
func currentHome() string {
	if home := os.Getenv("HOME"); home != "" {
		return home
	}
	if u, err := user.Current(); err == nil && u.HomeDir != "" {
		return u.HomeDir
	}
	if home, err := os.UserHomeDir(); err == nil {
		return home
	}
	return ""
}
