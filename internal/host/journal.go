package host

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// JournalEvent intentionally excludes the original message, names and endpoints.
// An entry is evidence that a local source logged something, never a verdict.
type JournalEvent struct {
	At            time.Time
	Source, Title string
}

type journalRecord struct {
	Micros    string `json:"__REALTIME_TIMESTAMP"`
	Comm      string `json:"_COMM"`
	Transport string `json:"_TRANSPORT"`
	Unit      string `json:"_SYSTEMD_UNIT"`
	Message   string `json:"MESSAGE"`
}

func (r journalRecord) classify() (string, string) {
	switch {
	case r.Comm == "sshd" || r.Comm == "sshd-session":
		switch {
		case strings.HasPrefix(r.Message, "Failed password "), strings.HasPrefix(r.Message, "Failed publickey "):
			return "sshd", "Authentication failure logged"
		case strings.HasPrefix(r.Message, "Accepted password "), strings.HasPrefix(r.Message, "Accepted publickey "):
			return "sshd", "Authentication accepted by sshd"
		}
	case r.Unit == "fail2ban.service":
		if strings.Contains(r.Message, "] Ban ") {
			return "fail2ban", "Ban entry logged"
		}
		if strings.Contains(r.Message, "] Unban ") {
			return "fail2ban", "Unban entry logged"
		}
	case r.Transport == "kernel" && strings.Contains(r.Message, "IN=") && strings.Contains(r.Message, "OUT=") && strings.Contains(r.Message, "SRC=") && strings.Contains(r.Message, "DST="):
		return "kernel", "Packet log entry"
	}
	return "", ""
}

const maxJournalBytes = 1 << 20

func parseJournal(data []byte, start, end time.Time) ([]JournalEvent, error) {
	if len(data) > maxJournalBytes {
		return nil, fmt.Errorf("journal byte limit exceeded")
	}
	sc := bufio.NewScanner(bytes.NewReader(data))
	var events []JournalEvent
	count, bad := 0, 0
	for sc.Scan() {
		count++
		if count > 128 {
			break
		}
		var record journalRecord
		if err := json.Unmarshal(sc.Bytes(), &record); err != nil {
			bad++
			continue
		}
		micros, err := strconv.ParseInt(record.Micros, 10, 64)
		if err != nil {
			bad++
			continue
		}
		at := time.UnixMicro(micros)
		if at.Before(start) || !at.Before(end) {
			continue
		}
		source, title := record.classify()
		if source != "" {
			events = append(events, JournalEvent{at, source, title})
		}
	}
	if err := sc.Err(); err != nil {
		return events, fmt.Errorf("journal read incomplete: %w", err)
	}
	if count >= 128 {
		return events, fmt.Errorf("journal sample capped at 128 records")
	}
	if bad > 0 {
		return events, fmt.Errorf("skipped %d unreadable journal records", bad)
	}
	return events, nil
}

// ReadJournal is opt-in. Restrict each read to the current boot and a closed
// time window. The caller advances by whole seconds to avoid double counting.
func ReadJournal(ctx context.Context, start, end time.Time) ([]JournalEvent, error) {
	if start.Nanosecond() != 0 || end.Nanosecond() != 0 || !start.Before(end) || end.Sub(start) > time.Minute {
		return nil, fmt.Errorf("invalid journal window")
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/usr/bin/journalctl", "--no-pager", "--boot=0", "--output=json", "--lines=128", "--since=@"+strconv.FormatInt(start.Unix(), 10), "--until=@"+strconv.FormatInt(end.Unix(), 10), "_COMM=sshd", "+", "_COMM=sshd-session", "+", "_SYSTEMD_UNIT=fail2ban.service", "+", "_TRANSPORT=kernel")
	cmd.Env = []string{"LC_ALL=C", "PATH=/usr/bin:/bin"}
	cmd.WaitDelay = time.Second
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err = cmd.Start(); err != nil {
		return nil, err
	}
	data, err := io.ReadAll(io.LimitReader(pipe, maxJournalBytes+1))
	if len(data) > maxJournalBytes || err != nil {
		cancel()
	}
	wait := cmd.Wait()
	if err != nil {
		return nil, err
	}
	if len(data) > maxJournalBytes {
		return nil, fmt.Errorf("journal byte limit exceeded")
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if wait != nil {
		return nil, fmt.Errorf("journal unavailable, check permissions (%w)", wait)
	}
	return parseJournal(data, start, end)
}
