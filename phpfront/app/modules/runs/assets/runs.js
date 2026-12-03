// The run page tails a Claude run: the work it kept is drawn by the server,
// and a live run re-reads that block as the thread stream reports each event.
(function () {
	"use strict";

	var host = document.querySelector("[data-run-work]");

	if (!host || host.getAttribute("data-live") !== "1" || !window.EventSource) {
		return;
	}

	var thread = host.getAttribute("data-thread");
	var run = host.getAttribute("data-run");
	var timer = null;

	if (!thread || !run) {
		return;
	}

	function refresh() {
		var url = new URL(window.location.href);
		url.searchParams.set("work", "1");
		fetch(url.toString(), { headers: { "X-Requested-With": "fetch" } })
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

	function queue() {
		if (timer) {
			return;
		}
		timer = setTimeout(function () {
			timer = null;
			refresh();
		}, 250);
	}

	var source = new EventSource("/api/sse/thread:" + encodeURIComponent(thread));

	source.addEventListener("event", function (incoming) {
		var data;
		try {
			data = JSON.parse(incoming.data);
		} catch (err) {
			return;
		}
		if (data.run !== run) {
			return;
		}
		if (data.kind === "result" || data.kind === "error") {
			// The run settles after its last event: reload for the state, the
			// duration and the recording, all of which the page read once.
			setTimeout(function () {
				window.location.reload();
			}, 400);
			return;
		}
		queue();
	});
})();
