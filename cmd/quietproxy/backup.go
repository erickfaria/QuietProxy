package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Detect accidental edits, including syntactically valid changes to permissions.
// This is not authentication against an operator with write access to /data.
type record struct {
	Data   json.RawMessage `json:"data"`
	Digest string          `json:"sha256"`
}

func unpack(raw []byte, dst any) error {
	var r record
	if decode(bytes.NewReader(raw), &r) != nil || fmt.Sprintf("%x", sha256.Sum256(r.Data)) != r.Digest {
		return errors.New("invalid record checksum")
	}
	return decode(bytes.NewReader(r.Data), dst)
}

type archive struct {
	Version int
	Files   map[string]json.RawMessage
}

func validateRecord(name string, data []byte) error {
	stem, ok := strings.CutSuffix(name, ".json")
	kind, id, _ := strings.Cut(stem, "-")
	if ok && validID.MatchString(id) {
		switch kind {
		case "profile":
			var c config
			if unpack(data, &c) == nil && (&profile{id: id}).install(c, false) == nil {
				return nil
			}
		case "user":
			var a account
			if unpack(data, &a) == nil && len(a.Hash) == 32 && len(a.Salt) >= 16 && len(a.Profiles) > 0 {
				for _, pid := range a.Profiles {
					if !validID.MatchString(pid) {
						return errors.New("invalid profile grant")
					}
				}
				return nil
			}
		}
	}
	return errors.New("invalid backup entry")
}

const archiveLimit = 32 << 20

func export(dir string, accounts bool, out io.Writer) error {
	files, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	a := archive{1, map[string]json.RawMessage{}}
	for _, f := range files {
		name := f.Name()
		if !strings.HasPrefix(name, "profile-") && !(accounts && strings.HasPrefix(name, "user-")) {
			continue
		}
		if !f.Type().IsRegular() {
			return errors.New("unexpected data file")
		}
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return err
		}
		if err = validateRecord(name, b); err != nil {
			return err
		}
		a.Files[name] = b
	}
	b, err := json.Marshal(a)
	if err != nil || len(a.Files) == 0 || len(b) > archiveLimit {
		return errors.New("empty or oversized export")
	}
	_, err = out.Write(b)
	return err
}

func restore(dir string, input io.Reader) error {
	files, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	if len(files) != 0 {
		return errors.New("restore requires an empty data directory")
	}
	var a archive
	raw, err := io.ReadAll(io.LimitReader(input, archiveLimit+1))
	if err != nil || len(raw) > archiveLimit || decode(bytes.NewReader(raw), &a) != nil || a.Version != 1 || len(a.Files) == 0 {
		return errors.New("invalid archive")
	}
	for name, data := range a.Files {
		if err := validateRecord(name, data); err != nil {
			return err
		}
	}
	for name, data := range a.Files {
		if err := atomicJSON(filepath.Join(dir, name), data); err != nil {
			return err
		}
	}
	return nil
}
