package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"ai-detector/detector"
)

const (
	appVersion = "0.1.1"
	appAuthor  = "Allan Marillier"
)

var appName = "KrankyBear AI Detector"
var appCopyright = "Copyright (c) Allan Marillier, 2025-" + strconv.Itoa(time.Now().Year())

func main() {
	// Parse command line flags
	csvOutput := flag.Bool("csv", false, "Output results in simplified CSV format")
	delimiter := flag.String("delimiter", ",", "Delimiter for CSV output (default: comma). Specifying a delimiter automatically enables CSV mode.")
	flag.Parse()

	// If delimiter is explicitly set (not default), enable CSV mode
	useCSV := *csvOutput
	if !useCSV && *delimiter != "," {
		// Check if delimiter was actually set by user (not just default)
		// We'll check if any flag was set by checking if delimiter appears in os.Args
		for _, arg := range os.Args[1:] {
			if strings.HasPrefix(arg, "-delimiter") || strings.HasPrefix(arg, "--delimiter") {
				useCSV = true
				break
			}
		}
	}

	// Run detection
	detections := detector.DetectAll()

	// Display results
	if len(detections) == 0 {
		if useCSV {
			delim := ','
			if len(*delimiter) > 0 {
				delim = rune((*delimiter)[0])
			}
			fmt.Printf("Application%cDetected via%cConfidence%cLocation\n", delim, delim, delim)
		} else {
			fmt.Println("╔═══════════════════════════════════════════════════════════╗")
			fmt.Println("║          AI Agent Detection System                        ║")
			fmt.Println("╚═══════════════════════════════════════════════════════════╝")
			fmt.Println()
			fmt.Println("Scanning system for AI agents...")
			fmt.Println()
			fmt.Println("✓ No AI agents detected on this system.")
			fmt.Println()
		}
		os.Exit(0)
	}

	if useCSV {
		outputCSV(detections, *delimiter)
	} else {
		outputFormatted(detections)
	}
}

func outputCSV(detections []detector.AIDetection, delimiter string) {
	// Get delimiter character (use first character if string is provided)
	delim := ','
	if len(delimiter) > 0 {
		delim = rune(delimiter[0])
	}
	
	// Print header
	fmt.Printf("Application%cDetected via%cConfidence%cLocation\n", delim, delim, delim)
	
	// Print each detection
	for _, det := range detections {
		// Escape values based on delimiter
		app := escapeDelimited(det.Name, delim)
		detectedVia := escapeDelimited(det.Type, delim)
		confidence := escapeDelimited(det.Confidence, delim)
		location := escapeDelimited(det.Location, delim)
		
		fmt.Printf("%s%c%s%c%s%c%s\n", app, delim, detectedVia, delim, confidence, delim, location)
	}
}

func escapeDelimited(value string, delimiter rune) string {
	delimStr := string(delimiter)
	// If value contains delimiter, quote, or newline, wrap in quotes and escape quotes
	if strings.Contains(value, delimStr) || strings.Contains(value, "\"") || strings.Contains(value, "\n") {
		value = strings.ReplaceAll(value, "\"", "\"\"")
		return "\"" + value + "\""
	}
	return value
}

func outputFormatted(detections []detector.AIDetection) {
	fmt.Println("╔═══════════════════════════════════════════════════════════╗")
	fmt.Println("║          AI Agent Detection System                        ║")
	fmt.Println("╚═══════════════════════════════════════════════════════════╝")
	fmt.Println()
	fmt.Println("Scanning system for AI agents...")
	fmt.Println()

	// Group detections by name
	detectionMap := make(map[string][]detector.AIDetection)
	for _, det := range detections {
		detectionMap[det.Name] = append(detectionMap[det.Name], det)
	}

	fmt.Printf("Found %d AI agent(s) with %d total detection(s):\n\n", len(detectionMap), len(detections))

	// Display each detected AI agent
	index := 1
	for aiName, dets := range detectionMap {
		displayAgent(index, aiName, dets)
		index++
		fmt.Println()
	}

	// Summary
	fmt.Println("═══════════════════════════════════════════════════════════")
	fmt.Printf("Summary: %d unique AI agent(s) detected\n", len(detectionMap))
	fmt.Println()
}

func displayAgent(index int, aiName string, detections []detector.AIDetection) {
	// Count by type
	typeCount := make(map[string]int)
	confidenceLevels := make(map[string]int)
	
	for _, det := range detections {
		typeCount[det.Type]++
		confidenceLevels[det.Confidence]++
	}

	// Determine highest confidence
	highestConfidence := "low"
	if confidenceLevels["high"] > 0 {
		highestConfidence = "high"
	} else if confidenceLevels["medium"] > 0 {
		highestConfidence = "medium"
	}

	// Display header
	fmt.Printf("%d. %s\n", index, aiName)
	fmt.Println(strings.Repeat("─", 60))
	
	// Display detection types
	typeList := []string{}
	for t, count := range typeCount {
		typeList = append(typeList, fmt.Sprintf("%s (%d)", t, count))
	}
	fmt.Printf("   Detected via: %s\n", strings.Join(typeList, ", "))
	fmt.Printf("   Confidence:   %s\n", highestConfidence)
	fmt.Printf("   Total:        %d detection(s)\n", len(detections))
	fmt.Println()

	// Display locations (limit to first 5)
	fmt.Println("   Locations:")
	maxDisplay := 5
	if len(detections) < maxDisplay {
		maxDisplay = len(detections)
	}
	
	for i := 0; i < maxDisplay; i++ {
		det := detections[i]
		fmt.Printf("   • [%s] %s\n", det.Type, det.Location)
		if det.Details != "" {
			// Truncate long details
			details := det.Details
			if len(details) > 50 {
				details = details[:47] + "..."
			}
			fmt.Printf("     %s\n", details)
		}
	}
	
	if len(detections) > maxDisplay {
		fmt.Printf("   ... and %d more detection(s)\n", len(detections)-maxDisplay)
	}
}

// "Now this is not the end. It is not even the beginning of the end. But it is, perhaps, the end of the beginning." Winston Churchill, November 10, 1942
