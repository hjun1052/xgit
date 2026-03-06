package workflow

import (
	"context"
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/hjun1052/xgit/internal/gitutil"
	"github.com/hjun1052/xgit/internal/ui"
)

type DeadcodeOptions struct {
	Lang            string
	IncludeExported bool
	Max             int
}

type deadSymbol struct {
	Name     string
	File     string
	Line     int
	Kind     string
	Refs     int
	Exported bool
}

func RunDeadcode(_ context.Context, _ *cfgpkg.Config, opts DeadcodeOptions) error {
	if err := gitutil.EnsureRepository(); err != nil {
		return err
	}
	files, err := gitutil.TrackedFiles()
	if err != nil {
		return err
	}
	if len(files) == 0 {
		fmt.Println("No tracked files.")
		return nil
	}

	lang := strings.ToLower(strings.TrimSpace(opts.Lang))
	if lang == "" {
		lang = detectDeadcodeLang(files)
	}
	if lang == "" {
		return fmt.Errorf("could not detect language; pass --lang")
	}

	defs, err := collectSymbolDefinitions(files, lang)
	if err != nil {
		return err
	}
	if len(defs) == 0 {
		fmt.Printf("%s\n", ui.Warning(fmt.Sprintf("No symbol definitions found for language=%s", lang)))
		return nil
	}

	candidates := make([]deadSymbol, 0)
	for _, def := range defs {
		if !opts.IncludeExported && def.Exported {
			continue
		}
		refsRaw, err := gitutil.GrepWordSymbol(def.Name)
		if err != nil {
			return err
		}
		refs := countNonEmptyLines(refsRaw)
		def.Refs = refs
		if refs <= 1 {
			candidates = append(candidates, def)
		}
	}

	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].File == candidates[j].File {
			return candidates[i].Line < candidates[j].Line
		}
		return candidates[i].File < candidates[j].File
	})

	max := opts.Max
	if max <= 0 {
		max = 100
	}
	if len(candidates) > max {
		candidates = candidates[:max]
	}

	if len(candidates) == 0 {
		fmt.Println(ui.Success("No obvious dead-code candidates found."))
		return nil
	}

	fmt.Printf("%s language=%s\n", ui.Bold("Deadcode candidates (heuristic):"), lang)
	for _, c := range candidates {
		fmt.Printf("- %s:%d  %s %s (refs=%d)\n", c.File, c.Line, c.Kind, c.Name, c.Refs)
	}
	fmt.Println(ui.Muted("Tip: this is heuristic output; validate before deleting."))
	return nil
}

func detectDeadcodeLang(files []string) string {
	has := func(suffix string) bool {
		for _, f := range files {
			if strings.HasSuffix(f, suffix) {
				return true
			}
		}
		return false
	}
	switch {
	case has(".go"):
		return "go"
	case has(".ts") || has(".tsx"):
		return "ts"
	case has(".js") || has(".jsx"):
		return "js"
	case has(".py"):
		return "py"
	default:
		return ""
	}
}

func collectSymbolDefinitions(files []string, lang string) ([]deadSymbol, error) {
	var defs []deadSymbol
	for _, file := range files {
		if shouldSkipDeadcodeFile(file) {
			continue
		}
		ext := strings.ToLower(filepath.Ext(file))
		if !matchesLangExt(lang, ext) {
			continue
		}
		content, err := gitutil.ReadFile(file)
		if err != nil {
			return nil, err
		}
		lines := strings.Split(content, "\n")
		for i, line := range lines {
			if sym, ok := parseSymbolLine(lang, strings.TrimSpace(line)); ok {
				sym.File = file
				sym.Line = i + 1
				defs = append(defs, sym)
			}
		}
	}
	return defs, nil
}

func shouldSkipDeadcodeFile(path string) bool {
	lower := strings.ToLower(path)
	return strings.HasSuffix(lower, "_test.go") ||
		strings.HasSuffix(lower, ".test.ts") ||
		strings.HasSuffix(lower, ".test.js") ||
		strings.HasSuffix(lower, ".spec.ts") ||
		strings.HasSuffix(lower, ".spec.js")
}

func matchesLangExt(lang, ext string) bool {
	switch lang {
	case "go":
		return ext == ".go"
	case "ts":
		return ext == ".ts" || ext == ".tsx"
	case "js":
		return ext == ".js" || ext == ".jsx"
	case "py":
		return ext == ".py"
	default:
		return false
	}
}

var (
	goFuncRe  = regexp.MustCompile(`^func\s+(?:\([^)]+\)\s*)?([A-Za-z_][A-Za-z0-9_]*)\s*\(`)
	jsFuncRe  = regexp.MustCompile(`^(?:export\s+)?function\s+([A-Za-z_$][A-Za-z0-9_$]*)\s*\(`)
	jsArrowRe = regexp.MustCompile(`^(?:export\s+)?(?:const|let|var)\s+([A-Za-z_$][A-Za-z0-9_$]*)\s*=\s*(?:async\s*)?(?:\([^)]*\)|[A-Za-z_$][A-Za-z0-9_$]*)\s*=>`)
	pyFuncRe  = regexp.MustCompile(`^def\s+([A-Za-z_][A-Za-z0-9_]*)\s*\(`)
)

func parseSymbolLine(lang, line string) (deadSymbol, bool) {
	match := func(re *regexp.Regexp) (string, bool) {
		m := re.FindStringSubmatch(line)
		if len(m) < 2 {
			return "", false
		}
		return m[1], true
	}

	switch lang {
	case "go":
		name, ok := match(goFuncRe)
		if !ok || name == "init" {
			return deadSymbol{}, false
		}
		return deadSymbol{Name: name, Kind: "func", Exported: isExportedIdentifier(name)}, true
	case "js", "ts":
		if name, ok := match(jsFuncRe); ok {
			return deadSymbol{Name: name, Kind: "function", Exported: false}, true
		}
		if name, ok := match(jsArrowRe); ok {
			return deadSymbol{Name: name, Kind: "arrow", Exported: false}, true
		}
	case "py":
		name, ok := match(pyFuncRe)
		if !ok || strings.HasPrefix(name, "__") {
			return deadSymbol{}, false
		}
		return deadSymbol{Name: name, Kind: "def", Exported: false}, true
	}
	return deadSymbol{}, false
}

func isExportedIdentifier(name string) bool {
	if name == "" {
		return false
	}
	runes := []rune(name)
	if len(runes) == 0 {
		return false
	}
	return unicode.IsUpper(runes[0])
}

func countNonEmptyLines(s string) int {
	n := 0
	for _, line := range strings.Split(strings.TrimSpace(s), "\n") {
		if strings.TrimSpace(line) != "" {
			n++
		}
	}
	return n
}
