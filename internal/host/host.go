package host

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Socket struct {
	Protocol, Address string
	Port              uint64
}
type Interface struct {
	Name                                   string
	RxBytes, TxBytes, RxPackets, TxPackets uint64
}
type State struct {
	Sockets    []Socket
	Interfaces []Interface
	Warnings   []string
}

func Read() State {
	var s State
	for _, proto := range []string{"tcp", "tcp6", "udp", "udp6"} {
		f, e := os.Open("/proc/net/" + proto)
		if e != nil {
			s.Warnings = append(s.Warnings, proto+": unavailable")
			continue
		}
		sc := bufio.NewScanner(f)
		sc.Scan()
		for sc.Scan() {
			a := strings.Fields(sc.Text())
			if len(a) < 4 {
				continue
			}
			if strings.HasPrefix(proto, "tcp") && a[3] != "0A" {
				continue
			}
			parts := strings.Split(a[1], ":")
			if len(parts) != 2 {
				continue
			}
			port, e := strconv.ParseUint(parts[1], 16, 16)
			if e != nil {
				continue
			}
			s.Sockets = append(s.Sockets, Socket{proto, parts[0], port})
		}
		if sc.Err() != nil {
			s.Warnings = append(s.Warnings, proto+": read incomplete")
		}
		f.Close()
	}
	f, e := os.Open("/proc/net/dev")
	if e != nil {
		s.Warnings = append(s.Warnings, "interfaces unavailable")
		return s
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
		}
	}
	if sc.Err() != nil {
		s.Warnings = append(s.Warnings, fmt.Sprint(sc.Err()))
	}
	return s
}
func Demo() State {
	return State{Sockets: []Socket{{"tcp", "00000000", 443}, {"tcp", "0100007F", 5432}}, Interfaces: []Interface{{"demo0", 1280000, 420000, 1500, 600}}}
}
