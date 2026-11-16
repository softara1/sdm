package engine

import (
	"path/filepath"
	"strings"
)

// reservedDestinationLocked accounts for rows not yet represented on disk.
// Call under m.mu, matching addFull's name selection and registration. Compare
// case-insensitively even in non-Windows tests: shipping Windows destinations
// must never reserve Same.zip and same.zip for different downloads.
func (m *Manager) reservedDestinationLocked(dir, name string) bool {
	target, _ := filepath.Abs(filepath.Join(dir, name))
	candidates := []string{target, target + ".mnz.part", target + ".mnz.part.json"}
	for _, d := range m.list {
		d.mu.Lock()
		other, _ := filepath.Abs(filepath.Join(d.Dir, d.Filename))
		d.mu.Unlock()
		for _, a := range candidates {
			for _, b := range []string{other, other + ".mnz.part", other + ".mnz.part.json"} {
				if strings.EqualFold(a, b) {
					return true
				}
			}
		}
	}
	return false
}
