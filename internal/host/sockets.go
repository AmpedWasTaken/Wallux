package host

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"time"
)

type Connection struct {
	Protocol, Local, Remote, State, Process, PID string
	AddressInterface                             string    `json:",omitempty"`
	ObservedSince                                time.Time `json:",omitzero"`
	inode                                        string
}
type Link struct {
	Name, Flags string
	MTU         int
	Addresses   []string
}

func readLinks(warnings []string) ([]Link, []string) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, append(warnings, "Interface metadata unavailable")
	}
	var out []Link
	for _, iface := range interfaces {
		l := Link{Name: iface.Name, MTU: iface.MTU, Flags: iface.Flags.String()}
		addrs, err := iface.Addrs()
		if err != nil {
			warnings = append(warnings, iface.Name+": addresses unavailable")
		}
		for _, a := range addrs {
			l.Addresses = append(l.Addresses, a.String())
		}
		out = append(out, l)
	}
	return out, warnings
}
func operatingSystem() string {
	f, err := os.Open("/etc/os-release")
	if err == nil {
		defer f.Close()
		sc := bufio.NewScanner(io.LimitReader(f, 65536))
		for sc.Scan() {
			if name, ok := strings.CutPrefix(sc.Text(), "PRETTY_NAME="); ok {
				return strings.Trim(name, "\"'")
			}
		}
	}
	return "Linux (distribution unknown)"
}

var tcpStates = map[string]string{"01": "ESTABLISHED", "02": "SYN_SENT", "03": "SYN_RECV", "04": "FIN_WAIT1", "05": "FIN_WAIT2", "06": "TIME_WAIT", "07": "CLOSE", "08": "CLOSE_WAIT", "09": "LAST_ACK", "0A": "LISTEN", "0B": "CLOSING", "0C": "NEW_SYN_RECV"}

func endpoint(raw string, ipv6 bool) (netip.AddrPort, bool) {
	addr, port, ok := strings.Cut(raw, ":")
	if !ok || len(port) != 4 || (ipv6 && len(addr) != 32) || (!ipv6 && len(addr) != 8) {
		return netip.AddrPort{}, false
	}
	ip, ok := DecodeAddress(addr)
	if !ok {
		return netip.AddrPort{}, false
	}
	n, err := strconv.ParseUint(port, 16, 16)
	a, e := netip.ParseAddr(ip)
	return netip.AddrPortFrom(a, uint16(n)), e == nil && err == nil
}

const socketLimit = 32768

func (s *State) readSocketTable(ctx context.Context, proto string, r io.Reader) error {
	sc := bufio.NewScanner(r)
	if !sc.Scan() || !strings.Contains(sc.Text(), "local_address") {
		return fmt.Errorf("missing socket header")
	}
	invalid := 0
	for sc.Scan() {
		if err := ctx.Err(); err != nil {
			return err
		}
		if len(s.Sockets)+len(s.Connections) >= socketLimit {
			return fmt.Errorf("record limit reached")
		}
		a := strings.Fields(sc.Text())
		if len(a) < 10 {
			invalid++
			continue
		}
		ipv6 := strings.HasSuffix(proto, "6")
		local, ok := endpoint(a[1], ipv6)
		remote, valid := endpoint(a[2], ipv6)
		if !ok || !valid {
			invalid++
			continue
		}
		udp := strings.HasPrefix(proto, "udp")
		if (!udp && a[3] == "0A") || (udp && remote.Port() == 0 && remote.Addr().IsUnspecified()) {
			s.Sockets = append(s.Sockets, Socket{Protocol: proto, Address: local.Addr().String(), Port: uint64(local.Port()), inode: a[9]})
			continue
		}
		state := tcpStates[a[3]]
		if state == "" {
			state = "UNKNOWN (" + a[3] + ")"
		}
		if udp {
			state = "UDP_PEER"
		}
		s.Connections = append(s.Connections, Connection{Protocol: proto, Local: local.String(), Remote: remote.String(), State: state, inode: a[9]})
	}
	if err := sc.Err(); err != nil {
		return err
	}
	if invalid != 0 {
		return fmt.Errorf("%d malformed socket records", invalid)
	}
	return nil
}

