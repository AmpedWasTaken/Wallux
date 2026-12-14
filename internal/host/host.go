package host

import (
	"bufio"
	"context"
	"fmt"
	"io"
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
	RxErrors, TxErrors, RxDrops, TxDrops   uint64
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
	f, e := os.Open("/proc/net/dev")
	if e != nil {
		return nil, append(warnings, "Interface counters unavailable: "+e.Error())
	}
	defer f.Close()
	return parseInterfaces(f, warnings)
}

func parseInterfaces(r io.Reader, warnings []string) ([]Interface, []string) {
	s := State{Warnings: warnings}
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		name, line, ok := strings.Cut(sc.Text(), ":")
		if !ok {
			if !strings.Contains(sc.Text(), "|") {
				s.Warnings = append(s.Warnings, "Malformed interface record")
			}
			continue
		}
		name = strings.TrimSpace(name)
		a := strings.Fields(line)
		if len(a) < 16 || name == "" {
			s.Warnings = append(s.Warnings, "Incomplete interface counters: "+name)
			continue
		}
		var values [8]uint64
		valid := true
		for j, k := range []int{0, 8, 1, 9, 2, 10, 3, 11} {
			v, e := strconv.ParseUint(a[k], 10, 64)
			if e != nil {
				valid = false
				break
			}
			values[j] = v
		}
		if valid {
			s.Interfaces = append(s.Interfaces, Interface{
				Name: name, RxBytes: values[0], TxBytes: values[1], RxPackets: values[2], TxPackets: values[3],
				RxErrors: values[4], TxErrors: values[5], RxDrops: values[6], TxDrops: values[7],
			})
		} else {
			s.Warnings = append(s.Warnings, "Invalid interface counters: "+name)
		}
	}
	if sc.Err() != nil {
		s.Warnings = append(s.Warnings, fmt.Sprint(sc.Err()))
	}
	if len(s.Interfaces) == 0 && len(s.Warnings) == len(warnings) {
		s.Warnings = append(s.Warnings, "No interface counters found")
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
		Sockets: []Socket{{Protocol: "tcp", Address: "0.0.0.0", Port: 443, Process: "demo-web", PID: "401"}, {Protocol: "tcp", Address: "127.0.0.1", Port: 5432, Process: "demo-db", PID: "402"}}, Interfaces: []Interface{{Name: "demo0", RxBytes: 1280000, TxBytes: 420000, RxPackets: 1500, TxPackets: 600}}}
}
