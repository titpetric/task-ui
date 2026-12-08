// The folder page's pipeline graph: the pipeline files across the top, each
// file's jobs under it, and an opened job's commands in a card below.
(function () {
	"use strict";

	var PAD = 16;
	var FILE_R = 24;
	var JOB_R = 12;
	var FILE_Y = 46;
	var JOB_TOP = 136;
	var JOB_ROW = 88;
	var JOB_CELL = 126;
	var CARD_GAP_X = 20;
	var CARD_GAP_Y = 24;
	var CARD_HEAD = 30;
	var CARD_ROW = 20;

	function radius(node) {
		if (node.kind === "file") return FILE_R;
		if (node.kind === "external") return 8;
		return JOB_R;
	}

	function clip(text, width) {
		text = String(text || "");
		var max = Math.max(4, Math.floor(width / 6.3));
		return text.length > max ? text.slice(0, max - 1) + "..." : text;
	}

	function particle(text, width) {
		text = String(text || "");
		var max = Math.max(6, Math.floor(width / 6.3));
		return text.length > max ? text.slice(0, max - 3) + "..." : text;
	}

	function size(host) {
		var width = Math.max(320, host.clientWidth || 960);
		return width;
	}

	function draw(host) {
		var data;
		try {
			data = JSON.parse(host.getAttribute("data-graph"));
		} catch (e) {
			return;
		}
		if (!data || !data.nodes || !window.d3) return;

		var width = size(host);
		var svg = d3.select(host).select("svg.dag-svg");
		svg.selectAll("*").remove();

		var nodes = data.nodes.map(function (node) { return Object.assign({}, node); });
		var links = data.links.map(function (link) { return Object.assign({}, link); });
		var byID = {};
		nodes.forEach(function (node) { byID[node.id] = node; });
		var files = nodes.filter(function (node) { return node.kind === "file"; });
		var externals = nodes.filter(function (node) { return node.kind === "external"; });
		var opened = {};

		var defs = svg.append("defs");
		var glow = defs.append("filter").attr("id", "dag-glow").attr("x", "-60%").attr("y", "-60%").attr("width", "220%").attr("height", "220%");
		glow.append("feGaussianBlur").attr("stdDeviation", "3").attr("result", "blur");
		var merge = glow.append("feMerge");
		merge.append("feMergeNode").attr("in", "blur");
		merge.append("feMergeNode").attr("in", "SourceGraphic");

		function marker(id, color) {
			defs.append("marker").attr("id", id).attr("viewBox", "0 -4 8 8").attr("refX", 8).attr("refY", 0)
				.attr("markerWidth", 6).attr("markerHeight", 6).attr("orient", "auto")
				.append("path").attr("d", "M0,-4L8,0L0,4").style("fill", color);
		}

		marker("dag-arrow", "var(--signal)");
		marker("dag-arrow-ok", "var(--ok)");

		var layer = svg.append("g").attr("class", "dag-canvas");

		function jobsOf(file) {
			return nodes.filter(function (node) { return node.kind === "job" && node.file === file.id; });
		}

		function layout() {
			byID = {};
			nodes.forEach(function (node) { byID[node.id] = node; });
			files = nodes.filter(function (node) { return node.kind === "file"; });
			externals = nodes.filter(function (node) { return node.kind === "external"; });

			var slots = Math.max(1, files.length);
			var slotW = (width - PAD * 2) / slots;
			var bottom = FILE_Y + 40;

			files.forEach(function (file, index) {
				file.x = PAD + slotW * (index + 0.5);
				file.y = FILE_Y;
				file.maxLabel = Math.max(60, slotW - 8);

				var own = jobsOf(file);
				var cols = Math.max(1, Math.min(own.length || 1, Math.floor(slotW / JOB_CELL)));
				own.forEach(function (job, at) {
					var col = at % cols, row = Math.floor(at / cols);
					job.x = PAD + slotW * index + slotW * (col + 0.5) / cols;
					job.y = JOB_TOP + row * JOB_ROW;
					job.maxLabel = Math.max(56, slotW / cols - 10);
					bottom = Math.max(bottom, job.y + 42);
				});
			});

			var externalY = bottom + 74;
			externals.forEach(function (node, index) {
				node.x = PAD + (width - PAD * 2) * (index + 1) / (externals.length + 1);
				node.y = externalY;
			});
			if (externals.length) bottom = externalY + 26;

			// A card sits under its own job where it fits, and each shelf is
			// centred once packed, so the detail stays near what it explains.
			var cards = [];
			var shelves = [];
			var tops = Math.max(bottom + 76, externalY + 90);
			var shelfY = tops, shelfH = 0, cursor = PAD;

			nodes.filter(function (node) { return node.kind === "job" && opened[node.id]; }).sort(function (a, b) { return a.x - b.x; }).forEach(function (job) {
				var rows = job.steps || [];
				var chars = Math.min(54, rows.reduce(function (at, step) { return Math.max(at, String(step).length); }, String(job.label).length));
				var card = {
					id: job.id, job: job, rows: rows,
					width: Math.max(200, Math.min(430, 48 + chars * 6.3)),
					height: CARD_HEAD + Math.max(1, rows.length) * CARD_ROW + 8,
					x: 0, y: 0, shelf: shelves.length,
				};
				var preferred = Math.max(PAD, Math.min(job.x - card.width / 2, width - PAD - card.width));
				if (cursor > PAD && preferred < cursor) preferred = cursor;
				if (preferred + card.width > width - PAD) {
					cursor = PAD;
					shelfY += shelfH + CARD_GAP_Y;
					shelfH = 0;
					card.shelf = shelves.length;
					shelves.push([]);
					preferred = PAD;
				}
				if (!shelves[card.shelf]) shelves[card.shelf] = [];
				card.x = preferred;
				card.y = shelfY;
				shelves[card.shelf].push(card);
				cards.push(card);
				cursor = preferred + card.width + CARD_GAP_X;
				shelfH = Math.max(shelfH, card.height);
				bottom = Math.max(bottom, card.y + card.height);
			});

			cards.forEach(function (card) {
				if ((shelves[card.shelf] || []).length < 2) {
					card.x = Math.max(PAD, Math.min(card.job.x - card.width / 2, width - PAD - card.width));
				}
			});

			var height = Math.max(420, bottom + 30);
			svg.attr("viewBox", [0, 0, width, height].join(" ")).attr("width", "100%").attr("height", height);
			return cards;
		}

		function rim(from, to, gap) {
			var dx = to.x - from.x, dy = to.y - from.y;
			var len = Math.sqrt(dx * dx + dy * dy) || 1;
			var r = radius(from) + gap;
			return [from.x + dx / len * r, from.y + dy / len * r];
		}

		// curve draws a link between two balls, or from a ball into the top of
		// a card: it meets each ball square to its rim and bows gently aside.
		function curve(edge, index) {
			if (edge.card) {
				var job = edge.source;
				var card = edge.card;
				var sx = job.x, sy = job.y + radius(job);
				var tx = card.x + card.width / 2, ty = card.y;
				var span = ty - sy;
				return "M" + sx + "," + sy +
					"C" + sx + "," + (sy + span * 0.4) + " " + tx + "," + (ty - span * 0.4) + " " + tx + "," + ty;
			}

			var source = typeof edge.source === "object" ? edge.source : byID[edge.source];
			var target = typeof edge.target === "object" ? edge.target : byID[edge.target];

			if (!source || !target) {
				return "";
			}

			// A file holds its jobs from above, so its links leave the bottom
			// rim and meet the top of each ball in one clean fan.
			if (edge.kind === "root" && source.kind === "file") {
				var fx = source.x, fy = source.y + radius(source);
				var jx = target.x, jy = target.y - radius(target) - 3;
				var mid = (fy + jy) / 2;
				return "M" + fx + "," + fy + "C" + fx + "," + mid + " " + jx + "," + mid + " " + jx + "," + jy;
			}

			var head = rim(source, target, 2);
			var tail = rim(target, source, 4);
			var dx = target.x - source.x, dy = target.y - source.y;
			var len = Math.sqrt(dx * dx + dy * dy) || 1;
			var ux = dx / len, uy = dy / len;
			var same = Math.abs(source.y - target.y) < 4;
			var bend = ((index % 2 === 0) ? 1 : -1) * Math.min(26, len * 0.09);
			var sag = same ? 42 : 0;
			var c1x = head[0] + dx * 0.3 - uy * bend, c1y = head[1] + dy * 0.3 + ux * bend + sag;
			var c2x = head[0] + dx * 0.7 - uy * bend, c2y = head[1] + dy * 0.7 + ux * bend + sag;
			return "M" + head[0] + "," + head[1] + "C" + c1x + "," + c1y + " " + c2x + "," + c2y + " " + tail[0] + "," + tail[1];
		}

		function toggle(job) {
			if (!job.steps || job.steps.length === 0) return false;
			opened[job.id] = !opened[job.id];
			render();
			return true;
		}

		function openHref(item) {
			if (item.href) window.location.href = item.href;
		}

		function render() {
			layer.selectAll("*").remove();
			var cards = layout();

			var visible = function (edge) {
				if (edge.card) return true;
				var source = typeof edge.source === "object" ? edge.source : byID[edge.source];
				var target = typeof edge.target === "object" ? edge.target : byID[edge.target];
				return Boolean(source && target);
			};

			var shown = links.filter(visible).concat(cards.map(function (card) {
				return { source: card.job, target: card.job, card: card, kind: "exec" };
			}));

			layer.append("g").attr("class", "dag-links").selectAll("path")
				.data(shown).join("path")
				.attr("class", function (edge) { return "dag-link " + edge.kind; })
				.attr("d", function (edge, index) { return curve(edge, index); })
				.attr("marker-end", function (edge) { return edge.kind === "invoke" ? "url(#dag-arrow)" : edge.kind === "exec" ? "url(#dag-arrow-ok)" : null; });

			var node = layer.append("g").attr("class", "dag-nodes").selectAll("g")
				.data(nodes.filter(function (item) { return item.kind !== "step"; })).join("g")
				.attr("class", function (item) { return "dag-node dag-" + item.kind + (item.default ? " dag-default" : "") + (opened[item.id] ? " dag-open" : "") + (item.href || (item.steps && item.steps.length) ? " has-href" : ""); })
				.attr("transform", function (item) { return "translate(" + item.x + "," + item.y + ")"; })
				.attr("tabindex", function (item) { return item.href || (item.steps && item.steps.length) ? 0 : null; })
				.attr("role", function (item) { return item.href || (item.steps && item.steps.length) ? "link" : null; });

			node.append("circle").attr("class", "dag-hit").attr("r", function (item) { return radius(item) + 10; });
			node.append("circle").attr("r", radius);
			node.append("text").attr("class", "dag-label").attr("dy", function (item) { return radius(item) + 14; })
				.text(function (item) { return clip(item.label, item.maxLabel || 140); });
			node.append("text").attr("class", "dag-sub").attr("dy", function (item) { return radius(item) + 25; })
				.text(function (item) { return clip(item.sub || "", item.maxLabel || 140); });
			node.append("title").text(function (item) {
				return item.label + (item.sub ? " - " + item.sub : "") + (item.href ? "\n" + item.href : "") + (item.steps && item.steps.length ? "\nClick for its commands" : "");
			});

			function press(event, item) {
				if (event.defaultPrevented) return;
				if (toggle(item)) {
					event.preventDefault();
					return;
				}
				openHref(item);
			}

			node.on("click", press).on("keydown", function (event, item) {
				if (event.key !== "Enter" && event.key !== " ") return;
				event.preventDefault();
				press(event, item);
			});

			var card = layer.append("g").attr("class", "dag-cards").selectAll("g")
				.data(cards).join("g")
				.attr("class", "dag-card has-href")
				.attr("transform", function (item) { return "translate(" + item.x + "," + item.y + ")"; })
				.attr("data-card", function (item) { return item.id; })
				.attr("tabindex", 0)
				.attr("role", "link");

			card.append("rect").attr("width", function (item) { return item.width; }).attr("height", function (item) { return item.height; }).attr("rx", 7);
			card.append("text").attr("class", "dag-card-title").attr("x", 12).attr("y", 19)
				.text(function (item) { return particle(item.job.label + (item.job.sub ? " - " + item.job.sub : ""), item.width - 24); });
			card.append("line").attr("class", "dag-card-rule").attr("x1", 10).attr("x2", function (item) { return item.width - 10; }).attr("y1", CARD_HEAD - 7).attr("y2", CARD_HEAD - 7);

			var row = card.append("g").selectAll("g")
				.data(function (item) { return item.rows.map(function (step, index) { return { card: item, step: step, index: index }; }); })
				.join("g")
				.attr("transform", function (item) { return "translate(0," + (CARD_HEAD + item.index * CARD_ROW) + ")"; });

			row.append("text").attr("class", "dag-card-num").attr("x", 12).attr("y", 13).text(function (item) { return item.index + 1; });
			row.append("text").attr("class", "dag-card-step").attr("x", 30).attr("y", 13)
				.text(function (item) { return particle(item.step, item.card.width - 42); });
			row.append("title").text(function (item) { return item.index + 1 + ". " + item.step; });

			card.on("click", function (event, item) {
				event.preventDefault();
				openHref(item.job);
			}).on("keydown", function (event, item) {
				if (event.key !== "Enter" && event.key !== " ") return;
				event.preventDefault();
				openHref(item.job);
			});
		}

		var zoom = d3.zoom().scaleExtent([0.35, 3]).on("zoom", function (event) {
			layer.attr("transform", event.transform);
		});

		svg.call(zoom).on("dblclick.zoom", null);

		render();

		if (window.ResizeObserver) {
			var last = width;
			var resize = new ResizeObserver(function () {
				var next = size(host);
				if (Math.abs(next - last) < 8) return;
				last = next;
				width = next;
				render();
			});
			resize.observe(host);
		}
	}

	function start() {
		document.querySelectorAll("[data-graph]").forEach(draw);
	}

	if (document.readyState === "loading") {
		document.addEventListener("DOMContentLoaded", start);
	} else {
		start();
	}
})();
