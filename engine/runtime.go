package engine

import (
	"fmt"
	"io/ioutil"
	"strings"
	"time"

	"github.com/dop251/goja"
)

type Runtime struct {
	VM *goja.Runtime
}

func NewRuntime() *Runtime {
	vm := goja.New()
	r := &Runtime{VM: vm}
	r.enablePolyfills()
	return r
}

func (r *Runtime) enablePolyfills() {
	vm := r.VM

	// console.log
	console := vm.NewObject()
	console.Set("log", func(call goja.FunctionCall) goja.Value {
		args := make([]interface{}, len(call.Arguments))
		for i, arg := range call.Arguments {
			args[i] = arg.Export()
		}
		fmt.Println(args...)
		return nil
	})
	console.Set("warn", func(call goja.FunctionCall) goja.Value {
		args := make([]interface{}, len(call.Arguments))
		for i, arg := range call.Arguments {
			args[i] = arg.Export()
		}
		fmt.Println("WARN:", fmt.Sprint(args...))
		return nil
	})
	console.Set("error", func(call goja.FunctionCall) goja.Value {
		args := make([]interface{}, len(call.Arguments))
		for i, arg := range call.Arguments {
			args[i] = arg.Export()
		}
		fmt.Println("ERROR:", fmt.Sprint(args...))
		return nil
	})
	vm.Set("console", console)

	// global, window, self
	vm.Set("window", vm.GlobalObject())
	vm.Set("self", vm.GlobalObject())
	vm.Set("global", vm.GlobalObject())

	// setTimeout / clearTimeout
	vm.Set("setTimeout", func(call goja.FunctionCall) goja.Value {
		// Simplistic mock
		return vm.ToValue(0)
	})
	vm.Set("clearTimeout", func(call goja.FunctionCall) goja.Value {
		return goja.Undefined()
	})

	// performance.now
	performance := vm.NewObject()
	start := time.Now()
	performance.Set("now", func(call goja.FunctionCall) goja.Value {
		return vm.ToValue(float64(time.Since(start).Milliseconds()))
	})
	vm.Set("performance", performance)
}

func (r *Runtime) LoadTFJS(path string) error {
	script, err := ioutil.ReadFile(path)
	if err != nil {
		return err
	}

	// Strip source map comment to avoid Goja trying to load it
	s := string(script)
	if idx := strings.LastIndex(s, "//# sourceMappingURL="); idx != -1 {
		s = s[:idx]
	}

	_, err = r.VM.RunString(s)
	if err != nil {
		return err
	}

	// Set backend to CPU
	_, err = r.VM.RunString(`
		tf.setBackend('cpu');
		console.log("TFJS Backend set to:", tf.getBackend());
	`)
	return err
}
