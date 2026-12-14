package snapshot

import (
	"crypto/rand"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"syscall"
	"time"

	"github.com/AmpedWasTaken/Wallux/internal/firewall"
)

// Archive holds explicitly saved observations. It never restores firewall
// state and never deletes older observations to make room.
type Archive struct {
	Dir string
}

const ArchiveLimit = 32

var archiveName = regexp.MustCompile(`^[0-9]{8}T[0-9]{6}\.[0-9]{9}Z-[0-9a-f]{16}\.json$`)

type Entry struct {
	ID, Label, Integrity string
	Created              time.Time
	Rules, Chains        int
	Error                string
}

func private(info os.FileInfo, directory bool) bool {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat.Uid != uint32(os.Geteuid()) || info.Mode().Perm()&0077 != 0 {
		return false
	}
	if directory {
		return info.IsDir()
	}
	return info.Mode().IsRegular()
}

func (a Archive) directory() (*os.File, error) {
	f, err := os.OpenFile(a.Dir, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_DIRECTORY, 0)
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err != nil || !private(info, true) {
		f.Close()
		return nil, fmt.Errorf("unsafe history directory")
	}
	return f, nil
}

func (a Archive) ids() ([]string, error) {
	f, err := a.directory()
	if err != nil {
		return nil, err
	}
	defer f.Close()
	// Bound traversal even if the directory contains unrelated files.
	names, err := f.Readdirnames(129)
	if err != nil && err != io.EOF {
		return nil, err
	}
	if len(names) >= 129 {
		return nil, fmt.Errorf("history directory contains too many entries")
	}
	var ids []string
	for _, name := range names {
		if archiveName.MatchString(name) {
			ids = append(ids, name)
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(ids)))
	if len(ids) > ArchiveLimit {
		return nil, fmt.Errorf("history exceeds %d snapshots; move older files to a private backup", ArchiveLimit)
	}
	return ids, nil
}

func (a Archive) Save(inv firewall.Inventory, label string, recovery []RecoveryObservation) (string, error) {
	if len(inv.Sources) == 0 || len(inv.Warnings) != 0 {
		return "", fmt.Errorf("complete inventory required to save history")
	}
	if err := os.Mkdir(a.Dir, 0700); err != nil && !os.IsExist(err) {
		return "", err
	}
	ids, err := a.ids()
	if err != nil {
		return "", err
	}
	if len(ids) >= ArchiveLimit {
		return "", fmt.Errorf("history is full; move older files to a private backup")
	}
	var nonce [8]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return "", err
	}
	id := fmt.Sprintf("%s-%x.json", time.Now().UTC().Format("20060102T150405.000000000Z"), nonce)
	if err := SaveRecorded(filepath.Join(a.Dir, id), inv, label, recovery); err != nil {
		return "", err
	}
	return id, nil
}

func (a Archive) Open(id string) (Snapshot, error) {
	if !archiveName.MatchString(id) {
		return Snapshot{}, fmt.Errorf("invalid history snapshot ID")
	}
	dir, err := a.directory()
	if err != nil {
		return Snapshot{}, err
	}
	defer dir.Close()
	path := filepath.Join(a.Dir, id)
	info, err := os.Lstat(path)
	if err != nil {
		return Snapshot{}, err
	}
	if !private(info, false) {
		return Snapshot{}, fmt.Errorf("unsafe history snapshot")
	}
	return Load(path)
}

// List reports damaged entries individually, without hiding valid snapshots.
// A missing archive is an empty history; merely listing creates no files.
func (a Archive) List() ([]Entry, error) {
	ids, err := a.ids()
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Entry
	for _, id := range ids {
		e := Entry{ID: id}
		s, err := a.Open(id)
		if err != nil {
			e.Error = err.Error()
		} else {
			e.Label, e.Created, e.Integrity = s.Label, s.Created, s.Integrity()
			e.Rules, e.Chains = len(s.Inventory.Rules), len(s.Inventory.Chains)
		}
		out = append(out, e)
	}
	return out, nil
}
