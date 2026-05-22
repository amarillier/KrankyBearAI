package detector

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/shirou/gopsutil/v3/process"
)

// AIDetection represents a detected AI agent
type AIDetection struct {
	Name        string   `json:"name"`
	Type        string   `json:"type"` // "extension", "process", "config", "registry"
	Location    string   `json:"location"`
	Details     string   `json:"details"`
	Confidence  string   `json:"confidence"` // "high", "medium", "low"
}

// DetectAll runs all detection methods and returns combined results
func DetectAll() []AIDetection {
	var results []AIDetection
	
	// Run all detection methods
	results = append(results, DetectIDEExtensions()...)
	results = append(results, DetectProcesses()...)
	results = append(results, DetectConfigDirectories()...)
	results = append(results, DetectWindowsRegistry()...)
	results = append(results, DetectBrowserExtensions()...)
	results = append(results, CheckCommandLineTools()...)
	results = append(results, DetectM365Copilot()...)
	results = append(results, DetectBuiltInBrowserAI()...)
	
	return results
}

// DetectIDEExtensions checks for AI-related IDE extensions
func DetectIDEExtensions() []AIDetection {
	var detections []AIDetection
	
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return detections
	}
	
	// VS Code extensions
	vscodePaths := []string{
		filepath.Join(homeDir, ".vscode", "extensions"),
		filepath.Join(homeDir, ".vscode-server", "extensions"),
		filepath.Join(homeDir, "AppData", "Roaming", "Code", "User", "extensions"), // Windows
	}
	
	for _, vscodePath := range vscodePaths {
		if dirs, err := os.ReadDir(vscodePath); err == nil {
			for _, dir := range dirs {
				if dir.IsDir() {
					extName := dir.Name()
					if aiName, confidence := checkAIExtension(extName); aiName != "" {
						detections = append(detections, AIDetection{
							Name:       aiName,
							Type:       "extension",
							Location:   filepath.Join(vscodePath, extName),
							Details:    fmt.Sprintf("VS Code extension: %s", extName),
							Confidence: confidence,
						})
					}
				}
			}
		}
	}
	
	// Cursor extensions
	cursorPaths := []string{
		filepath.Join(homeDir, ".cursor", "extensions"),
		filepath.Join(homeDir, "AppData", "Roaming", "Cursor", "User", "extensions"), // Windows
	}
	
	for _, cursorPath := range cursorPaths {
		if dirs, err := os.ReadDir(cursorPath); err == nil {
			for _, dir := range dirs {
				if dir.IsDir() {
					extName := dir.Name()
					if aiName, confidence := checkAIExtension(extName); aiName != "" {
						detections = append(detections, AIDetection{
							Name:       aiName,
							Type:       "extension",
							Location:   filepath.Join(cursorPath, extName),
							Details:    fmt.Sprintf("Cursor extension: %s", extName),
							Confidence: confidence,
						})
					}
				}
			}
		}
	}
	
	// JetBrains IDEs (IntelliJ, PyCharm, WebStorm, etc.)
	jetbrainsPaths := []string{
		filepath.Join(homeDir, ".config", "JetBrains"),
		filepath.Join(homeDir, "Library", "Application Support", "JetBrains"), // macOS
		filepath.Join(homeDir, "AppData", "Roaming", "JetBrains"),             // Windows
	}
	
	for _, jetbrainsPath := range jetbrainsPaths {
		if entries, err := os.ReadDir(jetbrainsPath); err == nil {
			for _, entry := range entries {
				if entry.IsDir() {
					pluginsPath := filepath.Join(jetbrainsPath, entry.Name(), "plugins")
					if plugins, err := os.ReadDir(pluginsPath); err == nil {
						for _, plugin := range plugins {
							if plugin.IsDir() {
								pluginName := plugin.Name()
								if aiName, confidence := checkAIExtension(pluginName); aiName != "" {
									detections = append(detections, AIDetection{
										Name:       aiName,
										Type:       "extension",
										Location:   filepath.Join(pluginsPath, pluginName),
										Details:    fmt.Sprintf("JetBrains plugin (%s): %s", entry.Name(), pluginName),
										Confidence: confidence,
									})
								}
							}
						}
					}
				}
			}
		}
	}
	
	return detections
}

