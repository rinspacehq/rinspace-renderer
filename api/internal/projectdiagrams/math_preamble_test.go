package projectdiagrams

import (
	"strings"
	"testing"

	"github.com/rinspacehq/rinspace-renderer/api/internal/projectcore"
)

func TestExtractPreservesDiagramProjectMathNotation(t *testing.T) {
	files := []projectcore.File{
		{Path: "notation.sty", Kind: "style", Body: `\newcommand{\categoryA}{\mathcal{A}}
\providecommand{\categoryB}{\mathcal{B}}
\newcommand*{\derivedCategory}{\categoryA^{\mathrm{op}}}
\DeclareMathOperator{\Morphisms}{Hom}
\renewcommand{\P}{\mathbb{P}}
\newcommand{\unused}{\mathcal{U}}
% \newcommand{\commented}{\mathcal{X}}`},
		{Path: "chapter.tex", Kind: "tex", Body: `\begin{tikzcd}
\derivedCategory \ar[r,"\Morphisms"] & \categoryB \ar[d] \\
\P & \categoryA
\end{tikzcd}`},
	}
	got := Extract(files).Diagrams[0]
	for _, expected := range []string{`\def\categoryA{\mathcal{A}}`, `\def\categoryB{\mathcal{B}}`,
		`\def\derivedCategory{\categoryA^{\mathrm{op}}}`, `\def\Morphisms{\operatorname{Hom}}`, `\def\P{\mathbb{P}}`} {
		if !strings.Contains(got.RenderSource, expected) {
			t.Fatalf("lost declared notation %q in %s", expected, got.RenderSource)
		}
	}
	if strings.Contains(got.RenderSource, "unused") || strings.Contains(got.RenderSource, "commented") || strings.Contains(got.Source, `\def`) {
		t.Fatalf("copied unrelated declarations or changed original diagram: %+v", got)
	}
	files[0].Body = strings.ReplaceAll(files[0].Body, `\mathcal{A}`, `\mathsf{A}`)
	if next := Extract(files).Diagrams[0]; next.RenderSource == got.RenderSource || next.Source != got.Source {
		t.Fatal("notation change must invalidate the compiled source while preserving the author's diagram")
	}
}

func TestDiagramMathPreambleRejectsExecutionAndCycles(t *testing.T) {
	for _, value := range []string{`\input{secrets}`, `\special{shell}`, `\pdffiledump{secrets}`, `\directlua{bad}`,
		`\expandafter\foo`, `\scantokens{bad}`, `\let\x\input`, `\newcommand{\x}{bad}`, `^^5cinput{secrets}`} {
		t.Run(value, func(t *testing.T) {
			if got := testDiagramMathPreamble(map[string]string{`\bad`: value, `\alias`: `\bad`}, `\alias`); got != "" {
				t.Fatalf("forwarded executable macro: %s", got)
			}
		})
	}
	if got := testDiagramMathPreamble(map[string]string{`\a`: `\b`, `\b`: `\a`}, `\a`); got != "" {
		t.Fatalf("forwarded recursive macros: %s", got)
	}
	if got := testDiagramMathPreamble(map[string]string{`\end`: `\mathcal{E}`}, `\end`); got != "" {
		t.Fatalf("redefined a worker lifecycle command: %s", got)
	}
}

func TestDiagramMathPreambleIsBoundedAndDeterministic(t *testing.T) {
	macros := map[string]string{`\B`: `\mathcal{B}`, `\A`: `\mathcal{A}`}
	want := "\\def\\A{\\mathcal{A}}\n\\def\\B{\\mathcal{B}}"
	for range 10 {
		if got := testDiagramMathPreamble(macros, `\B\A`); got != want {
			t.Fatalf("unstable standalone preamble: %q", got)
		}
	}
	macros = make(map[string]string)
	var source strings.Builder
	for i := 0; i < 30; i++ {
		name := `\macro` + string(rune('A'+i))
		macros[name] = strings.Repeat("X", 1024)
		source.WriteString(name + " ")
	}
	if got := testDiagramMathPreamble(macros, source.String()); got != "" {
		t.Fatal("forwarded an oversized preamble")
	}
}

