package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"go-draw/engine"
)

var (
	rec *engine.Recognizer
	mu  sync.Mutex
)

func main() {
	// Initialize $P Recognizer
	rec = engine.NewRecognizer()
	
	// Load QuickDraw Data
	log.Println("Loading QuickDraw data from ./data directory...")
	// Load 50 samples per category to keep it fast but accurate enough
	err := rec.LoadQuickDrawData("./data", 50)
	if err != nil {
		log.Printf("Warning: Could not load data: %v", err)
	}
	
	// Also keep our hardcoded shapes for testing if data folder is empty
	if len(rec.Templates) == 0 {
		log.Println("No data found in ./data. Using demo templates.")
		addDemoTemplates()
	} else {
		log.Printf("Total templates loaded: %d", len(rec.Templates))
	}

	http.Handle("/", http.FileServer(http.Dir("static")))
	http.HandleFunc("/api/analyze/vector", handleVector)
	http.HandleFunc("/api/train", handleTrain)
	http.HandleFunc("/api/train/batch", handleTrainBatch)
	http.HandleFunc("/api/augment", handleAugment)
	http.HandleFunc("/api/classes", handleGetClasses)
	http.HandleFunc("/api/stats", handleGetStats) // New: Statistics endpoint

	log.Println("Server starting at http://localhost:8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}

func handleGetStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	mu.Lock()
	defer mu.Unlock()
	
	// Count templates per category
	categoryCount := make(map[string]int)
	for _, t := range rec.Templates {
		categoryCount[t.Name]++
	}
	
	// Get all categories
	classes := rec.GetClasses()
	
	// Build stats
	type CategoryStat struct {
		Name  string `json:"name"`
		Count int    `json:"count"`
	}
	
	var stats []CategoryStat
	for _, name := range classes {
		stats = append(stats, CategoryStat{
			Name:  name,
			Count: categoryCount[name],
		})
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"totalTemplates": len(rec.Templates),
		"totalCategories": len(classes),
		"categories": stats,
	})
}

