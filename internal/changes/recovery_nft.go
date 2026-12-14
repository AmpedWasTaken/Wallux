package changes

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/AmpedWasTaken/Wallux/internal/firewall"
)

// Live writes are deliberately narrower than previews: only append operations
// in the operator-designated Wallux table. Never flush or restore the host ruleset.
// ManagedScope checks only the operation shape. It proves neither backend
// availability nor ownership. The worker independently repeats every check.
func ManagedScope(p Plan) error { return managedPlan(p) }
func managedPlan(p Plan) error {
	if len(p.Operations) == 0 || len(p.Operations) > 128 {
		return fmt.Errorf("empty or oversized plan")
	}
	for _, op := range p.Operations {
		if op.Kind != "add" || op.Position != 0 || op.Target.Backend != "nftables" || op.Target.Table != "wallux" {
			return fmt.Errorf("experimental apply supports append-only native nftables rules in the operator-owned wallux table")
		}
	}
	return nil
}
func trustedTool(name string) (string, error) {
	for _, dir := range []string{"/usr/sbin", "/sbin", "/usr/bin", "/bin"} {
		p := filepath.Join(dir, name)
		if info, err := os.Stat(p); err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0111 != 0 {
			return p, nil
		}
	}
	return "", fmt.Errorf("%s unavailable", name)
}

type cappedOutput struct{ bytes.Buffer }

func (b *cappedOutput) Write(p []byte) (int, error) {
	if len(p) > 32<<20-b.Len() {
		return 0, fmt.Errorf("nft output exceeds limit")
	}
	return b.Buffer.Write(p)
}
func nftCommand(ctx context.Context, data []byte, args ...string) ([]byte, error) {
	path, err := trustedTool("nft")
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Env = []string{"PATH=/usr/sbin:/usr/bin:/sbin:/bin", "LC_ALL=C"}
	if data != nil {
		cmd.Stdin = bytes.NewReader(data)
	}
	var out cappedOutput
	var diag boundedDiagnostic
	cmd.Stdout = &out
	cmd.Stderr = &diag
	if err = cmd.Run(); err != nil {
		return nil, fmt.Errorf("nft: %w: %s", err, diag.data)
	}
	return out.Bytes(), nil
}

type taggedRule struct {
	Family, Table, Chain, Comment string
	Handle                        uint64
}

func tagFor(id string, index int) string { return fmt.Sprintf("wallux:%s:%d", id, index) }
func taggedTransaction(inv firewall.Inventory, p Plan, id string) ([]byte, error) {
	if err := managedPlan(p); err != nil {
		return nil, err
	}
	if len(inv.Warnings) != 0 {
		return nil, fmt.Errorf("partial inventory: live changes refused")
	}
	data, err := nftAppendJSON(inv, p)
	if err != nil {
		return nil, err
	}
	var doc struct {
		NFT []struct {
			Add struct {
				Rule map[string]any `json:"rule"`
			} `json:"add"`
		} `json:"nftables"`
	}
	if err = json.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	for i := range doc.NFT {
		doc.NFT[i].Add.Rule["comment"] = tagFor(id, i)
	}
	return json.Marshal(doc)
}
func taggedRules(ctx context.Context, p Plan, id string) ([]taggedRule, error) {
	data, err := nftCommand(ctx, nil, "-j", "-a", "list", "ruleset")
	if err != nil {
		return nil, err
	}
	return parseTagged(data, p, id)
}
func parseTagged(data []byte, p Plan, id string) ([]taggedRule, error) {
	var doc struct {
		NFT []struct {
			Rule *taggedRule `json:"rule"`
		} `json:"nftables"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	if doc.NFT == nil {
		return nil, fmt.Errorf("missing nft inventory")
	}
	expected := map[string]Target{}
	for i, op := range p.Operations {
		expected[tagFor(id, i)] = op.Target
	}
	seen := map[string]bool{}
	var out []taggedRule
	for _, entry := range doc.NFT {
		r := entry.Rule
		if r == nil || !strings.HasPrefix(r.Comment, "wallux:"+id+":") {
			continue
		}
		target, ok := expected[r.Comment]
		if !ok || seen[r.Comment] || r.Handle == 0 || r.Family != target.Family || r.Table != target.Table || r.Chain != target.Chain {
			return nil, fmt.Errorf("transaction tag ambiguous or moved; manual recovery required")
		}
		seen[r.Comment] = true
		out = append(out, *r)
	}
	return out, nil
}
func rollbackTagged(ctx context.Context, p Plan, id string) error {
	if err := managedPlan(p); err != nil {
		return err
	}
	rows, err := taggedRules(ctx, p, id)
	if err != nil {
		return err
	}
	if len(rows) > 0 {
		type obj = map[string]any
		commands := []obj{}
		for _, r := range rows {
			commands = append(commands, obj{"delete": obj{"rule": obj{"family": r.Family, "table": r.Table, "chain": r.Chain, "handle": r.Handle}}})
		}
		data, err := json.Marshal(obj{"nftables": commands})
		if err != nil {
			return err
		}
		if _, err = nftCommand(ctx, data, "--check", "--json", "--file", "-"); err != nil {
			return err
		}
		if _, err = nftCommand(ctx, data, "--json", "--file", "-"); err != nil {
			return err
		}
	}
	rows, err = taggedRules(ctx, p, id)
	if err != nil {
		return err
	}
	if len(rows) != 0 {
		return fmt.Errorf("tagged rules remain after rollback")
	}
	return nil
}
func verifyTagged(ctx context.Context, p Plan, id string) error {
	rows, err := taggedRules(ctx, p, id)
	if err != nil {
		return err
	}
	if len(rows) != len(p.Operations) {
		return fmt.Errorf("not all transaction rules were observed")
	}
	inv := firewall.Collect(ctx)
	expected := map[string]bool{}
	for i := range p.Operations {
		expected[tagFor(id, i)] = true
	}
	kept := make([]firewall.Rule, 0, len(inv.Rules))
	count := 0
	for _, r := range inv.Rules {
		var raw struct{ Comment string }
		if r.Backend == "nftables" && json.Unmarshal([]byte(r.Raw), &raw) == nil && expected[raw.Comment] {
			count++
			continue
		}
		kept = append(kept, r)
	}
	if count != len(p.Operations) {
		return fmt.Errorf("transaction inventory incomplete")
	}
	inv.Rules = kept
	return p.Check(inv)
}

// Reject restrictive changes touching any observed local socket port, even if
// the peer CIDR appears disjoint. Deny output restrictions entirely in v1.
func managementGuard(p Plan) error {
	for _, op := range p.Operations {
		if op.Spec.Action == "ACCEPT" {
			continue
		}
		if op.Spec.Action != "DROP" && op.Spec.Action != "REJECT" {
			return fmt.Errorf("unsupported verdict")
		}
		// The actual hook is checked against freshly collected chain metadata below.
		for _, chain := range p.Chains {
			if chain.Target == op.Target && chain.Policy == "" {
				return fmt.Errorf("unknown chain policy")
			}
		}
		for _, suffix := range []string{op.Spec.Protocol, op.Spec.Protocol + "6"} {
			f, err := os.Open("/proc/net/" + suffix)
			if err != nil {
				return fmt.Errorf("management guard: %w", err)
			}
			data, err := io.ReadAll(io.LimitReader(f, 8<<20+1))
			f.Close()
			if err != nil || len(data) > 8<<20 {
				return fmt.Errorf("management socket inventory unavailable")
			}
			if err = guardSocketPorts(data, op.Spec); err != nil {
				return err
			}
		}
	}
	return nil
}
