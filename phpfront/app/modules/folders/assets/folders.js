// The folder page's pipeline graph: a column per pipeline file, its jobs
// stacked under it, and an opened job's commands in a card below.
(function () {
	"use strict";

	var PAD = 16;
	var FILE_R = 24;
	var JOB_R = 12;
	var FILE_Y = 46;
	var JOB_TOP = 136;
	var JOB_ROW = 64;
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
		return Math.max(320, host.clientWidth || 960);
	}

	// rounded joins points with an elbow at each turn, so a link runs in the
	// gaps between the balls and never across one.
	function rounded(points, radius) {
		var out = "M" + points[0][0] + "," + points[0][1];
		for (var i = 1; i < points.length - 1; i++) {
			var prev = points[i - 1], at = points[i], next = points[i + 1];
			var inX = at[0] - prev[0], inY = at[1] - prev[1];
			var outX = next[0] - at[0], outY = next[1] - at[1];
			var inLen = Math.sqrt(inX * inX + inY * inY) || 1;
			var outLen = Math.sqrt(outX * outX + outY * outY) || 1;
			var r = Math.min(radius, inLen / 2, outLen / 2);
			out += "L" + (at[0] - inX / inLen * r) + "," + (at[1] - inY / inLen * r);
			out += "Q" + at[0] + "," + at[1] + " " + (at[0] + outX / outLen * r) + "," + (at[1] + outY / outLen * r);
		}
		var last = points[points.length - 1];
		return out + "L" + last[0] + "," + last[1];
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
				var left = PAD + slotW * index;
				file.x = left + slotW / 2;
				file.y = FILE_Y;
				file.left = left;
				file.right = left + slotW;
				file.maxLabel = Math.max(60, slotW - 10);

				jobsOf(file).forEach(function (job, at) {
					job.x = file.x;
					job.y = JOB_TOP + at * JOB_ROW;
					job.left = left;
					job.right = left + slotW;
					job.maxLabel = Math.max(56, slotW - 10);
					bottom = Math.max(bottom, job.y + 42);
				});
			});

			var externalY = bottom + 64;
			externals.forEach(function (node, index) {
				node.x = PAD + (width - PAD * 2) * (index + 1) / (externals.length + 1);
				node.y = externalY;
			});
			if (externals.length) bottom = externalY + 26;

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

		function cubicAt(p0, c1, c2, p3, t) {
			var u = 1 - t;
			return [
				u * u * u * p0[0] + 3 * u * u * t * c1[0] + 3 * u * t * t * c2[0] + t * t * t * p3[0],
				u * u * u * p0[1] + 3 * u * u * t * c1[1] + 3 * u * t * t * c2[1] + t * t * t * p3[1],
			];
		}

		// clearance is how far a path stays from every ball and label it does
		// not join: a link reads around what the drawing shows.
		function clearance(points, source, target) {
			var least = Infinity;
			nodes.forEach(function (node) {
				if (node === source || node === target) return;
				var width = Math.min(node.maxLabel || 140, Math.max(String(node.label || "").length, String(node.sub || "").length) * 6.3 + 8);
				var box = [node.x - width / 2, node.y + radius(node) + 2, width, 28];
				points.forEach(function (point) {
					var dx = point[0] - node.x, dy = point[1] - node.y;
					var gap = Math.sqrt(dx * dx + dy * dy) - radius(node) - 6;
					var bx = Math.max(box[0], Math.min(point[0], box[0] + box[2]));
					var by = Math.max(box[1], Math.min(point[1], box[1] + box[3]));
					var labelGap = Math.sqrt((point[0] - bx) * (point[0] - bx) + (point[1] - by) * (point[1] - by)) - 4;
					if (labelGap < gap) gap = labelGap;
					if (gap < least) least = gap;
				});
			});
			return least;
		}

		// curve joins two balls: the ends leave and meet each rim square to it,
		// and the bow is the one that keeps the path farthest from the other
		// balls, so a link reads around them and not across them.
		function curve(edge) {
			var source = typeof edge.source === "object" ? edge.source : byID[edge.source];
			var target = typeof edge.target === "object" ? edge.target : byID[edge.target];
			if (!source || !target) return "";

			var head = rim(source, target, 2);
			var tail = rim(target, source, 4);
			var dx = target.x - source.x, dy = target.y - source.y;
			var len = Math.sqrt(dx * dx + dy * dy) || 1;
			var px = -dy / len, py = dx / len;
			var reach = Math.min(220, Math.max(32, len * 1.1));
			var best = null;

			for (var step = -16; step <= 16; step++) {
				var bend = reach * step / 16;
				var c1 = [head[0] + dx * 0.33 + px * bend, head[1] + dy * 0.33 + py * bend];
				var c2 = [head[0] + dx * 0.67 + px * bend, head[1] + dy * 0.67 + py * bend];
				var points = [];
				for (var t = 1; t < 16; t++) points.push(cubicAt(head, c1, c2, tail, t / 16));
				var gap = clearance(points, source, target);
				var score = gap - Math.abs(bend) * 0.04 - (gap < 10 ? (10 - gap) * 3 : 0);
				if (!best || score > best.score + 0.01 || (Math.abs(score - best.score) <= 0.01 && Math.abs(bend) < Math.abs(best.bend))) {
					best = { score: score, bend: bend, c1: c1, c2: c2 };
				}
			}

			return "M" + head[0] + "," + head[1] + "C" + best.c1[0] + "," + best.c1[1] + " " + best.c2[0] + "," + best.c2[1] + " " + tail[0] + "," + tail[1];
		}

		// spine holds a file's jobs: one dashed line down the column's left
		// margin, a stub into each job's rim, so no line crosses a ball.
		function spine(file, jobs) {
			if (!jobs.length) return "";
			var x = file.left + 14;
			var last = jobs[jobs.length - 1].y;
			return rounded([[file.x - radius(file) - 2, file.y], [x, file.y], [x, last]], 8);
		}

		function stub(file, job) {
			return rounded([[file.left + 14, job.y], [job.x - radius(job) - 2, job.y]], 6);
		}

		var probe = document.createElementNS("http://www.w3.org/2000/svg", "path");

		function pathPoints(d, step) {
			probe.setAttribute("d", d);
			var len = probe.getTotalLength();
			var points = [];
			for (var at = 0; at <= len; at += step) {
				var point = probe.getPointAtLength(at);
				points.push([point.x, point.y]);
			}
			return points;
		}

		function cardPath(card) {
			var job = card.job;
			var best = null;
			[job.right - 14, job.right - 22, job.right - 30].forEach(function (x) {
				[card.y - 10, card.y - 18, card.y - 26].forEach(function (lane) {
					var d = rounded([
						[job.x + radius(job) + 2, job.y],
						[x, job.y],
						[x, lane],
						[card.x + card.width / 2, lane],
						[card.x + card.width / 2, card.y],
					], 8);
					var score = clearance(pathPoints(d, 6), job, null) - d.length * 0.01;
					if (!best || score > best.score) best = { d: d, score: score };
				});
			});
			return best.d;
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

			var rootLinks = layer.append("g").attr("class", "dag-links dag-roots");
			files.forEach(function (file) {
				var jobs = jobsOf(file);
				var line = spine(file, jobs);
				if (line) rootLinks.append("path").attr("class", "dag-link root").attr("d", line);
				jobs.forEach(function (job) {
					rootLinks.append("path").attr("class", "dag-link root").attr("d", stub(file, job));
				});
			});

			var shown = links.filter(function (edge) {
				if (edge.kind === "root") return false;
				var source = typeof edge.source === "object" ? edge.source : byID[edge.source];
				var target = typeof edge.target === "object" ? edge.target : byID[edge.target];
				return Boolean(source && target);
			});

			layer.append("g").attr("class", "dag-links").selectAll("path")
				.data(shown).join("path")
				.attr("class", function (edge) { return "dag-link " + edge.kind; })
				.attr("d", function (edge) { return curve(edge); })
				.attr("marker-end", function (edge) { return edge.kind === "invoke" ? "url(#dag-arrow)" : null; });

			layer.append("g").attr("class", "dag-links dag-cards-links").selectAll("path")
				.data(cards).join("path")
				.attr("class", "dag-link exec")
				.attr("d", function (card) { return cardPath(card); })
				.attr("marker-end", "url(#dag-arrow-ok)");

			var node = layer.append("g").attr("class", "dag-nodes").selectAll("g")
				.data(nodes).join("g")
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
