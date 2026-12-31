package main

import (
	"os"
	"strings"
	"testing"
)

func TestDemo(t *testing.T) {
	const file = "testdata/access.jsonl"
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	const want = `Solicitudes válidas: 100
Líneas inválidas: 1

Estados HTTP:
200: 72
404: 12
500: 16

Rutas con más errores (4xx y 5xx):
"/orders": 7
"/login": 6
"/users": 5
"/search": 4
"/products": 3
`
	for _, args := range [][]string{nil, {"-"}, {file}} {
		var out strings.Builder
		if err := run(args, strings.NewReader(string(data)), &out); err != nil {
			t.Fatal(err)
		}
		if out.String() != want {
			t.Errorf("argumentos %v: informe inesperado:\n%s", args, out.String())
		}
	}
}

func TestValidationAndTies(t *testing.T) {
	got, err := report(strings.NewReader(`{"path":"/z","status":400}
{"status":200}
{"path":"/","status":600}
{"path":"/","status":99}
{"path":"/","status":399}
{"path":"/a","status":599}
`))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "Líneas inválidas: 3\n") ||
		!strings.HasSuffix(got, "(4xx y 5xx):\n\"/a\": 1\n\"/z\": 1\n") {
		t.Fatal(got)
	}
}
