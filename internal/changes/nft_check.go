package changes

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/AmpedWasTaken/Wallux/internal/firewall"
)

type obj = map[string]any

func typedRule(c firewall.Chain, s Spec) (obj, error) {
	match := func(left, right any) obj { return obj{"match": obj{"op": "==", "left": left, "right": right}} }
	payload := func(proto, field string) obj { return obj{"payload": obj{"protocol": proto, "field": field}} }
	if err := ValidateSpec(c, s); err != nil {
		return nil, err
	}
	// Avoid libnftables wildcard and set-reference interpretation in interface names.
	if strings.ContainsAny(s.Interface, "*@?[]") {
		return nil, fmt.Errorf("interface pattern not supported")
	}
	peer, _ := netip.ParsePrefix(s.Peer)
	family := "ip6"
	if peer.Addr().Is4() {
		family = "ip"
	}
	field, ifaceKey := "saddr", "iifname"
	if direction(c) == "output" {
		field, ifaceKey = "daddr", "oifname"
	}
	expr := []obj{}
	if s.Interface != "" {
		expr = append(expr, match(obj{"meta": obj{"key": ifaceKey}}, s.Interface))
	}
	expr = append(expr, match(payload(family, field), obj{"prefix": obj{"addr": peer.Addr().String(), "len": peer.Bits()}}))
	if s.Local != "" {
		local, _ := netip.ParsePrefix(s.Local)
		otherField := "daddr"
		if field == "daddr" {
			otherField = "saddr"
		}
		expr = append(expr, match(payload(family, otherField), obj{"prefix": obj{"addr": local.Addr().String(), "len": local.Bits()}}))
	}
	var port any = s.Port
	if s.PortEnd != 0 {
		port = obj{"range": []int{s.Port, s.PortEnd}}
	}
	expr = append(expr, match(payload(s.Protocol, "dport"), port))
	var verdict any
	if s.Action == "REJECT" {
		verdict = obj{}
	}
	expr = append(expr, obj{strings.ToLower(s.Action): verdict})
	return obj{"family": c.Family, "table": c.Table, "chain": c.Name, "expr": expr}, nil
}

// nftAppendJSON builds a structured check-only transaction from validated
// append operations. It never accepts raw nft commands or user-supplied scripts.
func nftAppendJSON(i firewall.Inventory, p Plan) ([]byte, error) {
	if err := p.Check(i); err != nil {
		return nil, err
	}
	if _, err := Build(i, p.Operations); err != nil {
		return nil, err
	}
	chains := map[Target]firewall.Chain{}
	for _, c := range i.Chains {
		chains[ChainTarget(c)] = c
	}
	commands := []obj{}
	for _, op := range p.Operations {
		if op.Target.Backend != "nftables" || op.Kind != "add" || op.Position != 0 {
			return nil, fmt.Errorf("backend check currently supports native nftables append plans only")
		}
		c, s := chains[op.Target], op.Spec
		rule, err := typedRule(c, s)
		if err != nil {
			return nil, err
		}
		commands = append(commands, obj{"add": obj{"rule": rule}})
	}
	return json.Marshal(obj{"nftables": commands})
}

// CheckDocument formats exactly the check-mode transaction, without
// invoking a utility or adding the live worker's transaction tags.
func CheckDocument(i firewall.Inventory, p Plan) (string, error) {
	data, err := checkJSON(i, p)
	if err != nil {
		return "", err
	}
	var formatted bytes.Buffer
	if err = json.Indent(&formatted, data, "", "  "); err != nil {
		return "", err
	}
	return formatted.String(), nil
}

// CheckNFT validates a typed native-nftables transaction with the local
// nft binary in check mode. It intentionally provides no write-mode API.
func CheckNFT(ctx context.Context, p Plan) error {
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	before := firewall.Collect(ctx)
	data, err := checkJSON(before, p)
	if err != nil {
		return err
	}
	path := ""
	for _, dir := range []string{"/usr/sbin", "/sbin", "/usr/bin", "/bin"} {
		candidate := filepath.Join(dir, "nft")
		if info, e := os.Stat(candidate); e == nil && info.Mode().IsRegular() && info.Mode().Perm()&0111 != 0 {
			path = candidate
			break
		}
	}
	if path == "" {
		return fmt.Errorf("nft executable unavailable")
	}
	cmd := exec.CommandContext(ctx, path, "--check", "--json", "--file", "-")
	cmd.Env = []string{"PATH=/usr/sbin:/usr/bin:/sbin:/bin", "LC_ALL=C"}
	cmd.Stdin = bytes.NewReader(data)
	cmd.Stdout = io.Discard
	var diagnostic boundedDiagnostic
	cmd.Stderr = &diagnostic
	if err = cmd.Run(); err != nil {
		return fmt.Errorf("nft check failed: %w: %s", err, diagnostic.data)
	}
	if err = p.Check(firewall.Collect(ctx)); err != nil {
		return err
	}
	return nil
}

type boundedDiagnostic struct{ data []byte }

func (b *boundedDiagnostic) Write(p []byte) (int, error) {
	n := len(p)
	if left := 4096 - len(b.data); left > 0 {
		b.data = append(b.data, p[:min(left, n)]...)
	}
	return n, nil
}
