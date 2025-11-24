package engine

import (
	"fmt"
	"io/ioutil"
	"path/filepath"

	"github.com/dop251/goja"
)

// RegisterLoader defines a custom IOHandler in the JS environment
// that allows loading models from the local 'models' directory.
func (r *Runtime) RegisterLoader(modelDir string) error {
	// Go function to read file
	r.VM.Set("readModelFile", func(call goja.FunctionCall) goja.Value {
		filename := call.Argument(0).String()
		path := filepath.Join(modelDir, filename)

		data, err := ioutil.ReadFile(path)
		if err != nil {
			// panic(r.VM.NewGoError(fmt.Errorf("failed to read file %s: %v", path, err)))
			// Panic might crash. Better to return null or throw in JS.
			// For now, we panic to surface error.
			// Actually, let's return null and handle in JS if possible, but synchronous reading expects data.
			panic(r.VM.NewGoError(fmt.Errorf("failed to read file %s: %v", path, err)))
		}

		// Return as ArrayBuffer (Goja supports []byte as ArrayBuffer)
		return r.VM.ToValue(r.VM.NewArrayBuffer(data))
	})

	// Define the IOHandler in JS
	// We define a class 'GoFileHandler' that implements the IOHandler interface.
	jsCode := `
	class GoFileHandler {
		constructor(path) {
			this.path = path;
		}

		async load() {
			// The path usually comes as 'file://model.json' or similar, 
			// or we just pass the filenames directly.
			// We assume 'model.json' and 'group1-shard1of1.bin' are in the same dir.
			
			const modelJsonBuf = readModelFile("model.json");
			// Convert ArrayBuffer to string
			const enc = new TextDecoder("utf-8");
			const modelJsonStr = enc.decode(modelJsonBuf);
			const modelArtifacts = JSON.parse(modelJsonStr);

			if (modelArtifacts.weightsManifest) {
				const weightSpecs = modelArtifacts.weightsManifest;
				const weightData = [];
				
				for (const manifest of weightSpecs) {
					for (const filename of manifest.paths) {
						const weightBuf = readModelFile(filename);
						weightData.push(new Uint8Array(weightBuf));
					}
				}
				
				// Concatenate all weight buffers if needed
				const totalLength = weightData.reduce((acc, buf) => acc + buf.byteLength, 0);
				const combined = new Uint8Array(totalLength);
				let offset = 0;
				for (const buf of weightData) {
					combined.set(buf, offset);
					offset += buf.byteLength;
				}
				
				modelArtifacts.weightData = combined.buffer;
			}
			
			return modelArtifacts;
		}
	}

	tf.io.registerLoadRouter((url) => {
		if (url.startsWith('go://')) {
			return new GoFileHandler(url);
		}
		return null;
	});
	`

	_, err := r.VM.RunString(jsCode)
	return err
}
