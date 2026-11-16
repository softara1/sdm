package engine

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

var (
	ErrChecksumIncomplete = errors.New("checksum requires a completed download")
	ErrChecksumChanged    = errors.New("file changed during checksum")
	ErrChecksumInvalid    = errors.New("expected SHA-256 must contain exactly 64 hexadecimal characters")
)

// NormalizeSHA256 accepts surrounding whitespace and uppercase hex only.
// Filenames, shell output, URLs and separators are not silently stripped.
func NormalizeSHA256(s string) (string, error) {
	s = strings.TrimSpace(s)
	if len(s) != 64 {
		return "", ErrChecksumInvalid
	}
	if _, err := hex.DecodeString(s); err != nil {
		return "", ErrChecksumInvalid
	}
	return strings.ToLower(s), nil
}

// HashCompleted reads local bytes only. It neither executes nor uploads the
// file. The caller runs this potentially slow operation off the UI thread.
// Progress callbacks run synchronously, without manager/download locks held.
func (m *Manager) HashCompleted(ctx context.Context, id string, progress func(int64, int64)) (string, error) {
	m.mu.Lock()
	d := m.byID[id]
	m.mu.Unlock()
	if d == nil {
		return "", errors.New("download not found")
	}
	d.mu.Lock()
	status, size, path := d.Status, d.Size, filepath.Join(d.Dir, d.Filename)
	d.mu.Unlock()
	if status != StatusDone {
		return "", ErrChecksumIncomplete
	}
	sum, err := hashStableFile(ctx, path, size, progress)
	if err != nil {
		return "", err
	}
	m.mu.Lock()
	same := m.byID[id] == d
	m.mu.Unlock()
	d.mu.Lock()
	valid := same && d.Status == StatusDone && d.Size == size && filepath.Join(d.Dir, d.Filename) == path
	d.mu.Unlock()
	if !valid {
		return "", ErrChecksumChanged
	}
	return sum, nil
}

func hashStableFile(ctx context.Context, path string, expectedSize int64, progress func(int64, int64)) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	initial, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	// Do not follow symlinks to an unrelated file or read devices/pipes.
	if !initial.Mode().IsRegular() {
		return "", errors.New("checksum requires a regular local file")
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil {
		return "", err
	}
	if !os.SameFile(initial, opened) || (expectedSize >= 0 && opened.Size() != expectedSize) {
		return "", ErrChecksumChanged
	}
	hash := sha256.New()
	buf := make([]byte, 256*1024)
	var read int64
	for {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		n, e := f.Read(buf)
		if n > 0 {
			_, _ = hash.Write(buf[:n])
			read += int64(n)
			if progress != nil {
				progress(read, opened.Size())
			}
		}
		if e == io.EOF {
			break
		}
		if e != nil {
			return "", e
		}
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	after, err := f.Stat()
	if err != nil {
		return "", err
	}
	current, err := os.Lstat(path)
	if err != nil {
		return "", ErrChecksumChanged
	}
	if !current.Mode().IsRegular() || !os.SameFile(opened, current) || read != opened.Size() || after.Size() != opened.Size() || current.Size() != opened.Size() || !after.ModTime().Equal(opened.ModTime()) || !current.ModTime().Equal(opened.ModTime()) {
		return "", ErrChecksumChanged
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}