// Attribution is a bounded, best-effort correlation with visible local processes.
// A descriptor may be shared or disappear between reads. Never infer ownership.
func (s *State) attribute(ctx context.Context) {
	type process struct{ pid, name string }
	wanted := map[string]process{}
	for _, v := range s.Sockets {
		wanted[v.inode] = process{}
	}
	for _, v := range s.Connections {
		wanted[v.inode] = process{}
	}
	delete(wanted, "0")
	if len(wanted) == 0 {
		return
	}
	dir, err := os.Open("/proc")
	if err != nil {
		s.SocketWarnings = append(s.SocketWarnings, "Process attribution unavailable")
		return
	}
	defer dir.Close()
	remaining := 24000
	partial := false
	for remaining > 0 && ctx.Err() == nil {
		names, err := dir.Readdirnames(128)
		if err == io.EOF {
			break
		}
		if err != nil {
			partial = true
			break
		}
		for _, pid := range names {
			if _, e := strconv.Atoi(pid); e != nil {
				continue
			}
			if ctx.Err() != nil || remaining == 0 {
				break
			}
			base := "/proc/" + pid + "/"
			d, e := os.Open(base + "fd")
			if e != nil {
				if os.IsPermission(e) {
					partial = true
				}
				continue
			}
			fds, e := d.Readdirnames(min(remaining, 2048))
			d.Close()
			if e != nil && e != io.EOF || len(fds) == 2048 {
				partial = true
			}
			remaining -= len(fds)
			name := ""
			for _, fd := range fds {
				if ctx.Err() != nil {
					break
				}
				target, e := os.Readlink(base + "fd/" + fd)
				if e != nil || !strings.HasPrefix(target, "socket:[") {
					continue
				}
				inode := strings.TrimSuffix(strings.TrimPrefix(target, "socket:["), "]")
				if old, ok := wanted[inode]; !ok || old.pid != "" {
					continue
				}
				if name == "" {
					b, _ := os.ReadFile(base + "comm")
					name = strings.TrimSpace(string(b))
				}
				wanted[inode] = process{pid, name}
			}
		}
	}
	if partial || remaining == 0 || ctx.Err() != nil {
		s.SocketWarnings = append(s.SocketWarnings, "Process attribution partial (permissions or collection budget)")
	}
	for i, v := range s.Connections {
		p := wanted[v.inode]
		s.Connections[i].Process, s.Connections[i].PID = p.name, p.pid
	}
	for i, v := range s.Sockets {
		p := wanted[v.inode]
		s.Sockets[i].Process, s.Sockets[i].PID = p.name, p.pid
	}
}

func ReadSockets(ctx context.Context) State {
	var s State
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	s.Namespace, _ = os.Readlink("/proc/self/ns/net")
	for _, proto := range []string{"tcp", "tcp6", "udp", "udp6"} {
		if ctx.Err() != nil {
			s.SocketWarnings = append(s.SocketWarnings, "Socket collection interrupted")
			break
		}
		f, e := os.Open("/proc/net/" + proto)
		if e == nil {
			e = s.readSocketTable(ctx, proto, f)
			f.Close()
		}
		if e != nil {
			s.SocketWarnings = append(s.SocketWarnings, proto+": "+e.Error())
		}
	}
	s.attribute(ctx)
	s.Links, s.Warnings = readLinks(s.Warnings)
	s.matchLocalAddresses()
	s.SocketWarnings = append(s.SocketWarnings, s.Warnings...)
	s.Warnings = nil
	return s
}
func (s Socket) Binding() string {
	addr, err := netip.ParseAddr(s.Address)
	if err != nil {
		return "Unknown"
	}
	if addr.Unmap().IsLoopback() {
		return "Loopback"
	}
	if addr.IsUnspecified() {
		return "Wildcard"
	}
	return "Specific address"
}