// checkAIExtension checks if an extension name matches known AI tools
func checkAIExtension(extName string) (string, string) {
	extLower := strings.ToLower(extName)
	
	// High confidence matches
	highConfidence := map[string]string{
		"github.copilot":              "GitHub Copilot",
		"github.copilot-chat":         "GitHub Copilot Chat",
		"cursor.cursor-ai":            "Cursor AI",
		"amazon.tabnine":              "Tabnine",
		"codeium.codeium":             "Codeium",
		"continue.continue":           "Continue",
		"amazon.codewhisperer":        "Amazon CodeWhisperer",
		"jetbrains.ide-ai-assistant":  "JetBrains AI Assistant",
		"tabnine.tabnine-vscode":      "Tabnine",
		"sourcegraph.cody-ai":         "Sourcegraph Cody",
		"supermaven.supermaven":       "Supermaven",
		"replit.ghostwriter":          "Replit Ghostwriter",
		"windsurf.windsurf-ai":        "Windsurf AI",
		"anthropic.claude":            "Anthropic Claude",
		"openai.chatgpt":              "ChatGPT",
		"aaron-bond.better-comments":  "", // Not AI, skip
	}
	
	for key, name := range highConfidence {
		if strings.Contains(extLower, key) {
			if name != "" {
				return name, "high"
			}
			return "", ""
		}
	}
	
	// Medium confidence matches (partial matches)
	mediumConfidence := map[string]string{
		"copilot":       "GitHub Copilot (possible)",
		"cursor":        "Cursor AI (possible)",
		"tabnine":       "Tabnine (possible)",
		"codeium":       "Codeium (possible)",
		"ai-assistant":  "AI Assistant (possible)",
		"codewhisperer": "Amazon CodeWhisperer (possible)",
		"cody":          "Sourcegraph Cody (possible)",
		"supermaven":    "Supermaven (possible)",
		"ghostwriter":   "Replit Ghostwriter (possible)",
		"windsurf":      "Windsurf AI (possible)",
		"claude":        "Anthropic Claude (possible)",
	}
	
	for key, name := range mediumConfidence {
		if strings.Contains(extLower, key) {
			return name, "medium"
		}
	}
	
	return "", ""
}

// DetectProcesses checks for running AI agent processes
func DetectProcesses() []AIDetection {
	var detections []AIDetection
	
	processes, err := process.Processes()
	if err != nil {
		return detections
	}
	
	aiProcesses := map[string]string{
		"copilot-agent":     "GitHub Copilot Agent",
		"cursor-agent":      "Cursor AI Agent",
		"tabnine":           "Tabnine",
		"tabnine-daemon":    "Tabnine Daemon",
		"codeium":           "Codeium",
		"codeium-agent":     "Codeium Agent",
		"codewhisperer":     "Amazon CodeWhisperer",
		"continue":          "Continue",
		"ai-assistant":      "AI Assistant",
		"cody-agent":        "Sourcegraph Cody Agent",
		"supermaven":        "Supermaven",
		"windsurf":          "Windsurf Editor",
		"claude":            "Anthropic Claude",
		"chatgpt":           "ChatGPT Desktop",
		"openai":            "OpenAI",
		"microsoft copilot": "Microsoft Copilot",
		"m365copilot":       "Microsoft 365 Copilot",
	}
	
	for _, proc := range processes {
		name, err := proc.Name()
		if err != nil {
			continue
		}
		
		nameLower := strings.ToLower(name)
		for key, aiName := range aiProcesses {
			if strings.Contains(nameLower, key) {
				exe, _ := proc.Exe()
				cmdline, _ := proc.Cmdline()
				
				detections = append(detections, AIDetection{
					Name:       aiName,
					Type:       "process",
					Location:   exe,
					Details:    fmt.Sprintf("Running process: %s (PID: %d)", name, proc.Pid),
					Confidence: "high",
				})
				
				// Also check command line for additional context
				if cmdline != "" && strings.Contains(strings.ToLower(cmdline), "ai") {
					detections = append(detections, AIDetection{
						Name:       fmt.Sprintf("%s (via command)", aiName),
						Type:       "process",
						Location:   cmdline,
						Details:    fmt.Sprintf("Command line: %s", cmdline),
						Confidence: "medium",
					})
				}
				break
			}
		}
	}
	
	return detections
}

