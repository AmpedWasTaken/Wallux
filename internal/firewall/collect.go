package firewall

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const outputLimit = 32 << 20

type limitedBuffer struct{ buf bytes.Buffer }

func (b *limitedBuffer) Bytes() []byte  { return b.buf.Bytes() }
func (b *limitedBuffer) String() string { return b.buf.String() }
func (b *limitedBuffer) Write(p []byte) (int, error) {
	if len(p) > outputLimit-b.buf.Len() {
		return 0, fmt.Errorf("command output limit exceeded")
	}
	return b.buf.Write(p)
}
func tool(name string) string {
	for _, dir := range []string{"/usr/sbin", "/sbin", "/usr/bin", "/bin"} {
		p := filepath.Join(dir, name)
		if fi, e := os.Stat(p); e == nil && fi.Mode().IsRegular() && fi.Mode().Perm()&0111 != 0 {
			return p
		}
	}
	return ""
}
func run(ctx context.Context, name string, args ...string) ([]byte, error) {
	p := tool(name)
	if p == "" {
		return nil, fmt.Errorf("%s unavailable", name)
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	c := exec.CommandContext(ctx, p, args...)
	c.WaitDelay = time.Second
	c.Env = []string{"PATH=/usr/sbin:/usr/bin:/sbin:/bin", "LC_ALL=C"}
	var out, errout limitedBuffer
	c.Stdout = &out
	c.Stderr = &errout
	if e := c.Run(); e != nil {
		return nil, fmt.Errorf("%s: %w: %.300s", name, e, errout.String())
	}
	return out.Bytes(), nil
}
func Collect(ctx context.Context) Inventory {
	return collectWith(ctx, tool, run)
}

func collectWith(ctx context.Context, tool func(string) string, run func(context.Context, string, ...string) ([]byte, error)) Inventory {
	var i Inventory
	add := func(v Inventory, source string, e error) {
		if e != nil {
			i.Warnings = append(i.Warnings, source+": "+e.Error())
		} else {
			i.Sources = append(i.Sources, source)
		}
		// Retain successfully decoded records from a truncated source. Its
		// warning prevents authorization and complete-inventory comparisons.
		i.Rules = append(i.Rules, v.Rules...)
		i.Chains = append(i.Chains, v.Chains...)
		i.Objects = append(i.Objects, v.Objects...)
		i.Warnings = append(i.Warnings, v.Warnings...)
	}
	nftOK := false
	if data, e := run(ctx, "nft", "-j", "list", "ruleset"); e == nil {
		v, e := ParseNFT(data)
		add(v, "nftables", e)
		nftOK = e == nil
	} else {
		add(Inventory{}, "nftables", e)
	}
	for _, x := range []struct{ name, family string }{{"iptables", "ipv4"}, {"ip6tables", "ipv6"}} {
		// Explicit legacy binaries allow simultaneous legacy + nft rulesets.
		name := x.name + "-legacy-save"
		backend := "iptables-legacy"
		if tool(name) == "" {
			version, e := run(ctx, x.name, "--version")
			if e != nil {
				add(Inventory{}, x.name, e)
				continue
			}
			switch {
			case strings.Contains(string(version), "nf_tables"):
				if nftOK {
					continue
				}
				backend = "iptables-nft"
			case strings.Contains(string(version), "legacy"):
			default:
				add(Inventory{}, x.name, fmt.Errorf("unknown backend"))
				continue
			}
			name = x.name + "-save"
		}
		d, e := run(ctx, name, "-c")
		if e != nil {
			add(Inventory{}, name, e)
			continue
		}
		v, e := ParseIPTables(d, x.family, backend)
		add(v, name, e)
	}
	return i
}
func Demo() Inventory {
	i, _ := ParseIPTables([]byte("*filter\n:INPUT DROP [0:0]\n:OUTPUT ACCEPT [0:0]\n[120:8000] -A INPUT -m conntrack --ctstate ESTABLISHED,RELATED -j ACCEPT\n[50:3200] -A INPUT -i lo -j ACCEPT\n[12:800] -A INPUT -p tcp --dport 443 -j ACCEPT\n[0:0] -A INPUT -p tcp --dport 443 -j ACCEPT\nCOMMIT\n"), "ipv4", "demo")
	i.Sources = []string{"SYNTHETIC DEMO"}
	return i
}

// Tools uses the collector's fixed paths. It never executes a discovered utility.
func Tools() map[string]string {
	result := map[string]string{}
	for _, name := range []string{"nft", "iptables", "ip6tables", "iptables-save", "ip6tables-save", "iptables-legacy-save", "ip6tables-legacy-save", "ufw", "firewall-cmd", "systemd-run", "systemctl"} {
		result[name] = tool(name)
	}
	return result
}
