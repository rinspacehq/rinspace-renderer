# Markdown book entrypoint

Both Markdown articles and books use `main.md`. An article contains its body.
For a book, store the title in the root `rinspace.yaml` at the same revision.

```yaml
title: "Book title"
status: draft
```

Use `main.md` for the nested list of relative chapter paths.

```markdown
- introduction.md
- chapter1.md
- chapter2.md
  - sections/section2-1.md
```

The renderer uses a nonempty manifest title for both articles and books.
Legacy book catalogs may have one leading level-one heading. It supplies the
title only when the manifest has none. The submitted project title is the last
fallback. A catalog must contain paths even when it has a title.

A chapter may start with a single `# Chapter name` on its first nonblank line.
Otherwise its filename stem supplies the chapter name. Later headings and code
examples do not rename the chapter. Use `##` and `###` for body sections.

List order defines reading order. Two spaces add one level, up to six levels and
512 chapters. Paths must name existing Markdown files inside the project, must
not be duplicated or refer to `main.md`, and must not traverse hidden directories.
The catalog contributes to project identity but is never rendered as a chapter.
Chapter identities depend on their paths and remain stable when reordered.