// DetectConfigDirectories checks for AI tool configuration directories
func DetectConfigDirectories() []AIDetection {
	var detections []AIDetection
	
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return detections
	}
	
	configDirs := map[string]string{
		".cursor":                "Cursor AI",
		".copilot":               "GitHub Copilot",
		".tabnine":               "Tabnine",
		".codeium":               "Codeium",
		".continue":              "Continue",
		".codewhisperer":         "Amazon CodeWhisperer",
		".cursor-server":         "Cursor Server",
		".sourcegraph":           "Sourcegraph Cody",
		".supermaven":            "Supermaven",
		".windsurf":              "Windsurf AI",
		".claude":                "Anthropic Claude",
		"AppData/Roaming/Cursor": "Cursor AI (Windows)",
		"AppData/Roaming/Code":   "VS Code (Windows)",
		"AppData/Roaming/Windsurf": "Windsurf AI (Windows)",
		"AppData/Roaming/Supermaven": "Supermaven (Windows)",
		"AppData/Roaming/Claude": "Anthropic Claude (Windows)",
		"AppData/Roaming/ChatGPT": "ChatGPT (Windows)",
	}
	
	for dir, aiName := range configDirs {
		configPath := filepath.Join(homeDir, dir)
		if info, err := os.Stat(configPath); err == nil && info.IsDir() {
			detections = append(detections, AIDetection{
				Name:       aiName,
				Type:       "config",
				Location:   configPath,
				Details:    fmt.Sprintf("Configuration directory found"),
				Confidence: "high",
			})
		}
	}
	
	return detections
}


// DetectBrowserExtensions checks for AI-related browser extensions (optional)
func DetectBrowserExtensions() []AIDetection {
	var detections []AIDetection
	
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return detections
	}
	
	// Chrome/Edge extensions
	chromePaths := []string{
		filepath.Join(homeDir, "AppData", "Local", "Google", "Chrome", "User Data", "Default", "Extensions"),
		filepath.Join(homeDir, "AppData", "Local", "Microsoft", "Edge", "User Data", "Default", "Extensions"),
		filepath.Join(homeDir, ".config", "google-chrome", "Default", "Extensions"),
		filepath.Join(homeDir, ".config", "chromium", "Default", "Extensions"),
		filepath.Join(homeDir, "Library", "Application Support", "Google", "Chrome", "Default", "Extensions"),
	}
	
	for _, chromePath := range chromePaths {
		if dirs, err := os.ReadDir(chromePath); err == nil {
			for _, dir := range dirs {
				if dir.IsDir() {
					extID := dir.Name()
					// Browser extension IDs for AI tools (you can expand this list)
					aiBrowserExts := map[string]string{
						"ghbmnnjooekpmoecnnnilnnbdlolhkhi": "Google Docs Offline (may have AI features)",
					}
					
					if aiName, ok := aiBrowserExts[extID]; ok {
						detections = append(detections, AIDetection{
							Name:       aiName,
							Type:       "browser-extension",
							Location:   filepath.Join(chromePath, extID),
							Details:    fmt.Sprintf("Browser extension ID: %s", extID),
							Confidence: "low",
						})
					}
				}
			}
		}
	}
	
	return detections
}

// CheckCommandLineTools checks for AI-related command line tools
func CheckCommandLineTools() []AIDetection {
	var detections []AIDetection
	
	aiCommands := []string{
		"copilot",
		"cursor",
		"tabnine",
		"codeium",
		"cody",
		"supermaven",
		"windsurf",
		"claude",
		"chatgpt",
		"gh", // GitHub CLI (may have copilot commands)
		"aider",
		"continue",
	}
	
	for _, cmd := range aiCommands {
		if _, err := exec.LookPath(cmd); err == nil {
			detections = append(detections, AIDetection{
				Name:       fmt.Sprintf("%s CLI", strings.Title(cmd)),
				Type:       "command",
				Location:   cmd,
				Details:    fmt.Sprintf("Command line tool available in PATH"),
				Confidence: "medium",
			})
		}
	}
	
	return detections
}

