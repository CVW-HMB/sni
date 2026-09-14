//go:build !darwin

package power

// DisableAppNap is a no-op on platforms that do not have macOS App Nap.
func DisableAppNap(reason string) {}
