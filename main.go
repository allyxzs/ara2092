package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

func printJSON(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

func usage() {
	fmt.Println("ara2092 — AI Music Futures Notebook " + versao)
	fmt.Println("usage: ara2092 demo | analyze <projeto.json> | grafico <saida.svg> | serve | --version")
}

func main() {
	args := os.Args[1:]
	// accept (and ignore for JSON output) --lang en|pt|es anywhere
	filtered := args[:0]
	for i := 0; i < len(args); i++ {
		if args[i] == "--lang" && i+1 < len(args) {
			i++
			continue
		}
		filtered = append(filtered, args[i])
	}
	args = filtered
	if len(args) == 0 {
		usage()
		return
	}
	switch args[0] {
	case "--version", "version":
		fmt.Println("ara2092 " + versao)
	case "demo":
		r, err := analyze(demoProject())
		if err != nil {
			fatal(err)
		}
		printJSON(r)
	case "analyze":
		if len(args) < 2 {
			fatal(fmt.Errorf("analyze needs a JSON file"))
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fatal(err)
		}
		var p Project
		if err := json.Unmarshal(data, &p); err != nil {
			fatal(err)
		}
		r, err := analyze(p)
		if err != nil {
			fatal(err)
		}
		printJSON(r)
	case "grafico":
		if len(args) < 2 {
			fatal(fmt.Errorf("grafico needs an output path"))
		}
		r, _ := analyze(demoProject())
		if err := os.WriteFile(args[1], []byte(chartSVG(r)), 0o644); err != nil {
			fatal(err)
		}
		fmt.Println("wrote " + args[1])
	case "serve":
		addr := fmt.Sprintf("127.0.0.1:%d", portaPadrao)
		fmt.Println("ARA 2092 at http://" + addr)
		if err := http.ListenAndServe(addr, handler()); err != nil {
			fatal(err)
		}
	default:
		usage()
		os.Exit(2)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
