// The dashboard redraws its Claude process list every few seconds: a session
// that starts, works or idles shows up without a reload.
(function () {
	"use strict";

	var host = document.querySelector("[data-processes-block]");

	if (!host || !window.fetch) {
		return;
	}

	function refresh() {
		if (document.hidden) {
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

	setInterval(refresh, 5000);
})();
