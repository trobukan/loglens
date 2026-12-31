package main

import (
	"bufio"
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"
)

type entry struct {
	Path   string `json:"path"`
	Status int    `json:"status"`
}

func report(input io.Reader) (string, error) {
	statuses := make(map[int]int)
	failures := make(map[string]int)
	valid, invalid := 0, 0
	scanner := bufio.NewScanner(input)
	scanner.Buffer(nil, 1024*1024)
	for scanner.Scan() {
		var row entry
		if err := json.Unmarshal(scanner.Bytes(), &row); err != nil ||
			strings.TrimSpace(row.Path) == "" || row.Status < 100 || row.Status > 599 {
			invalid++
			continue
		}
		valid++
		statuses[row.Status]++
		if row.Status >= 400 {
			failures[row.Path]++
		}
	}
	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("leer registros: %w", err)
	}

	var out strings.Builder
	fmt.Fprintf(&out, "Solicitudes válidas: %d\nLíneas inválidas: %d\n", valid, invalid)
	fmt.Fprintln(&out, "\nEstados HTTP:")
	for _, status := range slices.Sorted(maps.Keys(statuses)) {
		fmt.Fprintf(&out, "%d: %d\n", status, statuses[status])
	}
	paths := slices.SortedFunc(maps.Keys(failures), func(a, b string) int {
		if diff := cmp.Compare(failures[b], failures[a]); diff != 0 {
			return diff
		}
		return strings.Compare(a, b)
	})
	fmt.Fprintln(&out, "\nRutas con más errores (4xx y 5xx):")
	for _, path := range paths[:min(5, len(paths))] {
		fmt.Fprintf(&out, "%q: %d\n", path, failures[path])
	}
	return out.String(), nil
}

func run(args []string, stdin io.Reader, stdout io.Writer) error {
	if len(args) > 1 {
		return fmt.Errorf("uso: loglens [archivo.jsonl]")
	}
	if len(args) == 1 && args[0] != "-" {
		file, err := os.Open(args[0])
		if err != nil {
			return fmt.Errorf("abrir archivo: %w", err)
		}
		defer file.Close()
		stdin = file
	}
	text, err := report(stdin)
	if err != nil {
		return err
	}
	_, err = io.WriteString(stdout, text)
	return err
}

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "loglens:", err)
		os.Exit(1)
	}
}
