package workflow

import "testing"

func TestParseSymbolLine(t *testing.T) {
	sym, ok := parseSymbolLine("go", `func add(a, b int) int {`)
	if !ok || sym.Name != "add" {
		t.Fatalf("expected go function parse, got ok=%v sym=%+v", ok, sym)
	}

	sym, ok = parseSymbolLine("ts", `export function compute(x: number) {`)
	if !ok || sym.Name != "compute" {
		t.Fatalf("expected ts function parse, got ok=%v sym=%+v", ok, sym)
	}

	_, ok = parseSymbolLine("py", `__version__ = "1.0.0"`)
	if ok {
		t.Fatalf("did not expect symbol parse for non-function line")
	}
}
