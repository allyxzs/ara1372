package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func printSummary(s Summary, lang string) {
	titles := map[string]string{
		"en": "ARA 1372 — Indigenous Languages Archive (fictional demo, 2026-12-17)",
		"pt": "ARA 1372 — Arquivo de Línguas Originárias (demo fictícia, 2026-12-17)",
		"es": "ARA 1372 — Archivo de Lenguas Originarias (demo ficticia, 2026-12-17)",
	}
	fmt.Println(titles[lang])
	for _, it := range s.Items {
		fmt.Printf("- %-52s %7s  %v\n", it.Title, it.Badge, it.Flags)
	}
	fmt.Printf("%v records · mean score %.1f · %v total minutes · %v at risk · by access %v · warnings %v\n",
		s.Metrics["records"], s.Metrics["mean_score"], s.Metrics["total_minutes"],
		s.Metrics["at_risk"], s.ByAccess, s.Warnings)
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) && (args[i+1] == "pt" || args[i+1] == "es") {
			return args[i+1]
		}
	}
	return "en"
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1372 1.0.0")
	case "demo":
		s, err := Audit(DemoRecords())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "audit", "auditar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1372 audit exemplo/registros.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req auditRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		s, err := Audit(req.Records)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | audit <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
