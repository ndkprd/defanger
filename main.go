package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"gitlab.com/endekasoft/defanger/internal/defang"
	"gitlab.com/endekasoft/defanger/internal/server"
)

func main() {
	var (
		filePath   string
		outPath    string
		format     string
		serverMode bool
		port       int
	)

	flag.StringVar(&filePath, "file", "", "")
	flag.StringVar(&filePath, "f", "", "")
	flag.StringVar(&outPath, "out", "", "")
	flag.StringVar(&outPath, "o", "", "")
	flag.StringVar(&format, "format", "plain", "")
	flag.BoolVar(&serverMode, "server", false, "")
	flag.BoolVar(&serverMode, "S", false, "")
	flag.IntVar(&port, "port", 8080, "")
	flag.IntVar(&port, "p", 8080, "")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "usage: defanger [flags] [input...]\n\nflags:\n")
		fmt.Fprintf(os.Stderr, "  -f, --file <path>   input file, one entry per line (use - for stdin)\n")
		fmt.Fprintf(os.Stderr, "  -o, --out <path>    output file path (default: stdout)\n")
		fmt.Fprintf(os.Stderr, "      --format <fmt>  output format: plain or json (default: plain)\n")
		fmt.Fprintf(os.Stderr, "  -S, --server        start HTTP server with web UI and JSON API\n")
		fmt.Fprintf(os.Stderr, "  -p, --port <n>      server port (default: 8080)\n")
	}

	flag.Parse()

	if serverMode {
		server.Start(port)
		return
	}

	inputs := flag.Args()
	var stdinConsumed bool

	if filePath == "-" {
		stdinInputs, err := readFrom(os.Stdin)
		if err != nil {
			fatalf("read stdin: %v", err)
		}
		if len(stdinInputs) == 0 {
			fatalf("no entries found in stdin")
		}
		inputs = append(inputs, stdinInputs...)
		stdinConsumed = true
	} else if filePath != "" {
		fileInputs, err := readLines(filePath)
		if err != nil {
			fatalf("read file: %v", err)
		}
		if len(fileInputs) == 0 {
			fatalf("no entries found in %q (file empty or all lines are blank/comments)", filePath)
		}
		inputs = append(inputs, fileInputs...)
	}

	if !stdinConsumed && stdinIsPiped() {
		stdinInputs, err := readFrom(os.Stdin)
		if err != nil {
			fatalf("read stdin: %v", err)
		}
		inputs = append(inputs, stdinInputs...)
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

	if err := writeOutput(results, format, outPath); err != nil {
		fatalf("write output: %v", err)
	}
}

func readLines(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return readFrom(f)
}

func readFrom(r io.Reader) ([]string, error) {
	var lines []string
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		lines = append(lines, line)
	}
	return lines, sc.Err()
}

func stdinIsPiped() bool {
	fi, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice == 0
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
