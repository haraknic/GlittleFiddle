# GlittleFiddle
Poke around with text — a workbench for large text transformations.

Built with Go, Wails v2, React, and Fluent UI.

## Development

- Go 1.23+
- Node 20+
- Wails v2 CLI (`go install github.com/wailsapp/wails/v2/cmd/wails@v2.10.2`)

Run `npm install`, then `wails dev`. Build with `wails build`.

## Text tools

Trim, change case, deduplicate, naturally sort, filter by regular expression, replace, add prefixes and suffixes, mask, clean invisible characters, extract columns, pad and truncate lines, chunk, sample, analyze frequency, apply templates, transpose, escape and unescape, compare blocks, and find shared or unique lines. Add operations to a pipeline, toggle steps, run on selected text, and keep a working session across restarts.

## Releases

Pushing a `vX.Y.Z` tag builds a Windows NSIS setup installer and a Linux AppImage. Stable GitHub releases are checked at startup. A Windows installer runs in the standard Program Files location; session data stays in the WebView user profile.

The first public milestone is `0.1.0`. Fuzzy search, Unicode normalization, plugin imports, and richer editor features remain on the roadmap.
