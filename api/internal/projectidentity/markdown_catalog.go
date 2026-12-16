package projectidentity

import (
	"fmt"
	"path"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/rinspacehq/rinspace-renderer/api/internal/contracts"
	"github.com/rinspacehq/rinspace-renderer/api/internal/projectcore"
)

const MarkdownEntrypoint = "main.md"

// ParseMarkdownCatalog accepts a leading book title and a nested relative-path list.
// It does not guess an old JSON/YAML format, glob files, or infer hierarchy from headings.
func ParseMarkdownCatalog(source string, files map[string][]byte) ([]MarkdownBookPage, error) {
	pages := make([]MarkdownBookPage, 0)
	seen := map[string]bool{}
	previousLevel := 0
	titleSeen := false
	for lineNumber, raw := range strings.Split(strings.ReplaceAll(source, "\r\n", "\n"), "\n") {
		if strings.TrimSpace(raw) == "" {
			continue
		}
		if len(pages) == 0 && !titleSeen && strings.HasPrefix(raw, "# ") && strings.TrimSpace(raw[2:]) != "" && !strings.ContainsAny(raw, "\t\r\x00") {
			titleSeen = true
			continue
		}
		line := strings.TrimLeft(raw, " ")
		indent := len(raw) - len(line)
		level := indent/2 + 1
		if indent%2 != 0 || level > 6 || level > previousLevel+1 || !strings.HasPrefix(line, "- ") || strings.ContainsAny(raw, "\t\r\x00") {
			return nil, fmt.Errorf("main.md line %d must be a nested relative Markdown path (two spaces per level)", lineNumber+1)
		}
		name := strings.TrimSpace(strings.TrimPrefix(line, "- "))
		for _, segment := range strings.Split(name, "/") {
			if strings.HasPrefix(segment, ".") || strings.ContainsAny(segment, "\\:") {
				return nil, fmt.Errorf("main.md contains a hidden or invalid path")
			}
		}
		cleaned, ok := contracts.CleanProjectPath(name)
		if !ok || cleaned != name || name == MarkdownEntrypoint || path.Ext(name) != ".md" || seen[name] {
			return nil, fmt.Errorf("main.md line %d has an invalid, repeated or self-referencing path", lineNumber+1)
		}
		body, exists := files[name]
		if !exists {
			return nil, fmt.Errorf("main.md chapter does not exist: %s", name)
		}
		title := strings.TrimSuffix(path.Base(name), ".md")
		if heading := markdownChapterTitle(string(body)); heading != "" {
			title = heading
		}
		pages = append(pages, MarkdownBookPage{Path: name, ID: "rin-md-" + contracts.SHA256Hex([]byte(name))[:24], Title: title, Level: level})
		if len(pages) > 512 {
			return nil, fmt.Errorf("main.md exceeds 512 chapters")
		}
		seen[name] = true
		previousLevel = level
	}
	if len(pages) == 0 {
		return nil, fmt.Errorf("main.md requires at least one chapter")
	}
	return pages, nil
}

func ImportMarkdownCatalogBook(filename string, archive []byte, title string, limits projectcore.Limits) (Project, error) {
	files, _, err := projectcore.ImportMarkdownArchive(filename, archive, limits)
	if err != nil {
		return Project{}, err
	}
	byPath := make(map[string][]byte, len(files))
	for _, file := range files {
		body, err := FileBytes(file)
		if err != nil {
			return Project{}, err
		}
		byPath[file.Path] = body
	}
	catalog, exists := byPath[MarkdownEntrypoint]
	if !exists {
		return Project{}, fmt.Errorf("Markdown book entrypoint main.md is missing")
	}
	pages, err := ParseMarkdownCatalog(string(catalog), byPath)
	if err != nil {
		return Project{}, err
	}
	if name := MarkdownManifestTitle(byPath["rinspace.yaml"]); name != "" {
		title = name
	} else if heading := MarkdownCatalogTitle(string(catalog)); heading != "" {
		title = heading
	}
	return markdownBookGraph(files, title, pages)
}

// MarkdownManifestTitle reads only display metadata. The caller owns the
// repository binding and validates the full manifest before publication.
func MarkdownManifestTitle(data []byte) string {
	var manifest struct {
		Title string `yaml:"title"`
	}
	if len(data) == 0 || yaml.Unmarshal(data, &manifest) != nil {
		return ""
	}
	return strings.TrimSpace(manifest.Title)
}

// MarkdownCatalogTitle is used only after catalog validation. A title is metadata,
// not a book page; a title-only file still fails ParseMarkdownCatalog.
func MarkdownCatalogTitle(source string) string {
	for _, raw := range strings.Split(strings.ReplaceAll(source, "\r\n", "\n"), "\n") {
		if strings.TrimSpace(raw) == "" {
			continue
		}
		if strings.HasPrefix(raw, "# ") && !strings.ContainsAny(raw, "\t\r\x00") {
			return strings.TrimSpace(raw[2:])
		}
		break
	}
	return ""
}

// A chapter name can only be the first nonblank line. In particular,
// never pick a shell comment in a fenced example or a later section.
func markdownChapterTitle(source string) string {
	for _, raw := range strings.Split(source, "\n") {
		if strings.TrimSpace(raw) == "" {
			continue
		}
		if strings.HasPrefix(raw, "# ") {
			return strings.TrimSpace(raw[2:])
		}
		break
	}
	return ""
}
