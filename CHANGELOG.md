# Changelog

## Unreleased

- Refactored the shell into one flex row with the sidebar, doc page and outline as direct gap-spaced items.
- The shell now keeps a stable width from `--shell-w` with centred items instead of sizing to page content.
- Removed unused logging helpers, a duplicated return and restored the missing `--shell-w` variable.
- Shared heading IDs, URL safety checks and container heading parsing between the built-in and goldmark renderers.

## 1.2.0 - 2026-12-23

- Split the default theme layout into separate sidebar, doc page and outline containers while keeping the flat default appearance.
- Copy buttons now use the Clipboard API instead of the deprecated `document.execCommand`.
- Copy buttons stay hidden until the code block is hovered or focused, including on touch devices.
- Added a complete theme variable reference and exposed print colours and the 2px radius as variables.
- `init` now creates `theme/theme.css` with the built-in theme variables and sets `theme_css` to it.
- Renamed the embedded built-in theme directory from `theme` to `web` to keep it distinct from project themes.
- Added the `theme_css` option to load a project CSS file after the built-in theme in both `build` and `dev`.
- Fixed the 404 page button colours by lowering the prose link selector specificity.
- Simplified theme bootstrap and listeners and fixed outline edge cases.
- Rebuilt the default theme around neutral black-and-white surfaces and system sans-serif type with a blue theme colour and matching link colour.
- Added a page menu icon that is distinct from the mobile sidebar button.
- Added the `ui.page_menu` label.
- `init` now writes the complete default configuration, including every documented field.
- Tables now fill the content width and scroll horizontally on narrow screens.

## 1.1.0

- Markdown containers close only at block boundaries, so fences and nested containers inside list items are preserved; an indented closing `:::` that belongs to list content is text.
- Markdown loose lists wrap every direct item paragraph in `<p>`; tight lists keep the first paragraph inline.
- Markdown list continuation and code indentation honour tab stops when stripping indentation.
- An unclosed fenced code block inside a container keeps its trailing blank lines, matching the behaviour at the top level.
- Page links in Markdown (`.md`, `.html`, extensionless) are rewritten to the page URL of the current layout; anchors, queries, images and other file extensions are left alone.
- `nav[].active_match` is honoured: a nav entry is active when the page URL starts with the given prefix.
- Previous and next links include a sidebar group’s own link when it has one.
- Sidebar group arrows are buttons beside the link and toggle the group; groups with a link still navigate from the label.
- The palette is warm: every colour is a root variable, and the browser theme colour follows the page background.
- The theme toggle locks an explicit choice and returns to following the system theme when the chosen theme matches it.
- Code blocks no longer render a language label; the copy button is hidden until the block is hovered or the button is focused.
- Code blocks span the full width on narrow screens.
- The outline heading links back to the top of the page.
- Documentation: added a guide overview and a Markdown reference; the configuration reference covers every field.
- Removed the undocumented `serve` alias; use `dev`.
- Fixed `init` with an absolute path printing an empty location.
- `--help` now lists `-t`, `--color`, `-v` and `-h`.