// ... (keep existing functions)
func addDemoTemplates() {
	// Triangle
	rec.AddTemplate("Triangle", []engine.Point{
		{X: 137, Y: 139, ID: 1}, {X: 135, Y: 141, ID: 1}, {X: 133, Y: 144, ID: 1}, {X: 132, Y: 146, ID: 1}, {X: 130, Y: 149, ID: 1}, {X: 128, Y: 151, ID: 1}, {X: 126, Y: 155, ID: 1}, {X: 123, Y: 160, ID: 1}, {X: 120, Y: 166, ID: 1}, {X: 116, Y: 171, ID: 1}, {X: 112, Y: 177, ID: 1}, {X: 107, Y: 183, ID: 1}, {X: 102, Y: 188, ID: 1}, {X: 100, Y: 191, ID: 1}, {X: 95, Y: 195, ID: 1}, {X: 90, Y: 199, ID: 1}, {X: 86, Y: 202, ID: 1}, {X: 82, Y: 206, ID: 1}, {X: 80, Y: 209, ID: 1}, {X: 75, Y: 213, ID: 1}, {X: 73, Y: 213, ID: 1}, {X: 70, Y: 216, ID: 1}, {X: 67, Y: 219, ID: 1}, {X: 64, Y: 221, ID: 1}, {X: 61, Y: 223, ID: 1}, {X: 60, Y: 225, ID: 1}, {X: 62, Y: 226, ID: 1}, {X: 65, Y: 225, ID: 1}, {X: 67, Y: 226, ID: 1}, {X: 74, Y: 226, ID: 1}, {X: 77, Y: 227, ID: 1}, {X: 85, Y: 229, ID: 1}, {X: 91, Y: 230, ID: 1}, {X: 99, Y: 231, ID: 1}, {X: 108, Y: 232, ID: 1}, {X: 116, Y: 233, ID: 1}, {X: 125, Y: 233, ID: 1}, {X: 134, Y: 234, ID: 1}, {X: 145, Y: 233, ID: 1}, {X: 153, Y: 233, ID: 1}, {X: 160, Y: 233, ID: 1}, {X: 170, Y: 234, ID: 1}, {X: 177, Y: 234, ID: 1}, {X: 179, Y: 232, ID: 1}, {X: 179, Y: 225, ID: 1}, {X: 179, Y: 221, ID: 1}, {X: 177, Y: 219, ID: 1}, {X: 175, Y: 216, ID: 1}, {X: 173, Y: 214, ID: 1}, {X: 169, Y: 210, ID: 1}, {X: 166, Y: 206, ID: 1}, {X: 162, Y: 203, ID: 1}, {X: 158, Y: 199, ID: 1}, {X: 153, Y: 193, ID: 1}, {X: 148, Y: 186, ID: 1}, {X: 143, Y: 180, ID: 1}, {X: 139, Y: 173, ID: 1}, {X: 135, Y: 167, ID: 1}, {X: 131, Y: 160, ID: 1}, {X: 128, Y: 155, ID: 1}, {X: 125, Y: 151, ID: 1}, {X: 122, Y: 146, ID: 1}, {X: 120, Y: 143, ID: 1}, {X: 118, Y: 140, ID: 1}, {X: 117, Y: 137, ID: 1},
	})

	// Circle
	rec.AddTemplate("Circle", []engine.Point{
		{X: 127, Y: 141, ID: 1}, {X: 124, Y: 140, ID: 1}, {X: 120, Y: 139, ID: 1}, {X: 118, Y: 139, ID: 1}, {X: 116, Y: 139, ID: 1}, {X: 111, Y: 140, ID: 1}, {X: 109, Y: 141, ID: 1}, {X: 104, Y: 144, ID: 1}, {X: 100, Y: 147, ID: 1}, {X: 96, Y: 152, ID: 1}, {X: 93, Y: 157, ID: 1}, {X: 90, Y: 163, ID: 1}, {X: 87, Y: 169, ID: 1}, {X: 85, Y: 175, ID: 1}, {X: 83, Y: 181, ID: 1}, {X: 82, Y: 190, ID: 1}, {X: 82, Y: 195, ID: 1}, {X: 83, Y: 200, ID: 1}, {X: 84, Y: 205, ID: 1}, {X: 88, Y: 213, ID: 1}, {X: 91, Y: 216, ID: 1}, {X: 96, Y: 221, ID: 1}, {X: 100, Y: 223, ID: 1}, {X: 102, Y: 224, ID: 1}, {X: 106, Y: 226, ID: 1}, {X: 111, Y: 227, ID: 1}, {X: 118, Y: 228, ID: 1}, {X: 124, Y: 229, ID: 1}, {X: 131, Y: 228, ID: 1}, {X: 138, Y: 227, ID: 1}, {X: 144, Y: 225, ID: 1}, {X: 149, Y: 223, ID: 1}, {X: 154, Y: 220, ID: 1}, {X: 159, Y: 214, ID: 1}, {X: 162, Y: 211, ID: 1}, {X: 165, Y: 205, ID: 1}, {X: 167, Y: 199, ID: 1}, {X: 169, Y: 193, ID: 1}, {X: 169, Y: 185, ID: 1}, {X: 169, Y: 178, ID: 1}, {X: 169, Y: 170, ID: 1}, {X: 166, Y: 164, ID: 1}, {X: 163, Y: 158, ID: 1}, {X: 159, Y: 153, ID: 1}, {X: 155, Y: 149, ID: 1}, {X: 150, Y: 145, ID: 1}, {X: 144, Y: 142, ID: 1}, {X: 139, Y: 140, ID: 1}, {X: 134, Y: 139, ID: 1}, {X: 129, Y: 139, ID: 1}, {X: 126, Y: 139, ID: 1},
	})

	// Rectangle
	rec.AddTemplate("Rectangle", []engine.Point{
		{X: 100, Y: 100, ID: 1}, {X: 200, Y: 100, ID: 1}, {X: 200, Y: 200, ID: 1}, {X: 100, Y: 200, ID: 1}, {X: 100, Y: 100, ID: 1},
	})

	// Smile
	rec.AddTemplate("Smile", []engine.Point{
		{X: 80, Y: 100, ID: 1}, {X: 90, Y: 80, ID: 1}, {X: 100, Y: 100, ID: 1},
		{X: 140, Y: 100, ID: 2}, {X: 150, Y: 80, ID: 2}, {X: 160, Y: 100, ID: 2},
		{X: 80, Y: 150, ID: 3}, {X: 90, Y: 170, ID: 3}, {X: 120, Y: 180, ID: 3}, {X: 150, Y: 170, ID: 3}, {X: 160, Y: 150, ID: 3},
	})
}

