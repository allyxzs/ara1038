package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

const porta = 10380

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func serve() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			writeJSON(w, 404, map[string]string{"error": "not found"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(pageHTML))
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"ok": true, "agente": "ara1038", "porta": porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		res, _ := Assess(demoInput())
		writeJSON(w, 200, map[string]any{"agent": "ara1038", "reference_date": "2026-12-17", "input": demoInput(), "result": res})
	})
	assess := func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 405, map[string]string{"error": "POST only"})
			return
		}
		var in AssessInput
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		res, err := Assess(in)
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, res)
	}
	mux.HandleFunc("/api/assess", assess)
	mux.HandleFunc("/api/avaliar", assess)
	fmt.Printf("ARA 1038 at http://127.0.0.1:%d\n", porta)
	if err := http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), mux); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func main() {
	args := os.Args[1:]
	// accept --lang en|pt|es anywhere (CLI output stays JSON)
	filtered := []string{}
	for i := 0; i < len(args); i++ {
		if args[i] == "--lang" && i+1 < len(args) {
			i++
			continue
		}
		filtered = append(filtered, args[i])
	}
	if len(filtered) == 0 {
		fmt.Fprintln(os.Stderr, "usage: ara1038 [--version] demo|assess <file>|grafico [path]|serve")
		os.Exit(2)
	}
	switch filtered[0] {
	case "--version", "-V":
		fmt.Println("ara1038 1.0.0")
	case "demo":
		res, _ := Assess(demoInput())
		out, _ := json.MarshalIndent(map[string]any{"agent": "ara1038", "reference_date": "2026-12-17", "input": demoInput(), "result": res}, "", "  ")
		fmt.Println(string(out))
	case "serve":
		serve()
	case "grafico":
		if len(filtered) > 1 {
			if err := os.WriteFile(filtered[1], []byte(graficoSVG()), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		} else {
			fmt.Print(graficoSVG())
		}
	case "assess", "avaliar":
		if len(filtered) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1038 assess <file.json>")
			os.Exit(2)
		}
		data, err := os.ReadFile(filtered[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var in AssessInput
		if err := json.Unmarshal(data, &in); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		res, err := Assess(in)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(2)
		}
		out, _ := json.MarshalIndent(res, "", "  ")
		fmt.Println(string(out))
	default:
		fmt.Fprintln(os.Stderr, "unknown command:", filtered[0])
		os.Exit(2)
	}
}
