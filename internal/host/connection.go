package host

import (
	"net/netip"
	"time"
)

// Matching the exact local address is evidence of an assignment only.
// It cannot identify the packet path or a bound device.
func (s *State) matchLocalAddresses() {
	if len(s.Warnings) != 0 {
		return
	}
	names := map[netip.Addr]string{}
	for _, l := range s.Links {
		for _, v := range l.Addresses {
			prefix, err := netip.ParsePrefix(v)
			if err != nil {
				continue
			}
			ip := prefix.Addr().Unmap()
			if name, ok := names[ip]; ok && name != l.Name {
				names[ip] = ""
			} else {
				names[ip] = l.Name
			}
		}
	}
	for i, c := range s.Connections {
		ep, err := netip.ParseAddrPort(c.Local)
		if err == nil && !ep.Addr().Unmap().IsUnspecified() {
			s.Connections[i].AddressInterface = names[ep.Addr().Unmap()]
		}
	}
}

// TrackConnections annotates a fresh sample before delivery. Only carry
// observations between adjacent polls in the same known network namespace.
// Reuse and transitions between polls cannot be excluded.
func (s *State) TrackConnections(previous State, sampled, now time.Time) {
	if sampled.IsZero() || !now.After(sampled) || now.Sub(sampled) > 8*time.Second || s.Namespace == "" || s.Namespace != previous.Namespace {
		return
	}
	type key struct{ protocol, local, remote, inode string }
	observed := make(map[key]time.Time, len(previous.Connections))
	for _, c := range previous.Connections {
		if c.inode == "" || c.inode == "0" {
			continue
		}
		t := c.ObservedSince
		if t.IsZero() {
			t = sampled
		}
		observed[key{c.Protocol, c.Local, c.Remote, c.inode}] = t
	}
	for i, c := range s.Connections {
		s.Connections[i].ObservedSince = observed[key{c.Protocol, c.Local, c.Remote, c.inode}]
	}
}
