//go:build windows
// +build windows

package detector

import (
	"fmt"
	"strings"

	"golang.org/x/sys/windows/registry"
)

// DetectWindowsRegistry checks Windows registry for installed AI tools
func DetectWindowsRegistry() []AIDetection {
	var detections []AIDetection
	
	// Check both 32-bit and 64-bit registry locations
	registryPaths := []string{
		`SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall`,
		`SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall`,
	}
	
	aiSoftware := map[string]string{
		"cursor":         "Cursor AI",
		"copilot":        "GitHub Copilot",
		"tabnine":        "Tabnine",
		"codeium":        "Codeium",
		"codewhisperer":  "Amazon CodeWhisperer",
		"visual studio code": "VS Code (may have AI extensions)",
		"microsoft 365":  "Microsoft 365 (may have Copilot)",
		"office":         "Microsoft Office (may have Copilot)",
		"sourcegraph":    "Sourcegraph Cody",
		"supermaven":     "Supermaven",
		"windsurf":       "Windsurf AI",
		"claude":         "Anthropic Claude",
		"chatgpt":        "ChatGPT",
	}
	
	for _, regPath := range registryPaths {
		key, err := registry.OpenKey(registry.LOCAL_MACHINE, regPath, registry.READ)
		if err != nil {
			continue
		}
		defer key.Close()
		
		subkeys, err := key.ReadSubKeyNames(0)
		if err != nil {
			continue
		}
		
		for _, subkeyName := range subkeys {
			subkey, err := registry.OpenKey(key, subkeyName, registry.READ)
			if err != nil {
				continue
			}
			
			displayName, _, err := subkey.GetStringValue("DisplayName")
			if err != nil {
				subkey.Close()
				continue
			}
			
			displayNameLower := strings.ToLower(displayName)
			for key, aiName := range aiSoftware {
				if strings.Contains(displayNameLower, key) {
					installLocation, _, _ := subkey.GetStringValue("InstallLocation")
					
					detections = append(detections, AIDetection{
						Name:       aiName,
						Type:       "registry",
						Location:   installLocation,
						Details:    fmt.Sprintf("Installed software: %s", displayName),
						Confidence: "high",
					})
					break
				}
			}
			
			subkey.Close()
		}
	}
	
	// Check for M365 Copilot specific registry keys
	m365CopilotPaths := []string{
		`SOFTWARE\Microsoft\Office\Copilot`,
		`SOFTWARE\Microsoft\Office\16.0\Common\ExperimentConfigs\Copilot`,
		`SOFTWARE\Microsoft\Office\ClickToRun\Configuration`,
		`SOFTWARE\Policies\Microsoft\Office\16.0\Common\Copilot`,
	}
	
	for _, regPath := range m365CopilotPaths {
		key, err := registry.OpenKey(registry.CURRENT_USER, regPath, registry.READ)
		if err != nil {
			// Try LOCAL_MACHINE if CURRENT_USER fails
			key, err = registry.OpenKey(registry.LOCAL_MACHINE, regPath, registry.READ)
			if err != nil {
				continue
			}
		}
		
		// If the key exists, it indicates M365 Copilot configuration
		detections = append(detections, AIDetection{
			Name:       "Microsoft 365 Copilot",
			Type:       "registry",
			Location:   regPath,
			Details:    "M365 Copilot registry configuration found",
			Confidence: "high",
		})
		
		key.Close()
	}
	
	// Check for Microsoft 365 Apps with Copilot licensing
	licensePaths := []string{
		`SOFTWARE\Microsoft\Office\16.0\Common\Licensing\LicensingNext`,
		`SOFTWARE\Microsoft\Office\ClickToRun\Configuration`,
	}
	
	for _, regPath := range licensePaths {
		key, err := registry.OpenKey(registry.CURRENT_USER, regPath, registry.READ)
		if err != nil {
			key, err = registry.OpenKey(registry.LOCAL_MACHINE, regPath, registry.READ)
			if err != nil {
				continue
			}
		}
		
		// Try to read license/configuration values
		names, err := key.ReadValueNames(0)
		if err == nil {
			for _, valueName := range names {
				valueNameLower := strings.ToLower(valueName)
				if strings.Contains(valueNameLower, "copilot") {
					value, _, _ := key.GetStringValue(valueName)
					detections = append(detections, AIDetection{
						Name:       "Microsoft 365 Copilot",
						Type:       "registry",
						Location:   fmt.Sprintf("%s\\%s", regPath, valueName),
						Details:    fmt.Sprintf("M365 Copilot license/config detected: %s", value),
						Confidence: "high",
					})
				}
			}
		}
		
		key.Close()
	}
	
	return detections
}

