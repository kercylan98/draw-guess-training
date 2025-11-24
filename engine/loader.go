package engine

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// QuickDrawDrawing represents a single line in an NDJSON file
type QuickDrawDrawing struct {
	Word    string     `json:"word"`
	Strokes [][][2]int `json:"drawing"` // [[[x,y], [x,y]], [[x,y]...]]
	KeyID   string     `json:"key_id"`
}

// LoadQuickDrawData scans the data directory for .ndjson files
// and loads 'limit' samples from each file into the recognizer.
func (r *Recognizer) LoadQuickDrawData(dataDir string, limit int) error {
	files, err := os.ReadDir(dataDir)
	if err != nil {
		return err
	}

	for _, file := range files {
		if filepath.Ext(file.Name()) == ".ndjson" {
			path := filepath.Join(dataDir, file.Name())
			fmt.Printf("Loading samples from %s...\n", file.Name())
			if err := r.loadNDJSONFile(path, limit); err != nil {
				fmt.Printf("Error loading %s: %v\n", file.Name(), err)
			}
		}
	}
	return nil
}

func (r *Recognizer) loadNDJSONFile(path string, limit int) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	count := 0

	// Get category name from filename (e.g., "apple.ndjson" -> "apple")
	baseName := filepath.Base(path)
	category := strings.TrimSuffix(baseName, filepath.Ext(baseName))

	for scanner.Scan() && count < limit {
		line := scanner.Text()
		var drawing QuickDrawDrawing
		if err := json.Unmarshal([]byte(line), &drawing); err != nil {
			continue // Skip malformed lines
		}

		// Convert QuickDraw format to our Point format
		var points []Point
		for strokeID, stroke := range drawing.Strokes {
			for _, xy := range stroke {
				// QuickDraw simplified format: [x, y]
				points = append(points, Point{
					X:  float64(xy[0]),
					Y:  float64(xy[1]),
					ID: strokeID,
				})
			}
		}

		// Add to recognizer templates
		// Use drawing.Word if available, otherwise fallback to filename category
		label := drawing.Word
		if label == "" {
			label = category
		}
		r.AddTemplate(label, points)
		count++
	}

	fmt.Printf("  -> Loaded %d templates for '%s'\n", count, category)
	return scanner.Err()
}
