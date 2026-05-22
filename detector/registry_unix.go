//go:build !windows
// +build !windows

package detector

// DetectWindowsRegistry is a no-op on non-Windows systems
func DetectWindowsRegistry() []AIDetection {
	return []AIDetection{}
}

