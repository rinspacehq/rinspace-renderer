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
			if got := collectDiagramMathPreamble(map[string]string{`\bad`: value, `\alias`: `\bad`}, `\alias`); got != "" {
				t.Fatalf("forwarded executable macro: %s", got)
			}
		})
	}
	if got := collectDiagramMathPreamble(map[string]string{`\a`: `\b`, `\b`: `\a`}, `\a`); got != "" {
		t.Fatalf("forwarded recursive macros: %s", got)
	}
	if got := collectDiagramMathPreamble(map[string]string{`\end`: `\mathcal{E}`}, `\end`); got != "" {
		t.Fatalf("redefined a worker lifecycle command: %s", got)
	}
}

func TestDiagramMathPreambleIsBoundedAndDeterministic(t *testing.T) {
	macros := map[string]string{`\B`: `\mathcal{B}`, `\A`: `\mathcal{A}`}
	want := "\\def\\A{\\mathcal{A}}\n\\def\\B{\\mathcal{B}}"
	for range 10 {
		if got := collectDiagramMathPreamble(macros, `\B\A`); got != want {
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
	if got := collectDiagramMathPreamble(macros, source.String()); got != "" {
		t.Fatal("forwarded an oversized preamble")
	}
}
