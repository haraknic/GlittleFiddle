# GlittleFiddle
Poke around with text — a workbench for large text transformations.

Built with Go, Wails v2, React, and Fluent UI.

## Development

- Go 1.23+
- Node 20+
- Wails v2 CLI (`go install github.com/wailsapp/wails/v2/cmd/wails@v2.10.2`)

Run `npm install`, then `wails dev`. Build with `wails build`.

## Text tools

Trim, change case, exact and approximate search, deduplicate, naturally sort, filter with regular expressions, replace, add prefixes and suffixes, mask, clean invisible characters, inspect and normalize Unicode, remove accents, extract columns, pad and truncate lines, chunk, sample, analyze frequency, apply templates, transpose, escape and unescape, compare blocks, and find shared or unique lines. Add operations to a pipeline, toggle or reorder steps, run on selected text, and keep a working session across restarts.

## Releases

Pushing a `vX.Y.Z` tag runs the Go unit suite, then builds a Windows NSIS setup installer and a Linux AppImage. The Windows setup closes an existing GlittleFiddle process before replacing its installed files; session data stays in the WebView user profile. Stable GitHub releases are checked at startup.

This is an early `0.1.0` milestone. Fuzzy deduplication, importable plugins, multiple document tabs, richer regex match views, and remaining selection and pipeline features are still in progress.
