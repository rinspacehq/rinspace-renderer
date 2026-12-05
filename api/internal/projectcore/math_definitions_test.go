package projectcore

import (
	"strings"
	"testing"
)

func TestMathDefinitionsPreserveArgumentsDefaultsAndMultilineTeX(t *testing.T) {
	files := []File{{Path: "notation.sty", Kind: "style", Body: `
\newcommand* % declaration can span comments
 {\Category}[1]{\mathsf{#1}}
\newcommand{\Pair}[2][{x}]{
 \left(#1,\Category{#2}\right)
}
\DeclareRobustCommand{\Triple}[3]{(#1,#2,#3)}
\def\Arrow#1#2{#1\longrightarrow #2}
\DeclareMathOperator*{\Limit}{lim}
\newcommand{\Joined}{ab% no extra space in the replacement
cd}
\newcommand{\Percent}{100\%}
\newcommand{\Existing}{first}
\providecommand{\Existing}{second}
\renewcommand{\Existing}{third}
`}}
	got := CollectMathDefinitions(files)
	if got[`\Category`].Arguments != 1 || !got[`\Category`].Starred || got[`\Category`].Expansion != `\mathsf{#1}` {
		t.Fatalf("lost single-argument definition: %+v", got[`\Category`])
	}
	pair := got[`\Pair`]
	if pair.Arguments != 2 || pair.DefaultArgument == nil || *pair.DefaultArgument != `{x}` || !strings.Contains(pair.Expansion, `\Category{#2}`) {
		t.Fatalf("lost multiline optional-argument definition: %+v", pair)
	}
	if got[`\Triple`].Arguments != 3 || !got[`\Triple`].Robust || got[`\Arrow`].Arguments != 2 || got[`\Limit`].Expansion != `\operatorname*{lim}` {
		t.Fatalf("lost arity, primitive definition or operator limits: %+v", got)
	}
	if got[`\Joined`].Expansion != "abcd" || got[`\Percent`].Expansion != `100\%` || got[`\Existing`].Expansion != "third" {
		t.Fatalf("changed TeX comment or declaration semantics: %+v", got)
	}
	legacy := CollectMathMacros(files)
	if _, exists := legacy[`\Category`]; exists || legacy[`\Limit`] != `\operatorname*{lim}` || legacy[`\Joined`] != "abcd" {
		t.Fatalf("legacy zero-argument consumer did not use the shared parser: %+v", legacy)
	}
}

func TestMathDefinitionsIgnoreLiteralExamplesAndUnsupportedSignatures(t *testing.T) {
	got := CollectMathDefinitions([]File{{Path: "main.tex", Kind: "tex", Body: `
% \newcommand{\Commented}{bad}
\verb|\newcommand{\InlineExample}{bad}|
\begin{verbatim}
\newcommand{\LiteralExample}{bad}
\end{verbatim}
\begin{lstlisting}
\def\ListingExample{bad}
\end{lstlisting}
\newcommand{\TooMany}[10]{bad}
\def\Delimited#1,#2{bad}
\newcommand{\BadDefault}[0][x]{bad}
\newcommand{\EscapedBraces}{\{x\}}
\newcommand{\Valid}[1]{\mathcal{#1}}
`}, {Path: "ignored.tex", Kind: "tex", Encoding: "base64", Body: `\newcommand{\Binary}{bad}`}})
	for _, name := range []string{`\Commented`, `\InlineExample`, `\LiteralExample`, `\ListingExample`, `\TooMany`, `\Delimited`, `\BadDefault`, `\Binary`} {
		if _, exists := got[name]; exists {
			t.Fatalf("treated literal or invalid declaration as active notation: %s", name)
		}
	}
	if got[`\EscapedBraces`].Expansion != `\{x\}` || got[`\Valid`].Arguments != 1 {
		t.Fatalf("lost valid declarations after skipped examples: %+v", got)
	}
}

func TestMathDefinitionsProvideCommandDoesNotOverwriteProjectNotation(t *testing.T) {
	got := CollectMathDefinitions([]File{{Path: "main.tex", Kind: "tex", Body: `\newcommand{\A}{first}
\providecommand{\A}{second}`}})
	if got[`\A`].Expansion != "first" {
		t.Fatalf("providecommand replaced existing project notation: %+v", got)
	}
}

func TestMathDefinitionParsingBoundsMalformedAndOversizedInput(t *testing.T) {
	files := []File{{Path: "main.tex", Kind: "tex", Body: `\newcommand{\Huge}{` + strings.Repeat("x", 17<<10) + "}\n" +
		strings.Repeat(`\newcommand{\Malformed}[bad]`, 4100) + `\newcommand{\AfterLimit}{late}`}}
	got := CollectMathDefinitions(files)
	if _, exists := got[`\Huge`]; exists {
		t.Fatal("accepted an oversized declaration")
	}
	if _, exists := got[`\AfterLimit`]; exists {
		t.Fatal("unbounded invalid declarations bypassed the project parsing limit")
	}
}
