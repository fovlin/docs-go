# Markdown

docs-go renders Markdown with goldmark and its GFM extensions. The bundled subset parser remains available with `"markdown_parser": "builtin"`.

## Supported

- CommonMark blocks and inline syntax: ATX and Setext headings, paragraphs, emphasis, strong emphasis, inline code, links and images (including reference links and titles), autolinks, fenced and indented code blocks, blockquotes, ordered, unordered and nested lists, thematic breaks, escapes, entities and raw HTML.
- GFM tables with column alignment, strikethrough, task lists and automatic links.
- `::: tip` style containers named `tip`, `info`, `note`, `warning`, `danger` or `details`, including custom titles and nested containers.
- Heading IDs are generated from the heading text; duplicate headings receive a numeric suffix.
- Every line break inside a paragraph renders as `<br>`.

## Differences

- Soft line breaks render as `<br>` instead of a space.
- Raw HTML is passed through unchanged and treated as trusted content.
- Container names are limited to the list above.
- There is no frontmatter. The first level-1 heading is the page title and the first paragraph is the meta description. When either is missing the file name and the site description are used.

## Built-in parser

The bundled parser can be selected with `"markdown_parser": "builtin"`. It supports the same containers and GFM-style tables, but keeps a smaller CommonMark subset and preserves its original behaviour.
