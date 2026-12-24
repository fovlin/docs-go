(function () {
	"use strict";

	function readBootstrap() {
		try {
			return JSON.parse(document.getElementById("docs-bootstrap").textContent) || {};
		} catch (error) {
			return {};
		}
	}

	var root = document.documentElement;
	var ui = readBootstrap();

	/* theme ---------------------------------------------------------------- */

	var THEME_KEY = "docs-go-theme";

	function storedTheme() {
		try {
			var value = localStorage.getItem(THEME_KEY);
			if (value === "light" || value === "dark" || value === "system") {
				return value;
			}
		} catch (error) {
			/* ignore */
		}

		return "";
	}

	function systemTheme() {
		if (window.matchMedia && window.matchMedia("(prefers-color-scheme: dark)").matches) {
			return "dark";
		}

		return "light";
	}

	function applyPreferredTheme() {
		var stored = storedTheme();
		var appearance = root.getAttribute("data-appearance") || "auto";
		var theme = "";

		if (stored === "light" || stored === "dark") {
			theme = stored;
		} else if (stored !== "system" && (appearance === "light" || appearance === "dark")) {
			theme = appearance;
		}

		if (theme) {
			root.dataset.theme = theme;
		} else {
			delete root.dataset.theme;
		}
	}

	function applyThemeColor() {
		if (!document.body) {
			return;
		}

		var meta = document.querySelector('meta[name="theme-color"]');
		if (!meta) {
			meta = document.createElement("meta");
			meta.setAttribute("name", "theme-color");
			document.head.appendChild(meta);
		}

		meta.setAttribute("content", getComputedStyle(document.body).backgroundColor);
	}

	function updateTheme() {
		applyPreferredTheme();
		applyThemeColor();
	}

	function storeTheme(value) {
		try {
			localStorage.setItem(THEME_KEY, value);
		} catch (error) {
			/* ignore */
		}
	}

	var themeButton = document.getElementById("theme-button");
	if (themeButton) {
		themeButton.addEventListener("click", function () {
			var system = systemTheme();
			var next = (root.dataset.theme || system) === "dark" ? "light" : "dark";

			storeTheme(next === system ? "system" : next);
			updateTheme();
		});
	}

	window.addEventListener("load", applyThemeColor, { once: true });

	if (window.matchMedia) {
		window.matchMedia("(prefers-color-scheme: dark)").addEventListener("change", updateTheme);
	}

	window.addEventListener("storage", function (event) {
		if (event.key === null || event.key === THEME_KEY) {
			updateTheme();
		}
	});

	/* sidebar -------------------------------------------------------------- */

	var menuButton = document.getElementById("menu-btn");
	var sidebar = document.getElementById("sidebar");
	var sidebarBackdrop = document.getElementById("sidebar-backdrop");

	function setSidebar(open) {
		if (!sidebar) {
			return;
		}

		document.body.classList.toggle("sidebar-open", open);

		if (menuButton) {
			menuButton.setAttribute("aria-expanded", open ? "true" : "false");
		}

		if (sidebarBackdrop) {
			sidebarBackdrop.hidden = !open;
		}

		if (!open && menuButton && (document.activeElement === document.body || sidebar.contains(document.activeElement))) {
			menuButton.focus();
		}
	}

	if (menuButton) {
		menuButton.addEventListener("click", function () {
			setSidebar(!document.body.classList.contains("sidebar-open"));
		});
	}

	if (sidebarBackdrop) {
		sidebarBackdrop.addEventListener("click", function () {
			setSidebar(false);
		});
	}

	if (sidebar) {
		sidebar.addEventListener("click", function (event) {
			if (event.target.closest("a") && window.innerWidth <= 960) {
				setSidebar(false);
			}
		});
	}

	/* collapsible sidebar groups ------------------------------------------- */

	document.querySelectorAll(".sidebar-group-row").forEach(function (row) {
		var group = row.closest(".sidebar-group");
		if (!group) {
			return;
		}

		function toggle() {
			var open = !group.classList.contains("is-open");
			group.classList.toggle("is-open", open);
			var control = row.querySelector("[aria-expanded]") || row;
			control.setAttribute("aria-expanded", open ? "true" : "false");
		}

		var arrow = row.querySelector("button.sidebar-arrow");
		if (arrow) {
			arrow.addEventListener("click", toggle);
			return;
		}

		row.addEventListener("click", toggle);
		row.addEventListener("keydown", function (event) {
			if (event.key === "Enter" || event.key === " ") {
				event.preventDefault();
				toggle();
			}
		});
	});

	/* page menu ------------------------------------------------------------ */

	var pageMenuButton = document.getElementById("page-menu-btn");
	var pageMenu = document.getElementById("page-menu");
	var pageMenuBackdrop = document.getElementById("page-menu-backdrop");

	function setPageMenu(open) {
		if (!pageMenu || !pageMenuButton) {
			return;
		}

		pageMenu.hidden = !open;
		if (pageMenuBackdrop) {
			pageMenuBackdrop.hidden = !open;
		}
		pageMenuButton.setAttribute("aria-expanded", open ? "true" : "false");

		if (!open && pageMenu.contains(document.activeElement)) {
			pageMenuButton.focus();
		}
	}

	if (pageMenuButton && pageMenu) {
		pageMenuButton.addEventListener("click", function () {
			setPageMenu(pageMenu.hidden);
		});

		if (pageMenuBackdrop) {
			pageMenuBackdrop.addEventListener("click", function () {
				setPageMenu(false);
			});
		}

		pageMenu.addEventListener("click", function (event) {
			if (event.target.closest("a")) {
				setPageMenu(false);
			}
		});

		document.addEventListener("click", function (event) {
			if (pageMenu.hidden || pageMenu.contains(event.target) || pageMenuButton.contains(event.target)) {
				return;
			}
			setPageMenu(false);
		});

	}

	window.addEventListener("resize", function () {
		if (window.innerWidth > 960 && document.body.classList.contains("sidebar-open")) {
			setSidebar(false);
		}
		if (pageMenu && !pageMenu.hidden && window.innerWidth > 1240) {
			setPageMenu(false);
		}
	});

	/* heading anchors ------------------------------------------------------ */

	document.querySelectorAll(".doc h1[id], .doc h2[id], .doc h3[id], .doc h4[id], .doc h5[id], .doc h6[id]").forEach(function (heading) {
		if (heading.querySelector(".header-anchor")) {
			return;
		}

		var anchor = document.createElement("a");
		anchor.className = "header-anchor";
		anchor.href = "#" + heading.id;
		anchor.setAttribute("aria-label", "Link to this heading");
		heading.appendChild(anchor);
	});

	/* copy code ------------------------------------------------------------ */

	var COPY_ICON = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><rect x="9" y="9" width="11" height="11" rx="2"/><path d="M5 15V6a2 2 0 0 1 2-2h9"/></svg>';
	var CHECK_ICON = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m5 13 4 4L19 7"/></svg>';

	var copyLabel = ui.copy || "Copy";
	var copiedLabel = ui.copied || "Copied";

	function setCopyState(button, copied) {
		button.classList.toggle("copied", copied);
		button.innerHTML = copied ? CHECK_ICON : COPY_ICON;

		var label = copied ? copiedLabel : copyLabel;
		button.title = label;
		button.setAttribute("aria-label", label);
	}

	function addCopyButtons() {
		if (!navigator.clipboard || !navigator.clipboard.writeText) {
			return;
		}

		document.querySelectorAll(".doc pre").forEach(function (pre) {
			var button = document.createElement("button");
			button.type = "button";
			button.className = "copy-btn";
			setCopyState(button, false);

			var resetTimer = null;
			button.addEventListener("click", function () {
				var code = pre.querySelector("code") || pre;
				navigator.clipboard.writeText(code.textContent).then(function () {
					window.clearTimeout(resetTimer);
					setCopyState(button, true);

					resetTimer = window.setTimeout(function () {
						setCopyState(button, false);
					}, 1600);
				}).catch(function () {
					/* ignore */
				});
			});

			pre.appendChild(button);
		});
	}

	/* external links ------------------------------------------------------- */

	document.querySelectorAll(".doc a[href]").forEach(function (link) {
		var href = link.getAttribute("href");
		if (!href || href.charAt(0) === "#" || href.indexOf("mailto:") === 0 || href.indexOf("tel:") === 0) {
			return;
		}

		var url;
		try {
			url = new URL(link.href, window.location.href);
		} catch (error) {
			return;
		}

		if ((url.protocol === "http:" || url.protocol === "https:") && url.origin !== window.location.origin) {
			link.target = "_blank";
			["noopener", "noreferrer"].forEach(function (token) {
				if ((" " + link.rel + " ").indexOf(" " + token + " ") === -1) {
					link.rel = (link.rel ? link.rel + " " : "") + token;
				}
			});
		}
	});

	/* outline scrollspy ---------------------------------------------------- */

	var outlineLinks = Array.from(document.querySelectorAll(".outline-list a"));
	var outlineEntries = [];
	var outlineByID = Object.create(null);

	outlineLinks.forEach(function (link) {
		var href = link.getAttribute("href") || "";
		if (href.charAt(0) !== "#") {
			return;
		}

		var decoded = href.slice(1);
		try {
			decoded = decodeURIComponent(decoded);
		} catch (error) {
			/* ignore */
		}

		var heading = document.getElementById(decoded);
		if (!heading) {
			return;
		}

		var entry = outlineByID[decoded];
		if (!entry) {
			entry = { heading: heading, links: [] };
			outlineByID[decoded] = entry;
			outlineEntries.push(entry);
		}
		entry.links.push(link);
	});

	if (outlineEntries.length > 0) {
		var topbar = document.querySelector(".topbar");
		var ticking = false;

		function updateOutline() {
			ticking = false;
			var cutoff = topbar ? topbar.getBoundingClientRect().height + 24 : 80;
			var active = outlineEntries[0];

			for (var index = 0; index < outlineEntries.length; index += 1) {
				if (outlineEntries[index].heading.getBoundingClientRect().top <= cutoff) {
					active = outlineEntries[index];
				} else {
					break;
				}
			}

			if (window.innerHeight + window.scrollY >= document.documentElement.scrollHeight - 2) {
				active = outlineEntries[outlineEntries.length - 1];
			}

			outlineLinks.forEach(function (link) {
				link.classList.toggle("active", active.links.indexOf(link) !== -1);
			});
		}

		function requestOutlineUpdate() {
			if (!ticking) {
				ticking = true;
				window.requestAnimationFrame(updateOutline);
			}
		}

		window.addEventListener("scroll", requestOutlineUpdate, { passive: true });
		window.addEventListener("resize", requestOutlineUpdate);
		updateOutline();
	}

	/* keyboard ------------------------------------------------------------- */

	document.addEventListener("keydown", function (event) {
		if (event.key !== "Escape") {
			return;
		}

		if (pageMenu && !pageMenu.hidden) {
			event.preventDefault();
			setPageMenu(false);
			return;
		}

		if (document.body.classList.contains("sidebar-open")) {
			setSidebar(false);
		}
	});

	/* initialisation ------------------------------------------------------- */

	addCopyButtons();

})();