func TestDiagramContextPreservesParameterizedAndOptionalNotation(t *testing.T) {
	files := []projectcore.File{
		{Path: "notation.sty", Kind: "style", Body: `\newcommand{\Category}[1]{\mathsf{#1}}
\newcommand{\Base}{k}
\newcommand{\Modules}[2][\Base]{
  \Category{Mod}_{#1}(#2)
}
\def\Morphism#1#2{\operatorname{Hom}(#1,#2)}
\DeclareMathOperator*{\Limit}{lim}`},
		{Path: "chapter.tex", Kind: "tex", Body: `\begin{tikzcd}
\Modules{A} \ar[r,"\Morphism{A}{B}"] & \Modules[R]{B} \ar[d,"\Limit"] \\
\Category{C} & X
\end{tikzcd}`},
	}
	got := Extract(files).Diagrams[0]
	for _, expected := range []string{`\renewcommand{\Category}[1]{\mathsf{#1}}`, `\renewcommand{\Modules}[2][\Base]`,
		`\def\Base{k}`, `\renewcommand*{\Morphism}[2]{\operatorname{Hom}(#1,#2)}`, `\def\Limit{\operatorname*{lim}}`} {
		if !strings.Contains(got.RenderSource, expected) {
			t.Fatalf("lost general project notation %q: %s", expected, got.RenderSource)
		}
	}
}

func TestDiagramLocalDefinitionsAreNotPredeclaredTwice(t *testing.T) {
	source := `\begin{tikzpicture}
\newcommand{\Local}[1]{\mathcal{#1}}
\node {$\Local{A}$};
\end{tikzpicture}`
	got := Extract([]projectcore.File{{Path: "main.tex", Kind: "tex", Body: source}}).Diagrams[0]
	if got.RenderSource != source {
		t.Fatalf("predeclared a diagram-local command before its newcommand: %s", got.RenderSource)
	}
}

func TestDiagramContextRetainsRobustDeclarations(t *testing.T) {
	got := Extract([]projectcore.File{{Path: "main.tex", Kind: "tex", Body: `\DeclareRobustCommand{\Category}[1]{\mathsf{#1}}
\DeclareRobustCommand*{\Identity}{\operatorname{id}}
\begin{tikzcd}\Category{A}\ar[r,"\Identity"] & B\end{tikzcd}`}}).Diagrams[0]
	for _, expected := range []string{`\DeclareRobustCommand{\Category}[1]{\mathsf{#1}}`, `\DeclareRobustCommand*{\Identity}{\operatorname{id}}`} {
		if !strings.Contains(got.RenderSource, expected) {
			t.Fatalf("lost robust declaration semantics %s: %s", expected, got.RenderSource)
		}
	}
}

func TestDiagramContextRejectsUnsafeDefaultsAndInvalidParameters(t *testing.T) {
	unsafe := `\write18{bad}`
	for _, definition := range []projectcore.MathMacroDefinition{
		{Expansion: `#2`, Arguments: 1}, {Expansion: `##1`, Arguments: 1},
		{Expansion: `#1`, Arguments: 1, DefaultArgument: &unsafe},
		{Expansion: `\input{secret}`, Arguments: 1},
	} {
		if got := collectDiagramMathPreamble(map[string]projectcore.MathMacroDefinition{`\Alias`: definition}, `\Alias{x}`); got != "" {
			t.Fatalf("forwarded an executable or malformed definition: %s", got)
		}
	}
}

func testDiagramMathPreamble(values map[string]string, source string) string {
	definitions := make(map[string]projectcore.MathMacroDefinition)
	for name, value := range values {
		definitions[name] = projectcore.MathMacroDefinition{Expansion: value}
	}
	return collectDiagramMathPreamble(definitions, source)
}
