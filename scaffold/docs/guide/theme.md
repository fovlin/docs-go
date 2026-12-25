# Theme variables

`docs-go init` writes the complete built-in variable set to `theme/theme.css` and loads it after the built-in stylesheet through `theme_css`. Override only the variables you need; the built-in defaults remain for the rest.

~~~css
:root {
	/* surfaces */
	--bg: light-dark(#ffffff, #0f0f0f);
	--bg-elev: light-dark(#ffffff, #181818);
	--surface: light-dark(#efefef, #1f1f1f);
	--surface-2: light-dark(#dfdfdf, #2f2f2f);
	--line: light-dark(#e8e8e8, #282828);
	--line-strong: light-dark(#cfcfcf, #3f3f3f);

	/* text */
	--ink: light-dark(#0f0f0f, #efefef);
	--ink-2: light-dark(#3f3f3f, #cfcfcf);
	--ink-3: light-dark(#6f6f6f, #8f8f8f);

	/* accent and status */
	--accent: #00488f;
	--accent-text: light-dark(#0068cf, #4fafff);
	--accent-hover: #003a73;
	--on-accent: #ffffff;
	--success: light-dark(#15803d, #4ade80);
	--warning: light-dark(#b45309, #fbbf24);
	--danger: light-dark(#b91c1c, #f87171);

	/* chrome and effects */
	--topbar-bg: light-dark(rgba(255, 255, 255, 0.86), rgba(15, 15, 15, 0.86));
	--overlay: light-dark(rgba(0, 0, 0, 0.4), rgba(0, 0, 0, 0.6));
	--selection: light-dark(rgba(0, 0, 0, 0.14), rgba(255, 255, 255, 0.2));
	--row-alt: light-dark(rgba(0, 0, 0, 0.018), rgba(255, 255, 255, 0.025));
	--shadow: 0 20px 50px light-dark(rgba(0, 0, 0, 0.12), rgba(0, 0, 0, 0.5));

	/* code */
	--code-bg: var(--surface);
	--code-ink: light-dark(#1f1f1f, #e8e8e8);
	--code-muted: light-dark(#4f4f4f, #afafaf);
	--code-block-border: var(--line-strong);

	/* print */
	--print-bg: #ffffff;
	--print-ink: #000000;
	--print-code-bg: #f5f5f5;

	/* typography */
	--font: ui-sans-serif, system-ui, -apple-system, "Segoe UI", "Noto Sans SC", "PingFang SC", "Microsoft YaHei", sans-serif;
	--mono: ui-monospace, "SFMono-Regular", "JetBrains Mono", "Cascadia Code", "Liberation Mono", Consolas, monospace;
	--text-body: 16px;
	--text-display: 64px;
	--text-title: 28px;
	--text-h1: clamp(30px, 4vw, 40px);
	--text-h2: 24px;
	--text-h3: 19px;
	--text-h4: 16px;
	--text-h5: 14.5px;
	--text-h1-mobile: 29px;
	--text-h2-mobile: 22px;
	--text-h3-mobile: 18px;
	--text-brand: 16px;
	--text-brand-mobile: 15px;
	--text-ui: 14px;
	--text-nav: 13.5px;
	--text-code: 13.5px;
	--text-code-inline: 0.86em;
	--text-code-heading: 0.84em;
	--text-meta: 13px;
	--text-caption: 12px;
	--text-label: 11px;

	--font-weight-normal: 400;
	--font-weight-medium: 500;
	--font-weight-semibold: 600;
	--font-weight-heading: 650;
	--font-weight-bold: 700;

	--line-height-body: 1.7;
	--line-height-heading: 1.3;
	--line-height-tight: 1.2;
	--line-height-code: 1.65;
	--line-height-outline: 1.45;
	--line-height-none: 1;
	--line-height-sidebar: 32px;

	--letter-spacing-tight: -0.01em;
	--letter-spacing-heading: -0.015em;
	--letter-spacing-display: -0.03em;
	--letter-spacing-caps: 0.06em;

	/* radii and layout */
	--radius-md: 8px;
	--radius-sm: 6px;
	--radius-xs: 4px;
	--radius-2xs: 2px;
	--topbar-h: 56px;
	--main-pad-top: 40px;
	--main-pad-x: 32px;
	--doc-page-pad-x: 24px;
	--doc-page-pad-y: 24px;
	--sidebar-pad-x: 16px;
	--sidebar-pad-y: 16px;
	--sidebar-inset: 0px;
	--sidebar-w: 264px;
	--outline-w: 220px;
	--content-w: 720px;
	--shell-w: 1400px;

	--shell-gap: var(--main-pad-x);
}
~~~

Notes:

- Colours use CSS `light-dark()`; the active appearance is selected by docs-go's `appearance` setting and the theme toggle.
- The `--text-*-mobile` variables replace their regular counterparts at `max-width: 640px`.
- Print colours are used by the `@media print` rules.
- `--code-bg` and `--code-block-border` are derived from `--surface` and `--line-strong`; override either the source variable or the derived one.
- The sidebar, doc page and outline are direct grid items inside `.shell`; custom themes can style `.sidebar`, `.doc-page` and `.outline` independently.
- `--doc-page-pad-x` and `--doc-page-pad-y` control the doc page inner padding.
- `--shell-gap` sets the gap between the shell grid items and defaults to `--main-pad-x`.
- `--shell-w` limits the width of the shell and topbar.
- `--main-pad-x` sets the horizontal padding of the shell; `--main-pad-top` sets the top margin of the doc page and the sticky outline inset.
- `--sidebar-pad-x` and `--sidebar-pad-y` control the sidebar inner padding; `--sidebar-inset` adds symmetric top/bottom inset around the sticky sidebar.
- `--sidebar-w`, `--outline-w` and `--content-w` size the content box of their containers; padding and borders are added outside them.
- Any other selector can be overridden directly in the custom stylesheet. Put extra images and fonts under `public_dir`; relative URLs resolve against `/assets/`.
