package projectdiagrams

import "strings"

// Diagram placeholders are blocks. Pair display delimiters before removing
// either one, skipping escaped delimiters, comments and diagram bodies.
func splitDiagramDisplays(source string, diagrams []parsedDiagram) []parsedDiagram {
	result := diagrams[:0]
	start, first, next, consumed := -1, 0, 0, 0
	var close string
	for i := 0; i+1 < len(source) && (next < len(diagrams) || start >= 0); {
		if next < len(diagrams) && i == diagrams[next].ReplaceStart {
			i = diagrams[next].ReplaceEnd
			next++
			continue
		}
		if source[i] == '%' {
			i = skipLineComment(source, i)
			continue
		}
		token := source[i : i+2]
		switch {
		case token == close:
			if first < next {
				result = append(result, diagrams[consumed:first]...)
				group := splitDisplay(source, start, i, diagrams[first:next])
				result = append(result, group...)
				consumed = next
			}
			start, close = -1, ""
		case token == `\[`:
			start, first, close = i, next, `\]`
		case token == "$$" && start < 0:
			start, first, close = i, next, "$$"
		case source[i] != '\\':
			i++
			continue
		}
		i += 2
	}
	return append(result, diagrams[consumed:]...)
}

// Keep independent formulas in source order. A group, alignment or \left
// delimiter spanning a diagram must be typeset as a unit by the SVG worker.
func splitDisplay(source string, start, end int, group []parsedDiagram) []parsedDiagram {
	open, close := source[start:start+2], source[end:end+2]
	parts := make([]string, len(group)+1)
	pos := start + 2
	for i := range parts {
		stop := end
		if i < len(group) {
			stop = group[i].ReplaceStart
		}
		formula, balanced := displayFragment(source[pos:stop])
		if !balanced {
			// Different types can require incompatible TeX wrappers.
			for _, d := range group[1:] {
				if d.Type != group[0].Type {
					return group
				}
			}
			group[0].ReplaceStart, group[0].ReplaceEnd = start, end+2
			group[0].RenderSource = source[start : end+2]
			return group[:1]
		}
		if strings.Trim(formula, ".,;: \t\r\n") != "" {
			parts[i] = open + formula + close
		}
		if i < len(group) {
			pos = group[i].ReplaceEnd
		}
	}
	group[0].MathBefore = parts[0]
	group[0].ReplaceStart = start
	for i := range group {
		group[i].MathAfter = parts[i+1]
		group[i].ReplaceEnd = end + 2
		if i+1 < len(group) {
			group[i].ReplaceEnd = group[i+1].ReplaceStart
		}
	}
	return group
}

func skipLineComment(text string, i int) int {
	for i < len(text) && text[i] != '\n' {
		i++
	}
	return i
}

// Trim only boundary spacing. Keep internal TeX intact, and never let a
// trailing comment swallow a newly inserted closing delimiter.
func displayFragment(text string) (string, bool) {
	first, last, depth := -1, 0, 0
	for i := 0; i < len(text); {
		if isSpace(text[i]) {
			i++
			continue
		}
		if text[i] == '%' {
			i = skipLineComment(text, i)
			continue
		}
		start := i
		if name, next, ok := readCommandName(text, i); ok {
			i = next
			switch name {
			case "quad", "qquad", ",", ";", ":", "!", " ":
				continue
			case "begin", "left":
				depth++
			case "end", "right":
				depth--
			}
		} else {
			switch text[i] {
			case '{':
				depth++
			case '}':
				depth--
			}
			i++
		}
		if first < 0 {
			first = start
		}
		last = i
	}
	if first < 0 {
		return "", true
	}
	return text[first:last], depth == 0
}
