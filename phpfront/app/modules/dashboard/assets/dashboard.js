// The dashboard polls its live Claude sessions and hands focus back to the
// control whose swap replaced it.
(function () {
	"use strict";

	var host = document.querySelector("[data-processes-block]");

	function refresh() {
		if (!host || !window.fetch || document.hidden) {
			return;
		}

		fetch("?processes=1", { headers: { "X-Requested-With": "fetch" } })
			.then(function (response) {
				return response.ok ? response.text() : "";
			})
			.then(function (html) {
				if (html !== "") {
					host.innerHTML = html;
				}
			})
			.catch(function () {});
	}

	if (host) {
		setInterval(refresh, 5000);
	}

	function marked(id) {
		var found = document.querySelectorAll("[data-focus-id]");

		for (var i = 0; i < found.length; i++) {
			if (found[i].getAttribute("data-focus-id") === id) {
				return found[i];
			}
		}

		return null;
	}

	var focus = "";

	document.addEventListener("htmx:beforeSwap", function () {
		var active = document.activeElement;
		focus = active && active.getAttribute ? (active.getAttribute("data-focus-id") || "") : "";
	});

	document.addEventListener("htmx:afterSwap", function () {
		var next = focus === "" ? null : marked(focus);

		if (next && next.focus) {
			next.focus({ preventScroll: true });
		}

		var status = document.getElementById("dashboard-status");
		var live = document.getElementById("dashboard-live");

		if (status && live) {
			live.textContent = status.textContent;
		}
	});
})();
