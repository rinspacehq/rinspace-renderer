package projectcore

import (
	"strconv"
	"strings"
)

// MathMacroDefinition retains TeX arguments instead of substituting a guessed
// zero-argument expansion. Consumers must apply their own execution policy.
type MathMacroDefinition struct {
	Expansion       string
	Arguments       int
	DefaultArgument *string
	Starred         bool
	Robust          bool
}

// CollectMathDefinitions is shared notation parsing for project consumers. It
// understands balanced, multiline LaTeX declarations and simple undelimited
// TeX definitions. It does not execute TeX conditionals or expand arbitrary code.
func CollectMathDefinitions(files []File) map[string]MathMacroDefinition {
	definitions := make(map[string]MathMacroDefinition)
	attempts := 0
	for _, file := range files {
		if file.Encoding == "base64" || (fileKind(file.Path) != "tex" && fileKind(file.Path) != "style") {
			continue
		}
		collectMathDefinitions(file.Body, definitions, &attempts)
	}
	return definitions
}

func collectMathDefinitions(source string, definitions map[string]MathMacroDefinition, attempts *int) {
	for cursor := 0; cursor < len(source) && *attempts < 4096; {
		if source[cursor] == '%' {
			cursor = skipMathComment(source, cursor)
			continue
		}
		if source[cursor] != '\\' {
			cursor++
			continue
		}
		command, next := readControlSequence(source, cursor)
		cursor = next
		if command == `\verb` {
			if cursor < len(source) && source[cursor] == '*' {
				cursor++
			}
			if cursor < len(source) {
				delimiter := source[cursor]
				cursor++
				for cursor < len(source) && source[cursor] != delimiter && source[cursor] != '\n' {
					cursor++
				}
				if cursor < len(source) {
					cursor++
				}
			}
			continue
		}
		if command == `\begin` {
			environment, after, ok := readMathGroup(source, cursor, '{', '}')
			if ok {
				cursor = after
				switch strings.TrimSpace(environment) {
				case "verbatim", "verbatim*", "Verbatim", "lstlisting", "minted", "comment":
					if end := strings.Index(source[cursor:], `\end{`+environment+`}`); end >= 0 {
						cursor += end + len(`\end{`+environment+`}`)
					} else {
						return
					}
				}
			}
			continue
		}
		if command != `\newcommand` && command != `\renewcommand` && command != `\providecommand` &&
			command != `\DeclareRobustCommand` && command != `\DeclareMathOperator` && command != `\def` {
			continue
		}
		*attempts++
		definition := MathMacroDefinition{Robust: command == `\DeclareRobustCommand`}
		start := skipMathWhitespace(source, cursor)
		if start < len(source) && source[start] == '*' && command != `\def` {
			definition.Starred = true
			start++
		}
		name, afterName, ok := readMathMacroName(source, start)
		if !ok {
			continue
		}
		cursor = skipMathWhitespace(source, afterName)
		if command == `\def` {
			for cursor+1 < len(source) && source[cursor] == '#' && source[cursor+1] == byte('1'+definition.Arguments) {
				definition.Arguments++
				cursor += 2
			}
			definition.Starred = true // plain \def is non-long
		} else if cursor < len(source) && source[cursor] == '[' && command != `\DeclareMathOperator` {
			count, afterCount, countOK := readMathGroup(source, cursor, '[', ']')
			number, err := strconv.Atoi(strings.TrimSpace(count))
			if !countOK || err != nil || number < 0 || number > 9 {
				continue
			}
			definition.Arguments = number
			cursor = skipMathWhitespace(source, afterCount)
			if cursor < len(source) && source[cursor] == '[' {
				value, afterValue, valueOK := readMathGroup(source, cursor, '[', ']')
				if !valueOK || number == 0 {
					continue
				}
				definition.DefaultArgument = &value
				cursor = skipMathWhitespace(source, afterValue)
			}
		}
		value, afterValue, valueOK := readMathGroup(source, cursor, '{', '}')
		if !valueOK || definition.Arguments > 9 {
			continue
		}
		cursor = afterValue
		if command == `\DeclareMathOperator` {
			operator := `\operatorname`
			if definition.Starred {
				operator += "*"
			}
			value = operator + "{" + value + "}"
		}
		definition.Expansion = value
		if _, exists := definitions[name]; command != `\providecommand` || !exists {
			definitions[name] = definition
		}
	}
}

func readMathMacroName(source string, start int) (string, int, bool) {
	start = skipMathWhitespace(source, start)
	if start < len(source) && source[start] == '{' {
		name, after, ok := readMathGroup(source, start, '{', '}')
		name = strings.TrimSpace(name)
		control, next := readControlSequence(name, 0)
		return name, after, ok && len(control) > 1 && next == len(name)
	}
	control, next := readControlSequence(source, start)
	return control, next, len(control) > 1
}

func skipMathComment(source string, start int) int {
	if end := strings.IndexByte(source[start:], '\n'); end >= 0 {
		return start + end + 1
	}
	return len(source)
}

func skipMathWhitespace(source string, start int) int {
	for start < len(source) {
		if source[start] == '%' {
			start = skipMathComment(source, start)
		} else if strings.ContainsRune(" \r\n\t", rune(source[start])) {
			start++
		} else {
			break
		}
	}
	return start
}

// TeX comments consume the newline. Escaped braces and percent signs remain
// literal tokens; brackets inside brace groups cannot close an optional value.
func readMathGroup(source string, start int, open, close byte) (string, int, bool) {
	start = skipMathWhitespace(source, start)
	if start >= len(source) || source[start] != open {
		return "", start, false
	}
	var out strings.Builder
	depth, braces := 1, 0
	for cursor := start + 1; cursor < len(source); {
		if out.Len() > 16<<10 {
			return "", start, false
		}
		switch source[cursor] {
		case '%':
			cursor = skipMathComment(source, cursor)
			continue
		case '\\':
			control, next := readControlSequence(source, cursor)
			out.WriteString(control)
			cursor = next
			continue
		}
		character := source[cursor]
		if open == '[' {
			if character == '{' {
				braces++
			} else if character == '}' {
				braces--
			}
		}
		if braces == 0 || open == '{' {
			if character == open {
				depth++
			} else if character == close {
				depth--
				if depth == 0 {
					return out.String(), cursor + 1, true
				}
			}
		}
		out.WriteByte(character)
		cursor++
	}
	return "", start, false
}