func handleVector(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var input engine.VectorInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	// Convert VectorInput to []engine.Point
	var points []engine.Point
	for strokeID, stroke := range input.Strokes {
		for _, pt := range stroke {
			points = append(points, engine.Point{
				X:  float64(pt[0]),
				Y:  float64(pt[1]),
				ID: strokeID,
			})
		}
	}

	// Return Top 5 results
	results := rec.Recognize(points, 5)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"results": results,
		"color":   input.Color,
	})
}

func handleGetClasses(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	mu.Lock()
	defer mu.Unlock()
	
	classes := rec.GetClasses()
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"classes": classes,
		"count": len(classes),
	})
}

func handleAugment(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var input engine.VectorInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Convert []engine.Stroke to [][][2]int
	strokesInt := make([][][2]int, len(input.Strokes))
	for i, stroke := range input.Strokes {
		strokesInt[i] = stroke
	}
	
	variations := engine.Augment(strokesInt)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"variations": variations,
	})
}

type BatchTrainInput struct {
	Label   string           `json:"label"`
	Samples [][][][2]int     `json:"samples"`
	Color   string           `json:"color"`
}

func handleTrainBatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var input BatchTrainInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if input.Label == "" {
		http.Error(w, "Label is required", http.StatusBadRequest)
		return
	}

	handleTrainBatchInternal(w, input)
}

func handleTrainBatchInternal(w http.ResponseWriter, input BatchTrainInput) {
	safeLabel := strings.Map(func(r rune) rune {
		if strings.ContainsRune(`/\:*?"<>|`, r) {
			return '_'
		}
		return r
	}, input.Label)
	safeLabel = strings.TrimSpace(safeLabel)
	if safeLabel == "" {
		safeLabel = "unknown"
	}

	filename := filepath.Join("data", safeLabel+".ndjson")
	os.MkdirAll("data", 0755)

	f, err := os.OpenFile(filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		http.Error(w, "Failed to open file", http.StatusInternalServerError)
		return
	}
	defer f.Close()

	mu.Lock()
	defer mu.Unlock()

	count := 0
	baseTime := time.Now()
	for i, strokes := range input.Samples {
		uniqueID := baseTime.UnixNano() + int64(i*1000)
		drawing := map[string]interface{}{
			"word":       input.Label,
			"key_id":     fmt.Sprintf("%d", uniqueID),
			"timestamp":  baseTime.Add(time.Duration(i) * time.Millisecond).Format(time.RFC3339),
			"recognized": true,
			"drawing":    strokes,
		}

		jsonData, err := json.Marshal(drawing)
		if err == nil {
			f.Write(jsonData)
			f.WriteString("\n")
		}

		var points []engine.Point
		for strokeID, stroke := range strokes {
			for _, pt := range stroke {
				points = append(points, engine.Point{
					X:  float64(pt[0]),
					Y:  float64(pt[1]),
					ID: strokeID,
				})
			}
		}
		rec.AddTemplate(input.Label, points)
		count++
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "success",
		"message": fmt.Sprintf("Learned %d variations for '%s'", count, input.Label),
	})
}

type TrainInput struct {
	Label   string         `json:"label"`
	Strokes [][][2]int     `json:"strokes"`
	Color   string         `json:"color"`
}

func handleTrain(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var input TrainInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if input.Label == "" {
		http.Error(w, "Label is required", http.StatusBadRequest)
		return
	}

	batchInput := BatchTrainInput{
		Label:   input.Label,
		Samples: [][][][2]int{input.Strokes},
		Color:   input.Color,
	}

	handleTrainBatchInternal(w, batchInput)
}