// DetectM365Copilot checks for Microsoft 365 Copilot
func DetectM365Copilot() []AIDetection {
	var detections []AIDetection
	
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return detections
	}
	
	// Check for Office applications with Copilot
	// Windows paths
	officePaths := []string{
		filepath.Join(homeDir, "AppData", "Local", "Microsoft", "Office"),
		filepath.Join(homeDir, "AppData", "Roaming", "Microsoft", "Office"),
		filepath.Join(homeDir, "AppData", "Local", "Microsoft", "Teams"), // Teams Premium with Copilot
		// macOS paths
		filepath.Join(homeDir, "Library", "Application Support", "Microsoft", "Office"),
		filepath.Join(homeDir, "Library", "Containers", "com.microsoft.Word", "Data"),
		filepath.Join(homeDir, "Library", "Containers", "com.microsoft.Excel", "Data"),
		filepath.Join(homeDir, "Library", "Containers", "com.microsoft.Powerpoint", "Data"),
		filepath.Join(homeDir, "Library", "Containers", "com.microsoft.Outlook", "Data"),
		filepath.Join(homeDir, "Library", "Group Containers", "UBF8T346G9.Office"),
	}
	
	for _, officePath := range officePaths {
		if info, err := os.Stat(officePath); err == nil && info.IsDir() {
			// Check for Copilot-specific files or directories
			copilotIndicators := []string{
				"Copilot",
				"copilot",
				"CoPilot",
			}
			
			if entries, err := os.ReadDir(officePath); err == nil {
				for _, entry := range entries {
					entryNameLower := strings.ToLower(entry.Name())
					for _, indicator := range copilotIndicators {
						if strings.Contains(entryNameLower, strings.ToLower(indicator)) {
							detections = append(detections, AIDetection{
								Name:       "Microsoft 365 Copilot",
								Type:       "config",
								Location:   filepath.Join(officePath, entry.Name()),
								Details:    fmt.Sprintf("M365 Copilot configuration found in Office installation"),
								Confidence: "high",
							})
							break
						}
					}
				}
			}
		}
	}
	
	// Check for running Office processes with Copilot
	processes, err := process.Processes()
	if err == nil {
		officeProcesses := map[string]string{
			"winword":    "Microsoft Word with Copilot",
			"excel":      "Microsoft Excel with Copilot",
			"powerpnt":   "Microsoft PowerPoint with Copilot",
			"outlook":    "Microsoft Outlook with Copilot",
			"teams":      "Microsoft Teams with Copilot",
			"onenote":    "Microsoft OneNote with Copilot",
		}
		
		for _, proc := range processes {
			name, err := proc.Name()
			if err != nil {
				continue
			}
			
			nameLower := strings.ToLower(name)
			for key, aiName := range officeProcesses {
				if strings.Contains(nameLower, key) {
					// Check if process has command line args or DLLs related to Copilot
					cmdline, _ := proc.Cmdline()
					exe, _ := proc.Exe()
					
					// Even without explicit copilot in cmdline, Office processes may have Copilot enabled
					detections = append(detections, AIDetection{
						Name:       aiName,
						Type:       "process",
						Location:   exe,
						Details:    fmt.Sprintf("Running Office application (may have M365 Copilot): %s (PID: %d)", name, proc.Pid),
						Confidence: "medium",
					})
					
					// Higher confidence if copilot is mentioned in command line
					if cmdline != "" && strings.Contains(strings.ToLower(cmdline), "copilot") {
						detections = append(detections, AIDetection{
							Name:       "Microsoft 365 Copilot",
							Type:       "process",
							Location:   cmdline,
							Details:    fmt.Sprintf("Copilot detected in command line: %s", name),
							Confidence: "high",
						})
					}
					break
				}
			}
		}
	}
	
	// Check for M365 Copilot browser extensions (Edge/Chrome)
	browserExtPaths := []string{
		filepath.Join(homeDir, "AppData", "Local", "Microsoft", "Edge", "User Data", "Default", "Extensions"),
		filepath.Join(homeDir, "AppData", "Local", "Google", "Chrome", "User Data", "Default", "Extensions"),
		filepath.Join(homeDir, "Library", "Application Support", "Microsoft Edge", "Default", "Extensions"),
		filepath.Join(homeDir, "Library", "Application Support", "Google", "Chrome", "Default", "Extensions"),
	}
	
	for _, extPath := range browserExtPaths {
		if dirs, err := os.ReadDir(extPath); err == nil {
			for _, dir := range dirs {
				if dir.IsDir() {
					// Look for M365 Copilot extension manifest
					manifestPath := filepath.Join(extPath, dir.Name())
					if entries, err := os.ReadDir(manifestPath); err == nil {
						for _, entry := range entries {
							if entry.IsDir() {
								jsonPath := filepath.Join(manifestPath, entry.Name(), "manifest.json")
								if data, err := os.ReadFile(jsonPath); err == nil {
									dataLower := strings.ToLower(string(data))
									if strings.Contains(dataLower, "copilot") && 
									   (strings.Contains(dataLower, "microsoft") || strings.Contains(dataLower, "office") || strings.Contains(dataLower, "365")) {
										detections = append(detections, AIDetection{
											Name:       "Microsoft 365 Copilot",
											Type:       "browser-extension",
											Location:   jsonPath,
											Details:    "M365 Copilot browser extension detected",
											Confidence: "high",
										})
									}
								}
							}
						}
					}
				}
			}
		}
	}
	
	// Platform-specific registry check (Windows) - handled in registry_windows.go
	
	return detections
}

