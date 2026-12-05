package projectdiagrams

import (
	"regexp"
	"sort"
	"strings"
)

var diagramControlPattern = regexp.MustCompile(`\\(?:[A-Za-z]+|[^A-Za-z])`)
var diagramMacroNamePattern = regexp.MustCompile(`^\\[A-Za-z]+$`)

// Standalone diagrams need the author's notation as well as their TikZ styles.
// Reuse the project's zero-argument math declarations; carry only the diagram's
// dependencies, never the complete preamble or commands invented by the renderer.
func collectDiagramMathPreamble(macros map[string]string, source string) string {
	selected := make(map[string]string)
	states := make(map[string]uint8)
	var visit func(string, int) bool
	visit = func(name string, depth int) bool {
		value, exists := macros[name]
		if !exists {
			return true
		}
		if states[name] != 0 {
			return states[name] == 2
		}
		if depth > 32 || !diagramMacroNamePattern.MatchString(name) || unsafeDiagramMacroControl(name) || !safeDiagramMacroValue(value) {
			states[name] = 3
			return false
		}
		states[name] = 1
		for _, dependency := range diagramControlPattern.FindAllString(value, -1) {
			if !visit(dependency, depth+1) {
				states[name] = 3
				return false
			}
		}
		states[name] = 2
		selected[name] = value
		return true
	}
	for _, name := range diagramControlPattern.FindAllString(source, -1) {
		visit(name, 0)
	}
	if len(selected) > maxDiagramPreambleDeclarations {
		return ""
	}
	names := make([]string, 0, len(selected))
	for name := range selected {
		names = append(names, name)
	}
	sort.Strings(names)
	var out strings.Builder
	for _, name := range names {
		// A declaration may intentionally replace an existing mathematical
		// symbol (e.g. \P). Do not silently keep a package's different meaning.
		out.WriteString(`\def` + name + `{` + selected[name] + "}\n")
		if out.Len() > maxDiagramPreambleBytes {
			return ""
		}
	}
	return strings.TrimSpace(out.String())
}

func safeDiagramMacroValue(value string) bool {
	if value == "" || len(value) > 4096 || strings.ContainsAny(value, "\x00#%\r\n") || strings.Contains(value, "^^") {
		return false
	}
	for _, control := range diagramControlPattern.FindAllString(value, -1) {
		if unsafeDiagramMacroControl(control) {
			return false
		}
	}
	return true
}

func unsafeDiagramMacroControl(control string) bool {
	name := strings.ToLower(strings.TrimPrefix(control, `\`))
	for _, prefix := range []string{"pdf", "lua", "open", "close", "read", "write", "every"} {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	switch name {
	case "input", "include", "includeonly", "usepackage", "requirepackage", "documentclass", "loadclass",
		"begin", "end", "endinput", "special", "immediate", "directlua", "catcode", "csname", "endcsname", "scantokens",
		"def", "gdef", "edef", "xdef", "let", "futurelet", "expandafter", "noexpand",
		"newcommand", "renewcommand", "providecommand", "declarerobustcommand", "newenvironment", "renewenvironment",
		"global", "long", "outer", "protected", "afterassignment", "aftergroup",
		"toks", "the", "meaning", "string", "escapechar", "endlinechar", "jobname",
		"loop", "repeat", "if", "ifx", "ifnum", "ifdim", "iftrue", "iffalse", "else", "fi":
		return true
	}
	return false
}
