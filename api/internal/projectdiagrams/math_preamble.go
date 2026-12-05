package projectdiagrams

import (
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/rinspacehq/rinspace-renderer/api/internal/projectcore"
)

var diagramControlPattern = regexp.MustCompile(`\\(?:[A-Za-z]+|[^A-Za-z])`)
var diagramMacroNamePattern = regexp.MustCompile(`^\\[A-Za-z]+$`)

// Standalone diagrams need the author's notation as well as their TikZ styles.
// Reuse the project's parsed math declarations; carry only the diagram's
// dependencies, never the complete preamble or commands invented by the renderer.
func collectDiagramMathPreamble(macros map[string]projectcore.MathMacroDefinition, source string) string {
	selected := make(map[string]projectcore.MathMacroDefinition)
	states := make(map[string]uint8)
	var visit func(string, int) bool
	visit = func(name string, depth int) bool {
		definition, exists := macros[name]
		if !exists {
			return true
		}
		if states[name] != 0 {
			return states[name] == 2
		}
		if depth > 32 || !diagramMacroNamePattern.MatchString(name) || unsafeDiagramMacroControl(name) || !safeDiagramMacroDefinition(definition) {
			states[name] = 3
			return false
		}
		states[name] = 1
		context := definition.Expansion
		if definition.DefaultArgument != nil {
			context += "\n" + *definition.DefaultArgument
		}
		for _, dependency := range diagramControlPattern.FindAllString(context, -1) {
			if !visit(dependency, depth+1) {
				states[name] = 3
				return false
			}
		}
		states[name] = 2
		selected[name] = definition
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
		definition := selected[name]
		if definition.Arguments == 0 && !definition.Robust {
			out.WriteString(`\def` + name + `{` + definition.Expansion + "}\n")
		} else {
			if definition.Robust {
				out.WriteString(`\DeclareRobustCommand`)
			} else {
				out.WriteString(`\providecommand{` + name + "}{}\n")
				out.WriteString(`\renewcommand`)
			}
			if definition.Starred {
				out.WriteByte('*')
			}
			out.WriteString(`{` + name + `}`)
			if definition.Arguments > 0 {
				out.WriteString(`[` + strconv.Itoa(definition.Arguments) + `]`)
			}
			if definition.DefaultArgument != nil {
				out.WriteString(`[` + *definition.DefaultArgument + `]`)
			}
			out.WriteString(`{` + definition.Expansion + "}\n")
		}
		if out.Len() > maxDiagramPreambleBytes {
			return ""
		}
	}
	return strings.TrimSpace(out.String())
}

func safeDiagramMacroDefinition(definition projectcore.MathMacroDefinition) bool {
	if definition.Arguments < 0 || definition.Arguments > 9 || !safeDiagramMacroValue(definition.Expansion, definition.Arguments) {
		return false
	}
	return definition.DefaultArgument == nil || definition.Arguments > 0 && safeDiagramMacroValue(*definition.DefaultArgument, 0)
}

func safeDiagramMacroValue(value string, arguments int) bool {
	if len(value) > 4096 || strings.ContainsRune(value, 0) || strings.Contains(value, "^^") {
		return false
	}
	for cursor := 0; cursor < len(value); cursor++ {
		if value[cursor] == '\\' && cursor+1 < len(value) {
			cursor++
			continue
		}
		if value[cursor] == '%' {
			return false
		}
		if value[cursor] == '#' {
			if cursor+1 >= len(value) || value[cursor+1] < '1' || value[cursor+1] > byte('0'+arguments) {
				return false
			}
			cursor++
		}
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
