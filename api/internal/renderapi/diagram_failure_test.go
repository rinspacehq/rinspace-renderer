package renderapi

import (
	"testing"

	"github.com/rinspacehq/rinspace-renderer/api/internal/contracts"
	"github.com/rinspacehq/rinspace-renderer/api/internal/orchestration"
)

func TestFirstDiagramFailureIncludesTheSourceLocation(t *testing.T) {
	unit := orchestration.DiagramResolvedUnit{
		Source: orchestration.DiagramSourceMetadata{DiagramType: "tikz"},
		Diagnostics: []contracts.Diagnostic{{Message: "unknown decoration", SourceLocation: &contracts.SourceLocation{
			Path: "chapters/example.tex", Start: contracts.SourcePosition{Line: 42, Column: 3},
		}}},
	}
	if got := firstDiagramFailure(unit); got != "chapters/example.tex:42:3 (tikz): unknown decoration" {
		t.Fatalf("missing author-facing location: %q", got)
	}
	unit.Diagnostics[0].SourceLocation = nil
	if got := firstDiagramFailure(unit); got != "unknown decoration" {
		t.Fatalf("location-free message changed: %q", got)
	}
	unit.Diagnostics = nil
	if got := firstDiagramFailure(unit); got != "diagram render failed" {
		t.Fatalf("missing fallback message: %q", got)
	}
}
