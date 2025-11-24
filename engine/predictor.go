package engine

import (
	"bufio"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"sort"

	"github.com/disintegration/imaging"
	"github.com/dop251/goja"
	"github.com/fogleman/gg"
)

type Predictor struct {
	Runtime    *Runtime
	Labels     []string
	ModelReady bool
}

func NewPredictor(r *Runtime, modelDir string) (*Predictor, error) {
	p := &Predictor{
		Runtime: r,
	}

	// Load labels
	labelsPath := filepath.Join(modelDir, "categories.txt")
	if err := p.loadLabels(labelsPath); err != nil {
		fmt.Printf("Warning: Could not load labels: %v\n", err)
	}

	// Initialize Model in JS
	// We assume tf is already loaded in Runtime
	// We assume RegisterLoader has been called

	// Define prediction function in JS
	// We use a global variable 'model' to store the loaded model
	setupScript := `
	let model;
	
	async function loadModel(dir) {
		try {
			console.log("Loading model from " + dir + "...");
			// We use the custom loader registered earlier
			model = await tf.loadLayersModel('go://model.json');
			console.log("Model loaded successfully.");
			return true;
		} catch (e) {
			console.error("Failed to load model:", e);
			return false;
		}
	}

	function predict(data) {
		if (!model) {
			throw "Model not loaded";
		}
		return tf.tidy(() => {
			const tensor = tf.tensor(data, [1, 28, 28, 1]);
			const prediction = model.predict(tensor);
			return Array.from(prediction.dataSync());
		});
	}
	`
	_, err := r.VM.RunString(setupScript)
	if err != nil {
		return nil, fmt.Errorf("failed to setup JS predictor: %v", err)
	}

	// Trigger model load
	_, err = r.VM.RunString(`
		loadModel("models").then(success => {
			if(success) console.log("Model Ready");
		});
	`)

	p.ModelReady = true
	return p, err
}

func (p *Predictor) loadLabels(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		p.Labels = append(p.Labels, scanner.Text())
	}
	return scanner.Err()
}

// Prediction result
type Prediction struct {
	Label       string  `json:"label"`
	Probability float32 `json:"probability"`
	Color       string  `json:"color,omitempty"`
}

// Input Vector format
type Stroke [][2]int // [[x,y], [x,y], ...]
type VectorInput struct {
	Strokes []Stroke `json:"strokes"` // Array of strokes
	Color   string   `json:"color"`
}

func (p *Predictor) PredictVector(input VectorInput) (Prediction, error) {
	// 1. Rasterize
	img := p.rasterize(input.Strokes)

	// 2. Process Image to Tensor Data
	data := p.imageToData(img)

	// 3. Predict
	probs, err := p.runInference(data)
	if err != nil {
		return Prediction{}, err
	}

	// 4. Decode
	label, prob := p.getTopLabel(probs)

	return Prediction{
		Label:       label,
		Probability: prob,
		Color:       input.Color,
	}, nil
}

func (p *Predictor) PredictImage(img image.Image) (Prediction, error) {
	// Resize and grayscale
	img = imaging.Resize(img, 28, 28, imaging.Lanczos)
	data := p.imageToData(img)

	probs, err := p.runInference(data)
	if err != nil {
		return Prediction{}, err
	}

	label, prob := p.getTopLabel(probs)
	return Prediction{Label: label, Probability: prob}, nil
}

func (p *Predictor) rasterize(strokes []Stroke) image.Image {
	const size = 256
	dc := gg.NewContext(size, size)
	dc.SetColor(color.White)
	dc.Clear()
	dc.SetColor(color.Black)
	dc.SetLineWidth(8.0) // Adjust line width
	dc.SetLineCap(gg.LineCapRound)
	dc.SetLineJoin(gg.LineJoinRound)

	for _, stroke := range strokes {
		if len(stroke) == 0 {
			continue
		}
		dc.MoveTo(float64(stroke[0][0]), float64(stroke[0][1]))
		for _, point := range stroke[1:] {
			dc.LineTo(float64(point[0]), float64(point[1]))
		}
		dc.Stroke()
	}

	// Resize to 28x28
	return imaging.Resize(dc.Image(), 28, 28, imaging.Lanczos)
}

func (p *Predictor) imageToData(img image.Image) []float32 {
	bounds := img.Bounds()
	width, height := bounds.Max.X, bounds.Max.Y
	data := make([]float32, width*height)

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			c := img.At(x, y)
			r, g, b, _ := c.RGBA()
			gray := (0.299*float64(r) + 0.587*float64(g) + 0.114*float64(b)) / 65535.0
			data[y*width+x] = float32(1.0 - gray)
		}
	}
	return data
}

func (p *Predictor) runInference(data []float32) ([]float64, error) {
	if !p.ModelReady {
		return nil, fmt.Errorf("model not ready")
	}

	predictFn, ok := goja.AssertFunction(p.Runtime.VM.Get("predict"))
	if !ok {
		return nil, fmt.Errorf("predict function not found")
	}

	res, err := predictFn(goja.Undefined(), p.Runtime.VM.ToValue(data))
	if err != nil {
		return nil, err
	}

	// Convert result to []float64
	export := res.Export().([]interface{})
	probs := make([]float64, len(export))
	for i, v := range export {
		// Check type (int64 or float64)
		switch v := v.(type) {
		case float64:
			probs[i] = v
		case int64:
			probs[i] = float64(v)
		default:
			probs[i] = 0
		}
	}

	return probs, nil
}

func (p *Predictor) getTopLabel(probs []float64) (string, float32) {
	if len(p.Labels) == 0 {
		return "Unknown", 0.0
	}

	type kv struct {
		Index int
		Prob  float64
	}

	var ss []kv
	for i, p := range probs {
		ss = append(ss, kv{i, p})
	}

	sort.Slice(ss, func(i, j int) bool {
		return ss[i].Prob > ss[j].Prob
	})

	top := ss[0]
	if top.Index < len(p.Labels) {
		return p.Labels[top.Index], float32(top.Prob)
	}
	return "Unknown", float32(top.Prob)
}

func toJsArray(data []float32) string {
	b, _ := json.Marshal(data)
	return string(b)
}
