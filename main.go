package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func printJSON(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.Encode(v)
}

func main() {
	args := []string{}
	for i := 1; i < len(os.Args); i++ {
		if os.Args[i] == "--lang" {
			if i+1 >= len(os.Args) || (os.Args[i+1] != "en" && os.Args[i+1] != "pt" && os.Args[i+1] != "es") {
				fmt.Fprintln(os.Stderr, "error: --lang must be en|pt|es")
				os.Exit(2)
			}
			i++
			continue
		}
		args = append(args, os.Args[i])
	}
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1944 1.0.0")
	case "demo":
		res, err := planAtlas(demoInput())
		if err != nil {
			fatal(err)
		}
		printJSON(res)
	case "atlas":
		if len(args) < 2 {
			fatal(fmt.Errorf("usage: ara1944 atlas <file.json>"))
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fatal(err)
		}
		var in AtlasInput
		if err := json.Unmarshal(data, &in); err != nil {
			fatal(err)
		}
		res, err := planAtlas(in)
		if err != nil {
			fatal(err)
		}
		printJSON(res)
	case "grafico":
		path := "assets/grafico.svg"
		if len(args) > 1 {
			path = args[1]
		}
		if err := os.WriteFile(path, []byte(graficoSVG()), 0o644); err != nil {
			fatal(err)
		}
		fmt.Println(path)
	case "serve":
		if err := serve(); err != nil {
			fatal(err)
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: ara1944 demo|atlas <file.json>|grafico [path]|serve|--version [--lang en|pt|es]")
		os.Exit(2)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
