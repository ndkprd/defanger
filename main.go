package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"gitlab.com/endekasoft/defanger/internal/defang"
	"gitlab.com/endekasoft/defanger/internal/server"
)

func main() {
	var (
		filePath   = flag.String("file", "", "input file with one entry per line (# comments and blank lines skipped)")
		outPath    = flag.String("out", "", "output file path (default: stdout)")
		format     = flag.String("format", "plain", "output format: plain or json")
		serverMode = flag.Bool("server", false, "start HTTP server with web UI and JSON API")
		port       = flag.Int("port", 8080, "server port")
	)
	flag.Parse()

	if *serverMode {
		server.Start(*port)
		return
	}

	inputs := flag.Args()

	if *filePath != "" {
		fileInputs, err := readLines(*filePath)
		if err != nil {
			fatalf("read file: %v", err)
		}
		inputs = append(inputs, fileInputs...)
	}

	if len(inputs) == 0 {
		flag.Usage()
		os.Exit(1)
	}

	results := make([]defang.Result, 0, len(inputs))
	for _, in := range inputs {
		r, err := defang.Defang(in)
		if err != nil {
			fatalf("%v", err)
		}
		results = append(results, r)
	}

	if err := writeOutput(results, *format, *outPath); err != nil {
		fatalf("write output: %v", err)
	}
}

func readLines(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var lines []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		lines = append(lines, line)
	}
	return lines, sc.Err()
}

func writeOutput(results []defang.Result, format, outPath string) error {
	out := os.Stdout
	if outPath != "" {
		f, err := os.Create(outPath)
		if err != nil {
			return err
		}
		defer f.Close()
		out = f
	}

	if format == "json" {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		return enc.Encode(results)
	}

	for _, r := range results {
		fmt.Fprintln(out, r.Defanged)
	}
	return nil
}

func fatalf(msg string, args ...any) {
	fmt.Fprintf(os.Stderr, "defanger: "+msg+"\n", args...)
	os.Exit(1)
}