// DetectBuiltInBrowserAI detects built-in AI features in browsers (Gemini in Chrome, Copilot in Edge)
func DetectBuiltInBrowserAI() []AIDetection {
	var detections []AIDetection
	
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return detections
	}
	
	// Google Chrome with Gemini
	chromePaths := []struct {
		path        string
		prefPath    string
		description string
	}{
		// Windows
		{
			path:        filepath.Join(homeDir, "AppData", "Local", "Google", "Chrome", "Application"),
			prefPath:    filepath.Join(homeDir, "AppData", "Local", "Google", "Chrome", "User Data", "Default", "Preferences"),
			description: "Google Chrome (Windows)",
		},
		{
			path:        filepath.Join(homeDir, "AppData", "Local", "Google", "Chrome", "User Data"),
			prefPath:    filepath.Join(homeDir, "AppData", "Local", "Google", "Chrome", "User Data", "Default", "Preferences"),
			description: "Google Chrome (Windows)",
		},
		// macOS
		{
			path:        filepath.Join(homeDir, "Library", "Application Support", "Google", "Chrome"),
			prefPath:    filepath.Join(homeDir, "Library", "Application Support", "Google", "Chrome", "Default", "Preferences"),
			description: "Google Chrome (macOS)",
		},
		// Linux
		{
			path:        filepath.Join(homeDir, ".config", "google-chrome"),
			prefPath:    filepath.Join(homeDir, ".config", "google-chrome", "Default", "Preferences"),
			description: "Google Chrome (Linux)",
		},
	}
	
	for _, chrome := range chromePaths {
		if info, err := os.Stat(chrome.path); err == nil && info.IsDir() {
			// Check if Chrome is installed
			detections = append(detections, AIDetection{
				Name:       "Google Gemini (Chrome)",
				Type:       "browser",
				Location:   chrome.path,
				Details:    fmt.Sprintf("%s - Built-in Gemini AI available", chrome.description),
				Confidence: "high",
			})
			
			// Check preferences file for Gemini settings
			if prefData, err := os.ReadFile(chrome.prefPath); err == nil {
				prefStr := strings.ToLower(string(prefData))
				// Look for Gemini-related preferences
				if strings.Contains(prefStr, "gemini") || 
				   strings.Contains(prefStr, "google_ai") ||
				   strings.Contains(prefStr, "bard") {
					detections = append(detections, AIDetection{
						Name:       "Google Gemini (Chrome)",
						Type:       "browser-config",
						Location:   chrome.prefPath,
						Details:    "Chrome preferences show Gemini/AI configuration",
						Confidence: "high",
					})
				}
			}
		}
	}
	
	// Microsoft Edge with Copilot
	edgePaths := []struct {
		path        string
		prefPath    string
		description string
	}{
		// Windows
		{
			path:        filepath.Join(homeDir, "AppData", "Local", "Microsoft", "Edge", "Application"),
			prefPath:    filepath.Join(homeDir, "AppData", "Local", "Microsoft", "Edge", "User Data", "Default", "Preferences"),
			description: "Microsoft Edge (Windows)",
		},
		{
			path:        filepath.Join(homeDir, "AppData", "Local", "Microsoft", "Edge", "User Data"),
			prefPath:    filepath.Join(homeDir, "AppData", "Local", "Microsoft", "Edge", "User Data", "Default", "Preferences"),
			description: "Microsoft Edge (Windows)",
		},
		// macOS
		{
			path:        filepath.Join(homeDir, "Library", "Application Support", "Microsoft Edge"),
			prefPath:    filepath.Join(homeDir, "Library", "Application Support", "Microsoft Edge", "Default", "Preferences"),
			description: "Microsoft Edge (macOS)",
		},
		// Linux
		{
			path:        filepath.Join(homeDir, ".config", "microsoft-edge"),
			prefPath:    filepath.Join(homeDir, ".config", "microsoft-edge", "Default", "Preferences"),
			description: "Microsoft Edge (Linux)",
		},
	}
	
	for _, edge := range edgePaths {
		if info, err := os.Stat(edge.path); err == nil && info.IsDir() {
			// Check if Edge is installed
			detections = append(detections, AIDetection{
				Name:       "Microsoft Copilot (Edge)",
				Type:       "browser",
				Location:   edge.path,
				Details:    fmt.Sprintf("%s - Built-in Copilot AI available", edge.description),
				Confidence: "high",
			})
			
			// Check preferences file for Copilot settings
			if prefData, err := os.ReadFile(edge.prefPath); err == nil {
				prefStr := strings.ToLower(string(prefData))
				// Look for Copilot-related preferences
				if strings.Contains(prefStr, "copilot") || 
				   strings.Contains(prefStr, "edge_ai") ||
				   strings.Contains(prefStr, "bing_chat") ||
				   strings.Contains(prefStr, "sidebar") && strings.Contains(prefStr, "ai") {
					detections = append(detections, AIDetection{
						Name:       "Microsoft Copilot (Edge)",
						Type:       "browser-config",
						Location:   edge.prefPath,
						Details:    "Edge preferences show Copilot/AI configuration",
						Confidence: "high",
					})
				}
			}
		}
	}
	
	// Brave with Leo AI
	bravePaths := []struct {
		path        string
		prefPath    string
		description string
	}{
		// Windows
		{
			path:        filepath.Join(homeDir, "AppData", "Local", "BraveSoftware", "Brave-Browser"),
			prefPath:    filepath.Join(homeDir, "AppData", "Local", "BraveSoftware", "Brave-Browser", "User Data", "Default", "Preferences"),
			description: "Brave Browser (Windows)",
		},
		// macOS
		{
			path:        filepath.Join(homeDir, "Library", "Application Support", "BraveSoftware", "Brave-Browser"),
			prefPath:    filepath.Join(homeDir, "Library", "Application Support", "BraveSoftware", "Brave-Browser", "Default", "Preferences"),
			description: "Brave Browser (macOS)",
		},
		// Linux
		{
			path:        filepath.Join(homeDir, ".config", "BraveSoftware", "Brave-Browser"),
			prefPath:    filepath.Join(homeDir, ".config", "BraveSoftware", "Brave-Browser", "Default", "Preferences"),
			description: "Brave Browser (Linux)",
		},
	}
	
	for _, brave := range bravePaths {
		if info, err := os.Stat(brave.path); err == nil && info.IsDir() {
			// Check if Brave is installed
			detections = append(detections, AIDetection{
				Name:       "Brave Leo AI",
				Type:       "browser",
				Location:   brave.path,
				Details:    fmt.Sprintf("%s - Built-in Leo AI assistant available", brave.description),
				Confidence: "high",
			})
			
			// Check preferences file for Leo AI settings
			if prefData, err := os.ReadFile(brave.prefPath); err == nil {
				prefStr := strings.ToLower(string(prefData))
				// Look for Leo-related preferences
				if strings.Contains(prefStr, "leo") || 
				   strings.Contains(prefStr, "brave_ai") ||
				   strings.Contains(prefStr, "ai_chat") {
					detections = append(detections, AIDetection{
						Name:       "Brave Leo AI",
						Type:       "browser-config",
						Location:   brave.prefPath,
						Details:    "Brave preferences show Leo AI configuration",
						Confidence: "high",
					})
				}
			}
		}
	}
	
	// Opera with Aria AI
	operaPaths := []struct {
		path        string
		prefPath    string
		description string
	}{
		// Windows
		{
			path:        filepath.Join(homeDir, "AppData", "Roaming", "Opera Software", "Opera Stable"),
			prefPath:    filepath.Join(homeDir, "AppData", "Roaming", "Opera Software", "Opera Stable", "Preferences"),
			description: "Opera Browser (Windows)",
		},
		// macOS
		{
			path:        filepath.Join(homeDir, "Library", "Application Support", "com.operasoftware.Opera"),
			prefPath:    filepath.Join(homeDir, "Library", "Application Support", "com.operasoftware.Opera", "Preferences"),
			description: "Opera Browser (macOS)",
		},
		// Linux
		{
			path:        filepath.Join(homeDir, ".config", "opera"),
			prefPath:    filepath.Join(homeDir, ".config", "opera", "Preferences"),
			description: "Opera Browser (Linux)",
		},
	}
	
	for _, opera := range operaPaths {
		if info, err := os.Stat(opera.path); err == nil && info.IsDir() {
			// Check if Opera is installed
			detections = append(detections, AIDetection{
				Name:       "Opera Aria AI",
				Type:       "browser",
				Location:   opera.path,
				Details:    fmt.Sprintf("%s - Built-in Aria AI assistant available", opera.description),
				Confidence: "high",
			})
			
			// Check preferences file for Aria AI settings
			if prefData, err := os.ReadFile(opera.prefPath); err == nil {
				prefStr := strings.ToLower(string(prefData))
				// Look for Aria-related preferences
				if strings.Contains(prefStr, "aria") || 
				   strings.Contains(prefStr, "opera_ai") {
					detections = append(detections, AIDetection{
						Name:       "Opera Aria AI",
						Type:       "browser-config",
						Location:   opera.prefPath,
						Details:    "Opera preferences show Aria AI configuration",
						Confidence: "high",
					})
				}
			}
		}
	}
	
	// Check for running browser processes
	processes, err := process.Processes()
	if err == nil {
		browserProcesses := map[string]string{
			"chrome":           "Google Gemini (Chrome)",
			"msedge":           "Microsoft Copilot (Edge)",
			"brave":            "Brave Leo AI",
			"opera":            "Opera Aria AI",
			"microsoft edge":   "Microsoft Copilot (Edge)",
		}
		
		for _, proc := range processes {
			name, err := proc.Name()
			if err != nil {
				continue
			}
			
			nameLower := strings.ToLower(name)
			for key, aiName := range browserProcesses {
				if strings.Contains(nameLower, key) {
					exe, _ := proc.Exe()
					
					detections = append(detections, AIDetection{
						Name:       aiName,
						Type:       "process",
						Location:   exe,
						Details:    fmt.Sprintf("Running browser with built-in AI: %s (PID: %d)", name, proc.Pid),
						Confidence: "medium",
					})
					break
				}
			}
		}
	}
	
	return detections
}

