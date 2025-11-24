package engine

import (
	"math"
	"sort"
)

// Point represents a 2D point in the drawing
type Point struct {
	X, Y float64
	ID   int // Stroke ID to distinguish separate lines
}

// Template is a stored gesture pattern
type Template struct {
	Name   string
	Points []Point
}

// MatchResult holds a recognition result
type MatchResult struct {
	Name   string  `json:"name"`
	Score  float64 `json:"score"`
	Points []Point `json:"points"` // Return geometry for visualization
}

// Recognizer implements the $P Point-Cloud Recognizer
type Recognizer struct {
	Templates []Template
}

const NumPoints = 64

func NewRecognizer() *Recognizer {
	return &Recognizer{
		Templates: []Template{},
	}
}

func (r *Recognizer) AddTemplate(name string, points []Point) {
	r.Templates = append(r.Templates, Template{
		Name:   name,
		Points: Normalize(points),
	})
}

// Recognize finds the best matches for the input gesture
// Returns unique categories only (best match per category)
func (r *Recognizer) Recognize(points []Point, maxResults int) []MatchResult {
	if len(points) == 0 {
		return []MatchResult{}
	}

	points = Normalize(points)

	// Track best match per category
	bestByCategory := make(map[string]struct {
		Template *Template
		Dist     float64
	})

	// Find best match for each category
	for i := range r.Templates {
		t := &r.Templates[i]
		dist := GreedyCloudMatch(points, t.Points)

		// If this category doesn't exist yet, or this is a better match
		if existing, exists := bestByCategory[t.Name]; !exists || dist < existing.Dist {
			bestByCategory[t.Name] = struct {
				Template *Template
				Dist     float64
			}{Template: t, Dist: dist}
		}
	}

	// Convert to slice and sort by distance
	type categoryMatch struct {
		Name   string
		Result MatchResult
		Dist   float64
	}

	var matches []categoryMatch
	for name, best := range bestByCategory {
		score := 1.0 / (1.0 + best.Dist)
		matches = append(matches, categoryMatch{
			Name: name,
			Result: MatchResult{
				Name:   name,
				Score:  score,
				Points: best.Template.Points,
			},
			Dist: best.Dist,
		})
	}

	// Sort by distance (ascending = best first)
	sort.Slice(matches, func(i, j int) bool {
		return matches[i].Dist < matches[j].Dist
	})

	// Take top N unique categories
	limit := maxResults
	if limit <= 0 || limit > len(matches) {
		limit = len(matches)
	}

	var results []MatchResult
	for i := 0; i < limit; i++ {
		results = append(results, matches[i].Result)
	}

	return results
}

// GetClasses returns a list of unique class names loaded
func (r *Recognizer) GetClasses() []string {
	classMap := make(map[string]bool)
	for _, t := range r.Templates {
		classMap[t.Name] = true
	}

	var classes []string
	for name := range classMap {
		classes = append(classes, name)
	}
	sort.Strings(classes)
	return classes
}

// --- Helper Functions ---

func Normalize(points []Point) []Point {
	points = Resample(points, NumPoints)
	points = Scale(points)
	points = TranslateToOrigin(points)
	return points
}

func Resample(points []Point, n int) []Point {
	I := PathLength(points) / float64(n-1)
	D := 0.0
	newPoints := make([]Point, 0, n)
	newPoints = append(newPoints, points[0])

	for i := 1; i < len(points); i++ {
		if points[i].ID == points[i-1].ID {
			d := Distance(points[i-1], points[i])
			if D+d >= I {
				qx := points[i-1].X + ((I-D)/d)*(points[i].X-points[i-1].X)
				qy := points[i-1].Y + ((I-D)/d)*(points[i].Y-points[i-1].Y)
				q := Point{X: qx, Y: qy, ID: points[i].ID}
				newPoints = append(newPoints, q)
				points = append(points[:i], append([]Point{q}, points[i:]...)...) // Insert q
				D = 0.0
			} else {
				D += d
			}
		} else {
			D = 0.0
			newPoints = append(newPoints, points[i])
		}
	}

	if len(newPoints) < n {
		for len(newPoints) < n {
			newPoints = append(newPoints, newPoints[len(newPoints)-1])
		}
	} else if len(newPoints) > n {
		newPoints = newPoints[:n]
	}

	return newPoints
}

func PathLength(points []Point) float64 {
	d := 0.0
	for i := 1; i < len(points); i++ {
		if points[i].ID == points[i-1].ID {
			d += Distance(points[i-1], points[i])
		}
	}
	return d
}

func Scale(points []Point) []Point {
	minX, maxX, minY, maxY := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
	for _, p := range points {
		minX = math.Min(minX, p.X)
		maxX = math.Max(maxX, p.X)
		minY = math.Min(minY, p.Y)
		maxY = math.Max(maxY, p.Y)
	}

	size := math.Max(maxX-minX, maxY-minY)
	if size == 0 {
		size = 1.0
	}

	newPoints := make([]Point, len(points))
	for i, p := range points {
		newPoints[i] = Point{
			X:  (p.X - minX) / size,
			Y:  (p.Y - minY) / size,
			ID: p.ID,
		}
	}
	return newPoints
}

func TranslateToOrigin(points []Point) []Point {
	c := Centroid(points)
	newPoints := make([]Point, len(points))
	for i, p := range points {
		newPoints[i] = Point{
			X:  p.X - c.X,
			Y:  p.Y - c.Y,
			ID: p.ID,
		}
	}
	return newPoints
}

func Centroid(points []Point) Point {
	x, y := 0.0, 0.0
	for _, p := range points {
		x += p.X
		y += p.Y
	}
	return Point{X: x / float64(len(points)), Y: y / float64(len(points))}
}

func GreedyCloudMatch(points1, points2 []Point) float64 {
	e := 0.50
	step := int(math.Floor(math.Pow(float64(len(points1)), 1.0-e)))
	min := math.Inf(1)

	for i := 0; i < len(points1); i += step {
		d1 := CloudDistance(points1, points2, i)
		d2 := CloudDistance(points2, points1, i)
		min = math.Min(min, math.Min(d1, d2))
	}
	return min
}

func CloudDistance(pts1, pts2 []Point, start int) float64 {
	matched := make([]bool, len(pts2))
	sum := 0.0
	i := start

	for _, p := range pts1 {
		minDist := math.Inf(1)
		index := -1
		for j, q := range pts2 {
			if !matched[j] {
				d := Distance(p, q)
				if d < minDist {
					minDist = d
					index = j
				}
			}
		}
		if index != -1 {
			matched[index] = true
			weight := 1.0 - float64((i-start+len(pts1))%len(pts1))/float64(len(pts1))
			sum += weight * minDist
		}
		i++
	}
	return sum
}

func Distance(p1, p2 Point) float64 {
	dx := p1.X - p2.X
	dy := p1.Y - p2.Y
	return math.Sqrt(dx*dx + dy*dy)
}
