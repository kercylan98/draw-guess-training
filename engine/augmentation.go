package engine

import (
	"math"
	"math/rand"
)

// Augment generates variations of the input strokes
func Augment(strokes [][][2]int) [][][][2]int {
	var variations [][][][2]int

	// 1. Original
	variations = append(variations, strokes)

	// 2. Rotations (-45, -30, -15, +15, +30, +45 degrees)
	angles := []float64{-45, -30, -15, 15, 30, 45}
	for _, deg := range angles {
		variations = append(variations, rotateStrokes(strokes, deg))
	}

	// 3. Scaling (more aspect ratios)
	scalePairs := [][2]float64{
		{0.7, 1.0}, {1.3, 1.0}, {1.0, 0.7}, {1.0, 1.3}, // Extra squash/stretch
		{0.8, 0.8}, {1.2, 1.2}, // Uniform shrink/enlarge
		{0.9, 1.1}, {1.1, 0.9}, // Slanted squashes
	}
	for _, pair := range scalePairs {
		variations = append(variations, scaleStrokes(strokes, pair[0], pair[1]))
	}

	// 4. Jitter (try more strengths)
	jitterLevels := []float64{1.0, 2.0, 3.0}
	for _, strength := range jitterLevels {
		variations = append(variations, jitterStrokes(strokes, strength))
	}

	// 5. Random small affine transforms (combining a little rotate, scale, jitter)
	for i := 0; i < 10+rand.Intn(100); i++ {
		angle := rand.Float64()*30 - 15 // -15~+15 deg
		sx := 0.9 + rand.Float64()*0.2  // 0.9~1.1
		sy := 0.9 + rand.Float64()*0.2
		tmp := rotateStrokes(strokes, angle)
		tmp = scaleStrokes(tmp, sx, sy)
		tmp = jitterStrokes(tmp, 1.0+rand.Float64()*2)
		variations = append(variations, tmp)
	}

	return variations
}

func rotateStrokes(strokes [][][2]int, degrees float64) [][][2]int {
	// Find centroid
	var allPoints []Point
	for _, stroke := range strokes {
		for _, p := range stroke {
			allPoints = append(allPoints, Point{X: float64(p[0]), Y: float64(p[1])})
		}
	}
	c := Centroid(allPoints)

	rad := degrees * (math.Pi / 180.0)
	cos := math.Cos(rad)
	sin := math.Sin(rad)

	newStrokes := make([][][2]int, len(strokes))
	for i, stroke := range strokes {
		newStroke := make([][2]int, len(stroke))
		for j, p := range stroke {
			// Translate to origin
			dx := float64(p[0]) - c.X
			dy := float64(p[1]) - c.Y

			// Rotate
			rx := dx*cos - dy*sin
			ry := dx*sin + dy*cos

			// Translate back
			newStroke[j] = [2]int{int(rx + c.X), int(ry + c.Y)}
		}
		newStrokes[i] = newStroke
	}
	return newStrokes
}

func scaleStrokes(strokes [][][2]int, sx, sy float64) [][][2]int {
	// Find centroid
	var allPoints []Point
	for _, stroke := range strokes {
		for _, p := range stroke {
			allPoints = append(allPoints, Point{X: float64(p[0]), Y: float64(p[1])})
		}
	}
	c := Centroid(allPoints)

	newStrokes := make([][][2]int, len(strokes))
	for i, stroke := range strokes {
		newStroke := make([][2]int, len(stroke))
		for j, p := range stroke {
			dx := float64(p[0]) - c.X
			dy := float64(p[1]) - c.Y

			newStroke[j] = [2]int{int(dx*sx + c.X), int(dy*sy + c.Y)}
		}
		newStrokes[i] = newStroke
	}
	return newStrokes
}

func jitterStrokes(strokes [][][2]int, amount float64) [][][2]int {
	newStrokes := make([][][2]int, len(strokes))
	for i, stroke := range strokes {
		newStroke := make([][2]int, len(stroke))
		for j, p := range stroke {
			jx := (rand.Float64()*2.0 - 1.0) * amount
			jy := (rand.Float64()*2.0 - 1.0) * amount
			newStroke[j] = [2]int{int(float64(p[0]) + jx), int(float64(p[1]) + jy)}
		}
		newStrokes[i] = newStroke
	}
	return newStrokes
}
