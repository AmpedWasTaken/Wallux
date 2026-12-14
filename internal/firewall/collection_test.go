package firewall

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestMixedBackendCoverage(t *testing.T) {
	for _, tc := range []struct {
		name, version               string
		legacy, missingNFT, partial bool
		sources, rules              int
	}{
		{"native avoids nft duplicates", "nf_tables", false, false, false, 1, 1},
		{"native and explicit legacy", "", true, false, false, 3, 3},
		{"xtables nft fallback", "nf_tables", false, true, false, 2, 2},
		{"partial save retains earlier rows", "legacy", false, false, true, 1, 3},
		{"unknown frontend", "unknown", false, false, false, 1, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tool := func(name string) string {
				if tc.legacy {
					return "/test/" + name
				}
				return ""
			}
			run := func(ctx context.Context, name string, args ...string) ([]byte, error) {
				if name == "nft" {
					if tc.missingNFT {
						return nil, errors.New("nft unavailable")
					}
					return []byte(`{"nftables":[{"rule":{"family":"inet","table":"filter","chain":"input","expr":[{"accept":null}]}}]}`), nil
				}
				if strings.HasSuffix(name, "-save") {
					data := "*filter\n:INPUT ACCEPT [0:0]\n-A INPUT -j ACCEPT\n"
					if !tc.partial {
						data += "COMMIT\n"
					}
					return []byte(data), nil
				}
				return []byte("v1.8 (" + tc.version + ")"), nil
			}
			inv := collectWith(context.Background(), tool, run)
			if len(inv.Sources) != tc.sources || len(inv.Rules) != tc.rules || (len(inv.Warnings) > 0) != (tc.partial || tc.missingNFT || tc.version == "unknown") {
				t.Fatal(inv)
			}
			if tc.missingNFT && inv.Rules[0].Backend != "iptables-nft" {
				t.Fatal(inv.Rules[0])
			}
		})
	}
}
func TestUnavailableCollection(t *testing.T) {
	for _, reason := range []error{context.Canceled, context.DeadlineExceeded, errors.New("permission denied"), errors.New("utility missing")} {
		inv := collectWith(context.Background(), func(string) string { return "" }, func(_ context.Context, name string, _ ...string) ([]byte, error) {
			return nil, fmt.Errorf("%s: %w", name, reason)
		})
		if len(inv.Sources) != 0 || len(inv.Warnings) != 3 || len(inv.Rules) != 0 || !strings.Contains(inv.Warnings[0], reason.Error()) {
			t.Fatal(inv)
		}
	}
}
