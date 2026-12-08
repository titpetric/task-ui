// The folder page's pipeline graph: a force drawing of files, jobs and cards.
(function () {
	"use strict";

	var PAD = 16;
	var JOB_R = 12;
	var CARD_GAP_X = 20;
	var CARD_GAP_Y = 24;
	var CARD_HEAD = 30;
	var CARD_ROW = 20;
	var CARD_FOOT = 34;
	var seq = 0;

	function radius(node) {
		if (node.r) return node.r;
		return node.kind === "external" ? 8 : JOB_R;
	}

	function labelWidth(node) {
		var chars = Math.max(String(node.label || "").length, String(node.sub || "").length);
		return Math.min(node.maxLabel || 140, Math.max(40, chars * 6.3));
	}

	// collide keeps a ball's label clear of the next ball; a daily job keeps three radii of room.
	function collide(node) {
		var half = Math.min(60, labelWidth(node) / 2);
		var need = Math.sqrt(half * half + 30 * 30);
		if (node.kind === "external") return Math.max(34, need);
		if (node.role === "daily") return Math.max(need, radius(node) * 3 + 20);
		return Math.max(radius(node) + 26, need + 4);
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

		var source = data.nodes.map(function (node) { return Object.assign({}, node); });
		var edges = data.links.map(function (link) { return Object.assign({}, link); });
		var calls = {};

		edges.forEach(function (edge) {
			if (edge.kind === "invoke") calls[edge.source] = (calls[edge.source] || 0) + 1;
		});
		var opened = {};
		var placed = {};
		var nodes = [];
		var byID = {};
		var base = 480;
		var cards = [];
		var simulation = null;

		var id = "dag" + (++seq);
		var arrow = id + "-arrow";
		var arrowOk = id + "-arrow-ok";
		var arrowDim = id + "-arrow-dim";
		var defs = svg.append("defs");

		function marker(name, color) {
			defs.append("marker").attr("id", name).attr("viewBox", "0 -4 8 8").attr("refX", 8).attr("refY", 0)
				.attr("markerWidth", 6).attr("markerHeight", 6).attr("orient", "auto")
				.append("path").attr("d", "M0,-4L8,0L0,4").style("fill", color);
		}

		marker(arrow, "var(--signal)");
		marker(arrowOk, "var(--ok)");
		marker(arrowDim, "var(--line-2)");

		var layer = svg.append("g").attr("class", "dag-canvas");
		var linkLayer = layer.append("g").attr("class", "dag-links");
		var cardLinkLayer = layer.append("g").attr("class", "dag-links dag-cards-links");
		var nodeLayer = layer.append("g").attr("class", "dag-nodes");
		var cardLayer = layer.append("g").attr("class", "dag-cards");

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

		// clearance returns how far a path stays from every ball and label it misses.
		function clearance(points, source, target) {
			var least = Infinity;
			nodes.forEach(function (node) {
				if (node === source || node === target) return;
				var label = Math.min(node.maxLabel || 140, Math.max(String(node.label || "").length, String(node.sub || "").length) * 6.3 + 8);
				var box = [node.x - label / 2, node.y + radius(node) + 2, label, 28];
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

		function ballGap(points, source, target) {
			var least = Infinity;
			nodes.forEach(function (node) {
				if (node === source || node === target) return;
				points.forEach(function (point) {
					var dx = point[0] - node.x, dy = point[1] - node.y;
					var gap = Math.sqrt(dx * dx + dy * dy) - radius(node);
					if (gap < least) least = gap;
				});
			});
			return least;
		}

		// curve meets each rim square to it and bows only to clear a third ball.
		function curve(edge, steps) {
			var from = typeof edge.source === "object" ? edge.source : byID[edge.source];
			var to = typeof edge.target === "object" ? edge.target : byID[edge.target];
			if (!from || !to) return "";

			var head = rim(from, to, 2);
			var tail = rim(to, from, 4);
			var dx = to.x - from.x, dy = to.y - from.y;
			var len = Math.sqrt(dx * dx + dy * dy) || 1;
			var px = -dy / len, py = dx / len;
			var reach = Math.min(64, Math.max(14, len * 0.3));
			var best = null;

			for (var step = -steps; step <= steps; step++) {
				var bend = steps ? reach * step / steps : 0;
				var c1 = [head[0] + dx * 0.33 + px * bend, head[1] + dy * 0.33 + py * bend];
				var c2 = [head[0] + dx * 0.67 + px * bend, head[1] + dy * 0.67 + py * bend];
				var points = [];
				for (var t = 1; t < 12; t++) points.push(cubicAt(head, c1, c2, tail, t / 12));
				var gap = ballGap(points, from, to);
				var score = Math.min(gap, 24) - Math.abs(bend) * 0.6 + (gap < 0 ? gap * 3 : 0);
				if (!best || score > best.score + 0.01 || (Math.abs(score - best.score) <= 0.01 && Math.abs(bend) < Math.abs(best.bend))) {
					best = { score: score, bend: bend, c1: c1, c2: c2 };
				}
			}

			return "M" + head[0] + "," + head[1] + "C" + best.c1[0] + "," + best.c1[1] + " " + best.c2[0] + "," + best.c2[1] + " " + tail[0] + "," + tail[1];
		}

		function along(points, step) {
			var out = [];
			for (var i = 1; i < points.length; i++) {
				var a = points[i - 1], b = points[i];
				var len = Math.sqrt((b[0] - a[0]) * (b[0] - a[0]) + (b[1] - a[1]) * (b[1] - a[1])) || 1;
				for (var at = 0; at <= len; at += step) out.push([a[0] + (b[0] - a[0]) * at / len, a[1] + (b[1] - a[1]) * at / len]);
			}
			return out;
		}

		function rounded(points, radius) {
			var path = "M" + points[0][0] + "," + points[0][1];
			for (var i = 1; i < points.length; i++) {
				var prev = points[i - 1], at = points[i], next = points[i + 1];
				if (!next) {
					path += "L" + at[0] + "," + at[1];
					continue;
				}
				var inLen = Math.sqrt((at[0] - prev[0]) * (at[0] - prev[0]) + (at[1] - prev[1]) * (at[1] - prev[1])) || 1;
				var outLen = Math.sqrt((next[0] - at[0]) * (next[0] - at[0]) + (next[1] - at[1]) * (next[1] - at[1])) || 1;
				var cut = Math.min(radius, inLen / 2, outLen / 2);
				var from = [at[0] + (prev[0] - at[0]) / inLen * cut, at[1] + (prev[1] - at[1]) / inLen * cut];
				var to = [at[0] + (next[0] - at[0]) / outLen * cut, at[1] + (next[1] - at[1]) / outLen * cut];
				path += "L" + from[0] + "," + from[1] + "Q" + at[0] + "," + at[1] + " " + to[0] + "," + to[1];
			}
			return path;
		}

		// cardCurve leaves a job sideways and follows the clearest lane to the card.
		function cardCurve(job, card) {
			var laneY = card.y - 14;
			var tx = card.x + card.width / 2;
			var side = labelWidth(job) / 2 + 8;
			var best = null;

			for (var dir = -1; dir <= 1; dir += 2) {
				var rimX = job.x + dir * (radius(job) + 3);
				for (var laneX = PAD; laneX <= width - PAD; laneX += 20) {
					if ((laneX - rimX) * dir < 0) continue;
					var points = [[rimX, job.y], [laneX, job.y], [laneX, laneY], [tx, laneY], [tx, card.y]];
					var gap = clearance(along(points, 10), job, null);
					var score = gap - Math.abs(laneX - job.x) * 0.03 - Math.abs(laneX - tx) * 0.01;
					if (Math.abs(laneX - job.x) < side) score -= 100;
					if (!best || score > best.score) best = { score: score, points: points };
				}
			}

			return rounded(best.points, 8);
		}

		function cardBox(job) {
			var rows = job.steps || [];
			var chars = Math.min(54, rows.reduce(function (at, step) { return Math.max(at, String(step).length); }, String(job.label).length));
			return {
				width: Math.max(200, Math.min(430, 48 + chars * 6.3)),
				height: CARD_HEAD + Math.max(1, rows.length) * CARD_ROW + 8 + (job.can ? CARD_FOOT : 0),
			};
		}

		// pack lays the open cards in shelves under the drawing, none overlapping.
		function pack() {
			var list = [];
			var cursor = PAD, shelfY = base + 30, shelfH = 0;

			nodes.filter(function (node) { return node.kind === "job" && opened[node.id]; }).sort(function (a, b) { return a.x - b.x; }).forEach(function (job) {
				var box = cardBox(job);
				var card = { id: job.id, job: job, rows: job.steps || [], width: box.width, height: box.height, x: 0, y: 0 };
				var preferred = Math.max(PAD, Math.min(job.x - card.width / 2, width - PAD - card.width));
				if (cursor > PAD && preferred < cursor) preferred = cursor;
				if (preferred + card.width > width - PAD) {
					cursor = PAD;
					shelfY += shelfH + CARD_GAP_Y;
					shelfH = 0;
					preferred = PAD;
				}
				card.x = preferred;
				card.y = shelfY;
				cursor = preferred + card.width + CARD_GAP_X;
				shelfH = Math.max(shelfH, card.height);
				list.push(card);
			});

			var used = list.length === 0 ? 0 : shelfY + shelfH - (base + 30);
			return { cards: list, height: used };
		}

		function resizeHeight(extra) {
			var height = Math.max(440, base + (extra > 0 ? extra + 30 : 0));
			svg.attr("viewBox", [0, 0, width, height].join(" ")).attr("width", "100%").attr("height", height);
		}

		// tone marks an edge at an opened job, and dims the others while a card is open.
		function tone(edge) {
			var open = Object.keys(opened).some(function (key) { return opened[key]; });

			if (!open) return "";

			var from = typeof edge.source === "object" ? edge.source.id : edge.source;
			var to = typeof edge.target === "object" ? edge.target.id : edge.target;

			return opened[from] || opened[to] ? " focused" : " unfocused";
		}

		function buildCards() {
			var packed = pack();
			cards = packed.cards;
			resizeHeight(packed.height);

			cardLayer.selectAll("*").remove();
			cardLinkLayer.selectAll("*").remove();

			var card = cardLayer.selectAll("g")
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

			card.each(function (item) {
				if (!item.job.can) return;
				var group = d3.select(this);
				var top = item.height - CARD_FOOT;

				group.append("line").attr("class", "dag-card-rule")
					.attr("x1", 10).attr("x2", item.width - 10).attr("y1", top).attr("y2", top);

				var run = group.append("foreignObject")
					.attr("x", 12).attr("y", top + 5)
					.attr("width", item.width - 24).attr("height", 26)
					.append("xhtml:div").attr("class", "dag-card-foot")
					.append("xhtml:button")
					.attr("type", "button")
					.attr("class", "btn btn-xs")
					.attr("data-run", "")
					.attr("data-folder", item.job.folder)
					.attr("data-job", item.job.job)
					.attr("data-title", item.job.what || item.job.label)
					.attr("title", "Run " + (item.job.what || item.job.label));

				if (item.job.dir) run.attr("data-dir", item.job.dir);
				if (item.job.confirm) run.attr("data-confirm", item.job.confirm).attr("data-confirm-ok", "Run " + item.job.label);
				if (item.job.args) run.attr("data-args", item.job.args);

				run.append("xhtml:i").attr("class", "ic ic-play").attr("aria-hidden", "true");
				run.append("xhtml:span").text("Run");
			});

			function inControl(event) {
				var target = event.target;
				return !!(target && target.closest && target.closest("button, a, input, select, textarea"));
			}

			card.on("click", function (event, item) {
				if (inControl(event)) return;
				event.preventDefault();
				if (item.job.href) window.location.href = item.job.href;
			}).on("keydown", function (event, item) {
				if (inControl(event) || (event.key !== "Enter" && event.key !== " ")) return;
				event.preventDefault();
				if (item.job.href) window.location.href = item.job.href;
			});

			cardLinkLayer.selectAll("path")
				.data(cards).join("path")
				.attr("class", "dag-link exec focused")
				.attr("d", function (item) { return cardCurve(item.job, item); })
				.attr("marker-end", "url(#" + arrowOk + ")");

			link.attr("class", function (edge) { return "dag-link " + edge.kind + tone(edge); })
				.attr("marker-end", function (edge) {
					if (edge.kind !== "invoke") return null;

					return tone(edge) === " unfocused" ? "url(#" + arrowDim + ")" : "url(#" + arrow + ")";
				});
		}

		function tick() {
			nodes.forEach(function (node) {
				node.x = Math.max(30, Math.min(width - 30, node.x || 0));
				if (node.kind === "external") {
					node.y = Math.max(base * 0.6, Math.min(base - 24, node.y || 0));
				} else {
					node.y = Math.max(base * 0.12, Math.min(base - 64, node.y || 0));
				}
			});

			link.attr("d", function (edge) { return curve(edge, 7); });
			node.attr("transform", function (item) { return "translate(" + item.x + "," + item.y + ")"; });
			cardLinkLayer.selectAll("path").attr("d", function (item) { return cardCurve(item.job, item); });
		}

		var link, node;

		var hints = { setup: "the default job runs it first", daily: "runs daily" };

		// role names the job's place: the default entry, its setup, or a daily run.
		function role(item) {
			if (item.kind !== "job") return "";

			var id = item.job || item.label || "";

			if (item.default) return "default";
			if (id === "setup" || /:setup$/.test(id)) return "setup";
			if (id === "daily" || /:daily$/.test(id)) return "daily";

			return "";
		}

		// linked reports the jobs an opened card's edges reach.
		function linked() {
			var out = {};

			edges.forEach(function (edge) {
				var from = typeof edge.source === "object" ? edge.source.id : edge.source;
				var to = typeof edge.target === "object" ? edge.target.id : edge.target;

				if (opened[from]) out[to] = true;
				if (opened[to]) out[from] = true;
			});

			return out;
		}

		function render() {
			if (simulation) {
				nodes.forEach(function (item) { placed[item.id] = { x: item.x, y: item.y }; });
				simulation.stop();
			}

			layer.selectAll("g.dag-links, g.dag-nodes, g.dag-cards").remove();
			linkLayer = layer.insert("g", ".dag-nodes").attr("class", "dag-links");
			cardLinkLayer = layer.append("g").attr("class", "dag-links dag-cards-links");
			nodeLayer = layer.append("g").attr("class", "dag-nodes");
			cardLayer = layer.append("g").attr("class", "dag-cards");

			base = Math.max(460, Math.min(780, Math.round(width * 0.62)));
			nodes = source.map(function (item) { return Object.assign({}, item); });
			byID = {};
			nodes.forEach(function (item) { byID[item.id] = item; });

			var externals = nodes.filter(function (item) { return item.kind === "external"; });
			var near = linked();

			externals.forEach(function (item, index) {
				item.spreadX = PAD + (width - PAD * 2) * (index + 1) / (externals.length + 1);
			});

			nodes.forEach(function (item) {
				var prior = placed[item.id];
				item.x = prior ? prior.x : item.kind === "external" ? item.spreadX : width / 2 + (Math.random() - 0.5) * 120;
				item.y = prior ? prior.y : item.kind === "external" ? base * 0.78 : base * 0.38;
				item.maxLabel = item.maxLabel || Math.max(70, Math.min(180, width / 4));
				item.r = item.kind === "external" ? 8 : JOB_R * (1 + 0.1 * (calls[item.id] || 0));
				item.connected = !!near[item.id];
				item.role = role(item);
			});

			var simEdges = edges.map(function (edge) {
				return {
					source: typeof edge.source === "object" ? edge.source.id : edge.source,
					target: typeof edge.target === "object" ? edge.target.id : edge.target,
					kind: edge.kind,
				};
			});

			link = linkLayer.selectAll("path")
				.data(simEdges).join("path")
				.attr("class", function (edge) { return "dag-link " + edge.kind; })
				.attr("marker-end", function (edge) { return edge.kind === "invoke" ? "url(#" + arrow + ")" : null; });

			node = nodeLayer.selectAll("g")
				.data(nodes).join("g")
				.attr("class", function (item) { return "dag-node dag-" + item.kind + (item.role ? " dag-" + item.role : "") + (opened[item.id] ? " dag-open" : "") + (item.href || (item.steps && item.steps.length) ? " has-href" : ""); })
				.attr("tabindex", function (item) { return item.href || (item.steps && item.steps.length) ? 0 : null; })
				.attr("role", function (item) { return item.href || (item.steps && item.steps.length) ? "link" : null; });

			node.append("circle").attr("class", "dag-hit").attr("r", function (item) { return radius(item) + 10; });
			node.append("circle").attr("class", "dag-ball").attr("r", radius);
			node.filter(function (item) { return item.connected; }).append("circle").attr("class", "dag-dot").attr("r", 5);
			node.append("text").attr("class", "dag-label").attr("dy", function (item) { return radius(item) + 14; })
				.text(function (item) { return clip(item.label, item.maxLabel || 140); });
			node.append("text").attr("class", "dag-sub").attr("dy", function (item) { return radius(item) + 25; })
				.text(function (item) { return clip(item.sub || "", item.maxLabel || 140); });
			node.append("title").text(function (item) {
				return item.label + (item.sub ? " - " + item.sub : "") + (hints[item.role] ? "\n" + hints[item.role] : "") + (item.href ? "\n" + item.href : "") + (item.steps && item.steps.length ? "\nClick for its commands" : "");
			});

			function press(event, item) {
				if (event.defaultPrevented) return;
				if (item.kind === "job" && item.steps && item.steps.length) {
					event.preventDefault();
					opened[item.id] = !opened[item.id];
					render();
					return;
				}
				if (item.href) window.location.href = item.href;
			}

			node.on("click", press).on("keydown", function (event, item) {
				if (event.key !== "Enter" && event.key !== " ") return;
				event.preventDefault();
				press(event, item);
			});

			node.call(d3.drag()
				.on("start", function (event, item) {
					if (!event.active) simulation.alphaTarget(0.2).restart();
					item.fx = item.x;
					item.fy = item.y;
				})
				.on("drag", function (event, item) {
					item.fx = event.x;
					item.fy = event.y;
				})
				.on("end", function (event, item) {
					if (!event.active) simulation.alphaTarget(0);
					item.fx = null;
					item.fy = null;
				}));

			buildCards();

			function columnX(item) {
				if (item.kind === "external") return item.spreadX;
				return width / 2;
			}

			function layerY(item) {
				if (item.kind === "external") return base * 0.78;
				return base * 0.38;
			}

			simulation = d3.forceSimulation(nodes)
				.force("link", d3.forceLink(simEdges).id(function (item) { return item.id; })
					.distance(110).strength(0.35))
				.force("charge", d3.forceManyBody().strength(function (item) { return item.kind === "external" ? -220 : -700; }))
				.force("x", d3.forceX(columnX).strength(0.07))
				.force("y", d3.forceY(layerY).strength(0.28))
				.force("collide", d3.forceCollide().radius(collide))
				.force("center", d3.forceCenter(width / 2, base * 0.46).strength(0.06))
				.on("tick", tick)
				.on("end", function () {
					buildCards();
					tick();
				});

			tick();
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
				placed = {};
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
