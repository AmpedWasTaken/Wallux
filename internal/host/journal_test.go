package host

import (
	"context"
	"testing"
	"time"
)

func TestJournalScopeAndRedaction(t *testing.T) {
	data := []byte(`{"__REALTIME_TIMESTAMP":"1000000","_COMM":"sshd","MESSAGE":"Failed password for demo user"}
{"__REALTIME_TIMESTAMP":"1011111","_COMM":"other","MESSAGE":"Failed password for demo user"}
{"__REALTIME_TIMESTAMP":"1200000","_TRANSPORT":"kernel","MESSAGE":"IN=x OUT= SRC=a DST=b"}
{"__REALTIME_TIMESTAMP":"1300000","_SYSTEMD_UNIT":"fail2ban.service","MESSAGE":"[fixture] Ban demo"}
{"__REALTIME_TIMESTAMP":"2000000","_COMM":"sshd","MESSAGE":"Accepted publickey for demo"}
`)
	a, b := time.Unix(1, 0), time.Unix(2, 0)
	events, err := parseJournal(data, a, b)
	if err != nil || len(events) != 3 || events[0].Title != "Authentication failure logged" || events[2].Source != "fail2ban" {
		t.Fatal(events, err)
	}
	if _, err := parseJournal(append(data, []byte("broken")...), a, b); err == nil {
		t.Fatal("missing error")
	}
	if _, err := parseJournal(make([]byte, maxJournalBytes+1), a, b); err == nil {
		t.Fatal("no size limit")
	}
	if _, err := ReadJournal(context.Background(), a, b.Add(time.Minute)); err == nil {
		t.Fatal("unbounded read")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := ReadJournal(ctx, a, b); err == nil {
		t.Fatal("uncancelled read")
	}
}
