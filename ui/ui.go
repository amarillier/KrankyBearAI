package ui

import (
	"fmt"
	"image/color"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"ai-detector/detector"
)

// ShowDetectionWindow creates and displays the main detection window
func ShowDetectionWindow() {
	myApp := app.NewWithID("com.github.amarillier.KrankyBearAIDetector")
	
	window := myApp.NewWindow("AI Agent Detector")
	window.Resize(fyne.NewSize(800, 600))
	window.CenterOnScreen()
	
	// Create header
	headerLabel := widget.NewLabel("AI Agent Detection Results")
	headerLabel.TextStyle = fyne.TextStyle{Bold: true}
	headerLabel.Alignment = fyne.TextAlignCenter
	
	// Status label
	statusLabel := widget.NewLabel("Scanning system...")
	statusLabel.Alignment = fyne.TextAlignCenter
	
	// Results container
	resultsContainer := container.NewVBox()
	
	// Scan button
	scanButton := widget.NewButton("Scan System", func() {
		scanButton.Disable()
		statusLabel.SetText("Scanning system for AI agents...")
		resultsContainer.RemoveAll()
		
		// Run detection in a goroutine to keep UI responsive
		go func() {
			detections := detector.DetectAll()
			
			// Update UI on main thread
			resultsContainer.RemoveAll()
			
			if len(detections) == 0 {
				noResultsLabel := widget.NewLabel("No AI agents detected.")
				noResultsLabel.Alignment = fyne.TextAlignCenter
				resultsContainer.Add(noResultsLabel)
				statusLabel.SetText(fmt.Sprintf("Scan complete. No AI agents found."))
			} else {
				// Group detections by name
				detectionMap := make(map[string][]detector.AIDetection)
				for _, det := range detections {
					detectionMap[det.Name] = append(detectionMap[det.Name], det)
				}
				
				// Create cards for each detected AI agent
				for aiName, dets := range detectionMap {
					card := createDetectionCard(aiName, dets)
					resultsContainer.Add(card)
				}
				
				statusLabel.SetText(fmt.Sprintf("Scan complete. Found %d AI agent(s) with %d total detections.", len(detectionMap), len(detections)))
			}
			
			scanButton.Enable()
		}()
	})
	
	// Refresh button
	refreshButton := widget.NewButton("Refresh", func() {
		scanButton.OnTapped()
	})
	
	// Export button
	exportButton := widget.NewButton("Export Results", func() {
		detections := detector.DetectAll()
		exportResults(detections, window)
	})
	
	// Button container
	buttonContainer := container.NewHBox(
		scanButton,
		refreshButton,
		exportButton,
	)
	
	// Scrollable results
	scrollContainer := container.NewScroll(resultsContainer)
	scrollContainer.SetMinSize(fyne.NewSize(780, 400))
	
	// Main content
	content := container.NewVBox(
		headerLabel,
		widget.NewSeparator(),
		statusLabel,
		buttonContainer,
		widget.NewSeparator(),
		scrollContainer,
	)
	
	window.SetContent(content)
	
	// Auto-scan on startup
	scanButton.OnTapped()
	
	window.ShowAndRun()
}

// createDetectionCard creates a card widget for a detected AI agent
func createDetectionCard(aiName string, detections []detector.AIDetection) *widget.Card {
	// Count by type
	typeCount := make(map[string]int)
	var highestConfidence string
	
	for _, det := range detections {
		typeCount[det.Type]++
		if highestConfidence == "" || 
		   (det.Confidence == "high" && highestConfidence != "high") ||
		   (det.Confidence == "medium" && highestConfidence == "low") {
			highestConfidence = det.Confidence
		}
	}
	
	// Create details text
	detailsText := fmt.Sprintf("Detected via: ")
	typeList := []string{}
	for t, count := range typeCount {
		typeList = append(typeList, fmt.Sprintf("%s (%d)", t, count))
	}
	detailsText += fmt.Sprintf("%s\n", joinStrings(typeList, ", "))
	detailsText += fmt.Sprintf("Confidence: %s\n", highestConfidence)
	detailsText += fmt.Sprintf("Total detections: %d\n\n", len(detections))
	
	// Add location details
	detailsText += "Locations:\n"
	for i, det := range detections {
		if i < 5 { // Limit to first 5 to avoid clutter
			detailsText += fmt.Sprintf("  • %s: %s\n", det.Type, det.Location)
			if det.Details != "" {
				detailsText += fmt.Sprintf("    %s\n", det.Details)
			}
		}
	}
	if len(detections) > 5 {
		detailsText += fmt.Sprintf("  ... and %d more\n", len(detections)-5)
	}
	
	detailsLabel := widget.NewRichTextFromMarkdown(fmt.Sprintf("```\n%s\n```", detailsText))
	
	// Color based on confidence
	var cardColor color.Color
	switch highestConfidence {
	case "high":
		cardColor = color.RGBA{R: 220, G: 53, B: 69, A: 50} // Red tint
	case "medium":
		cardColor = color.RGBA{R: 255, G: 193, B: 7, A: 50} // Yellow tint
	default:
		cardColor = color.RGBA{R: 108, G: 117, B: 125, A: 50} // Gray tint
	}
	
	card := widget.NewCard(
		aiName,
		fmt.Sprintf("%d detection(s)", len(detections)),
		detailsLabel,
	)
	
	return card
}

// joinStrings joins a slice of strings with a separator
func joinStrings(strs []string, sep string) string {
	if len(strs) == 0 {
		return ""
	}
	if len(strs) == 1 {
		return strs[0]
	}
	result := strs[0]
	for _, s := range strs[1:] {
		result += sep + s
	}
	return result
}

// exportResults exports detection results to a file
func exportResults(detections []detector.AIDetection, parent fyne.Window) {
	// Create a simple text export
	exportText := "AI Agent Detection Results\n"
	exportText += "==========================\n\n"
	
	if len(detections) == 0 {
		exportText += "No AI agents detected.\n"
	} else {
		// Group by name
		detectionMap := make(map[string][]detector.AIDetection)
		for _, det := range detections {
			detectionMap[det.Name] = append(detectionMap[det.Name], det)
		}
		
		for aiName, dets := range detectionMap {
			exportText += fmt.Sprintf("\n%s\n", aiName)
			exportText += fmt.Sprintf("%s\n", strings.Repeat("-", len(aiName)))
			for _, det := range dets {
				exportText += fmt.Sprintf("  Type: %s\n", det.Type)
				exportText += fmt.Sprintf("  Location: %s\n", det.Location)
				exportText += fmt.Sprintf("  Details: %s\n", det.Details)
				exportText += fmt.Sprintf("  Confidence: %s\n\n", det.Confidence)
			}
		}
	}
	
	// Show export dialog
	dialog := widget.NewEntry()
	dialog.MultiLine = true
	dialog.SetText(exportText)
	dialog.Resize(fyne.NewSize(600, 400))
	
	exportWindow := parent.Canvas().NewWindow("Export Results")
	exportWindow.Resize(fyne.NewSize(650, 500))
	exportWindow.SetContent(container.NewVBox(
		widget.NewLabel("Copy the text below:"),
		container.NewScroll(dialog),
		widget.NewButton("Close", func() {
			exportWindow.Close()
		}),
	))
	exportWindow.Show()
}


