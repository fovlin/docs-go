(function () {
	"use strict";

	var appearance = document.documentElement.getAttribute("data-appearance") || "auto";
	var stored = "";
	var theme = "";

	try {
		stored = localStorage.getItem("docs-go-theme") || "";
	} catch (error) {
		/* ignore */
	}

	if (stored === "light" || stored === "dark") {
		theme = stored;
	} else if (stored !== "system" && (appearance === "light" || appearance === "dark")) {
		theme = appearance;
	}

	if (theme) {
		document.documentElement.dataset.theme = theme;
	}
})();
