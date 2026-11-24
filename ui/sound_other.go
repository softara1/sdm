//go:build !windows

package ui

// playCompletionSoundPlatform is a no-op off Windows: no system sound API
// is wired for other platforms, and the feature simply stays silent there.
func playCompletionSoundPlatform() {}
