package host

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Socket struct {
	Protocol, Address string
	Port              uint64
	Process, PID      string
	inode             string
}
type Interface struct {
	Name                                   string
	RxBytes, TxBytes, RxPackets, TxPackets uint64
}
type State struct {
	Hostname, OS, Namespace string
	Connections             []Connection
	SocketWarnings          []string
	Links                   []Link
	Sockets                 []Socket
	Interfaces              []Interface
	Warnings                []string
}

func Read() State { return ReadContext(context.Background()) }
func ReadContext(ctx context.Context) State {
	s := ReadSockets(ctx)
	s.Hostname, _ = os.Hostname()
	s.OS = operatingSystem()
	s.Links, s.Warnings = readLinks(s.Warnings)
	s.Interfaces, s.Warnings = readInterfaces(s.Warnings)
	return s
}

// ReadInterfaces samples only local interface counters.
func ReadInterfaces() ([]Interface, []string) {
	return readInterfaces(nil)
}

func readInterfaces(warnings []string) ([]Interface, []string) {
	var s State
	s.Warnings = warnings
	f, e := os.Open("/proc/net/dev")
	if e != nil {
		s.Warnings = append(s.Warnings, "interfaces unavailable")
		return nil, s.Warnings
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		name, line, ok := strings.Cut(sc.Text(), ":")
		if !ok {
			continue
		}
		a := strings.Fields(line)
		if len(a) < 16 {
			s.Warnings = append(s.Warnings, "Incomplete interface counters: "+name)
			continue
		}
		var values [4]uint64
		valid := true
		for j, k := range []int{0, 8, 1, 9} {
			v, e := strconv.ParseUint(a[k], 10, 64)
			if e != nil {
				valid = false
				break
			}
			values[j] = v
		}
		if valid {
			s.Interfaces = append(s.Interfaces, Interface{strings.TrimSpace(name), values[0], values[1], values[2], values[3]})
		} else {
			s.Warnings = append(s.Warnings, "Invalid interface counters: "+name)
		}
	}
	if sc.Err() != nil {
		s.Warnings = append(s.Warnings, fmt.Sprint(sc.Err()))
	}
	return s.Interfaces, s.Warnings
}

func Demo() State {
	return State{Hostname: "demo-host", OS: "Linux (synthetic)", Namespace: "demo",
		Connections: []Connection{
			{Protocol: "tcp", Local: "192.0.2.10:443", Remote: "198.51.100.8:51082", State: "ESTABLISHED", Process: "demo-web", PID: "401"},
			{Protocol: "tcp", Local: "192.0.2.10:443", Remote: "203.0.113.5:47220", State: "TIME_WAIT"},
			{Protocol: "tcp6", Local: "[2001:db8::1]:22", Remote: "[2001:db8::2]:43300", State: "ESTABLISHED", Process: "demo-ssh", PID: "902"},
		},
		Sockets: []Socket{{Protocol: "tcp", Address: "0.0.0.0", Port: 443, Process: "demo-web", PID: "401"}, {Protocol: "tcp", Address: "127.0.0.1", Port: 5432, Process: "demo-db", PID: "402"}}, Interfaces: []Interface{{"demo0", 1280000, 420000, 1500, 600}}}
}
