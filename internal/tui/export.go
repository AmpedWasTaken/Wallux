package tui

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/AmpedWasTaken/Wallux/internal/firewall"
)

// Exports are observations, deliberately distinct from snapshots and recovery data.
type report struct {
	View          string
	Demo          bool
	Filter, Scope string
	Warnings      []string
	Columns       []string
	Records       [][]string
}

func (s *state) report(marks map[ruleRef]bool) report {
	r := report{View: tabs[s.tab], Demo: s.demo, Filter: s.filter, Warnings: append([]string(nil), s.inv.Warnings...), Scope: "visible"}
	switch s.tab {
	case tabRules:
		r.Columns = []string{"backend", "family", "table", "chain", "position", "action", "identity", "raw"}
		rows := s.visibleRules()
		if len(marks) > 0 {
			r.Scope = "marked across all filters"
			r.Filter = ""
			rows = s.inv.Rules
		} else if s.chain != "" {
			r.Scope += " in " + s.chain
		}
		for _, v := range rows {
			if len(marks) > 0 && !marks[refOf(v)] {
				continue
			}
			r.Records = append(r.Records, []string{v.Backend, v.Family, v.Table, v.Chain, fmt.Sprint(v.Position), firewall.Explain(v).Action, v.Identity, v.Raw})
		}
	case tabEvents, tabHistory:
		r.Columns = []string{"timestamp", "source", "level", "title", "evidence"}
		for _, v := range s.timeline() {
			r.Records = append(r.Records, []string{v.At.Format(time.RFC3339Nano), v.Source, v.Level, v.Title, v.Evidence})
		}
	case tabConnections:
		r.Warnings = append(r.Warnings, s.host.SocketWarnings...)
		r.Columns = []string{"protocol", "local", "remote", "state", "process", "pid", "namespace", "address_interface", "sampled_at", "observed_since"}
		for _, v := range s.connections() {
			var at, since string
			if !s.socketAt.IsZero() {
				at = s.socketAt.Format(time.RFC3339Nano)
			}
			if !v.ObservedSince.IsZero() {
				since = v.ObservedSince.Format(time.RFC3339Nano)
			}
			r.Records = append(r.Records, []string{v.Protocol, v.Local, v.Remote, v.State, v.Process, v.PID, s.host.Namespace, v.AddressInterface, at, since})
		}
	case tabServices:
		r.Warnings = append(r.Warnings, s.host.SocketWarnings...)
		r.Warnings = append(r.Warnings, s.host.Warnings...)
		r.Columns = []string{"protocol", "address", "port", "binding", "process", "pid"}
		for _, v := range s.visibleSockets() {
			r.Records = append(r.Records, []string{v.Protocol, v.Address, fmt.Sprint(v.Port), v.Binding(), v.Process, v.PID})
		}
	case tabDoctor:
		r.Columns = []string{"id", "level", "title", "confidence", "evidence", "advice", "limitations", "context", "position"}
		for _, v := range s.visibleFindings() {
			r.Records = append(r.Records, []string{v.ID, v.Level, v.Title, v.Confidence, v.Evidence, v.Advice, v.Limit, v.Context, fmt.Sprint(v.Position)})
		}

	}
	return r
}

func (r report) write(w io.Writer, asCSV bool) error {
	if !asCSV {
		e := json.NewEncoder(w)
		e.SetIndent("", "  ")
		return e.Encode(r)
	}
	c := csv.NewWriter(w)
	if err := c.Write(append([]string{"demo", "scope", "warnings"}, r.Columns...)); err != nil {
		return err
	}
	for _, row := range r.Records {
		cells := append([]string{fmt.Sprint(r.Demo), r.Scope, strings.Join(r.Warnings, " | ")}, row...)
		for i, v := range cells {
			trimmed := strings.TrimSpace(v)
			if len(trimmed) > 0 && strings.ContainsAny(trimmed[:1], "=+-@") {
				cells[i] = "'" + v
			}
		}
		if err := c.Write(cells); err != nil {
			return err
		}
	}
	c.Flush()
	return c.Error()
}

func (r report) save(dir string, asCSV bool) (string, error) {
	if len(r.Records) == 0 {
		return "", fmt.Errorf("no matching records to export")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	if err := privateOwnedDir(dir); err != nil {
		return "", err
	}
	ext := ".json"
	if asCSV {
		ext = ".csv"
	}
	prefix := "wallux-"
	if r.Demo {
		prefix += "demo-"
	}
	f, err := os.CreateTemp(dir, prefix+strings.ToLower(r.View)+"-"+time.Now().Format("20060102-150405")+"-*"+ext)
	if err != nil {
		return "", err
	}
	err = r.write(f, asCSV)
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}

type exported string

func (m *app) exportCmd(asCSV bool) tea.Cmd {
	if m.exportPending || m.s.loading || m.s.chainPicker {
		return nil
	}
	switch m.s.tab {
	case tabRules, tabServices, tabDoctor, tabConnections, tabEvents, tabHistory:
	default:
		return nil
	}
	snapshot := m.s
	marks := make(map[ruleRef]bool, len(m.marks))
	for k, v := range m.marks {
		marks[k] = v
	}
	m.exportPending = true
	m.settingsNotice = "Exporting…"
	return func() tea.Msg {
		path, err := preferencesPath()
		if err == nil {
			path, err = snapshot.report(marks).save(filepath.Dir(path), asCSV)
		}
		if err != nil {
			return exported("Export failed · " + err.Error())
		}
		return exported("Saved " + path)
	}
}
