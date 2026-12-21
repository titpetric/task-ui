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
	var GROUP_GAP = 32;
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
		var nodes = [];
		var byID = {};
		var base = 480;
		var cards = [];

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
		var hullLayer = layer.append("g").attr("class", "dag-hulls");
		var linkLayer = layer.append("g").attr("class", "dag-links");
		var cardLinkLayer = layer.append("g").attr("class", "dag-links dag-cards-links");
		var nodeLayer = layer.append("g").attr("class", "dag-nodes");
		var cardLayer = layer.append("g").attr("class", "dag-cards");

		function rimPoint(node, angle, gap) {
			var r = radius(node) + gap;
			return [node.x + Math.cos(angle) * r, node.y + Math.sin(angle) * r];
		}

		function edgeDirection(a, b) {
			return Math.atan2(b.y - a.y, b.x - a.x);
		}

		function assignPorts() {
			var out = {}, incoming = {};
			edges.forEach(function (edge) {
				var from = byID[edge.source], to = byID[edge.target];
				if (!from || !to) return;
				edge._from = from;
				edge._to = to;
				(out[from.id] = out[from.id] || []).push(edge);
				(incoming[to.id] = incoming[to.id] || []).push(edge);
			});
			function place(list, fromKey, toKey, key) {
				list.forEach(function (edge) {
					edge[key] = edgeDirection(edge[fromKey], edge[toKey]);
				});
			}
			Object.keys(out).forEach(function (id) { place(out[id], "_from", "_to", "_outAngle"); });
			Object.keys(incoming).forEach(function (id) { place(incoming[id], "_to", "_from", "_inAngle"); });
		}

		function edgeGap(points, from, to) {
			var least = Infinity;
			nodes.forEach(function (node) {
				if (node === from || node === to) return;
				var label = Math.min(node.maxLabel || 140, Math.max(String(node.label || "").length, String(node.sub || "").length) * 6.3 + 8);
				var box = [node.x - label / 2, node.y + radius(node) + 4, label, 24];
				points.forEach(function (point) {
					var dx = point[0] - node.x, dy = point[1] - node.y;
					var gap = Math.sqrt(dx * dx + dy * dy) - radius(node) - 5;
					if (gap < least) least = gap;
					var bx = Math.max(box[0], Math.min(point[0], box[0] + box[2]));
					var by = Math.max(box[1], Math.min(point[1], box[1] + box[3]));
					gap = Math.sqrt((point[0] - bx) * (point[0] - bx) + (point[1] - by) * (point[1] - by)) - 4;
					if (gap < least) least = gap;
				});
			});
			return least;
		}

		function edgeCrossings(points, others) {
			var count = 0;
			others.forEach(function (line) {
				var hit = false;
				for (var i = 1; i < points.length && !hit; i++) {
					for (var j = 1; j < line.length; j++) {
						if (crosses(points[i - 1], points[i], line[j - 1], line[j])) {
							hit = true;
							break;
						}
					}
				}
				if (hit) count++;
				else {
					for (var a = 0; a < points.length && !hit; a++) {
						for (var b = 0; b < line.length; b++) {
							var dx = points[a][0] - line[b][0], dy = points[a][1] - line[b][1];
							if (dx * dx + dy * dy < 25) { hit = true; break; }
						}
					}
					if (hit) count += 0.4;
				}
			});
			return count;
		}

		// curveShape meets each rim square to its port and avoids other links and nodes.
		function curveShape(edge, steps, others) {
			var from = edge._from || (typeof edge.source === "object" ? edge.source : byID[edge.source]);
			var to = edge._to || (typeof edge.target === "object" ? edge.target : byID[edge.target]);
			if (!from || !to) return null;

			var outAngle = edge._outAngle !== undefined ? edge._outAngle : edgeDirection(from, to);
			var inAngle = edge._inAngle !== undefined ? edge._inAngle : edgeDirection(to, from);
			var head = rimPoint(from, outAngle, 2);
			var tail = rimPoint(to, inAngle, 4);
			var dx = tail[0] - head[0], dy = tail[1] - head[1];
			var len = Math.sqrt(dx * dx + dy * dy) || 1;
			var px = -dy / len, py = dx / len;
			var reach = Math.min(360, Math.max(24, len * 0.5));
			var best = null;

			for (var step = -steps; step <= steps; step++) {
				var bend = steps ? reach * step / steps : 0;
				var c1 = [head[0] + dx * 0.33 + px * bend, head[1] + dy * 0.33 + py * bend];
				var c2 = [head[0] + dx * 0.67 + px * bend, head[1] + dy * 0.67 + py * bend];
				var points = [];
				for (var t = 0; t <= 14; t++) points.push(cubicAt(head, c1, c2, tail, t / 14));
				var gap = edgeGap(points, from, to);
				var cross = others ? edgeCrossings(points, others) : 0;
				var score = Math.min(gap, 22) - Math.abs(bend) * 0.22 - cross * 45 + (gap < 0 ? gap * 4 : 0);
				if (!best || score > best.score + 0.01 || (Math.abs(score - best.score) <= 0.01 && Math.abs(bend) < Math.abs(best.bend))) {
					best = { score: score, bend: bend, c1: c1, c2: c2 };
				}
			}

			return { head: head, c1: best.c1, c2: best.c2, tail: tail };
		}

		function routeEdges() {
			var others = [];
			assignPorts();
			edges.forEach(function (edge) {
				var shape = curveShape(edge, 11, others);
				edge._shape = shape;
				edge._points = [];
				if (shape) {
					for (var t = 0; t <= 14; t++) edge._points.push(cubicAt(shape.head, shape.c1, shape.c2, shape.tail, t / 14));
				}
				others.push(edge._points);
			});
		}

		function curve(edge) {
			var shape = edge._shape;
			if (!shape) return "";
			return "M" + shape.head[0] + "," + shape.head[1] + "C" + shape.c1[0] + "," + shape.c1[1] + " " + shape.c2[0] + "," + shape.c2[1] + " " + shape.tail[0] + "," + shape.tail[1];
		}

		function cubicAt(p0, c1, c2, p3, t) {
			var u = 1 - t;
			return [
				u * u * u * p0[0] + 3 * u * u * t * c1[0] + 3 * u * t * t * c2[0] + t * t * t * p3[0],
				u * u * u * p0[1] + 3 * u * u * t * c1[1] + 3 * u * t * t * c2[1] + t * t * t * p3[1],
			];
		}

		// cardGap is how far a path to the card stays from every ball, label and other card.
		function cardGap(points, job) {
			var least = Infinity;

			nodes.forEach(function (node) {
				var label = Math.min(node.maxLabel || 140, Math.max(String(node.label || "").length, String(node.sub || "").length) * 6.3 + 8);
				var box = [node.x - label / 2, node.y + radius(node) + 2, label, 28];

				points.forEach(function (point) {
					var bx = Math.max(box[0], Math.min(point[0], box[0] + box[2]));
					var by = Math.max(box[1], Math.min(point[1], box[1] + box[3]));
					var gap = Math.sqrt((point[0] - bx) * (point[0] - bx) + (point[1] - by) * (point[1] - by)) - 4;

					if (node !== job) {
						var dx = point[0] - node.x, dy = point[1] - node.y;
						gap = Math.min(gap, Math.sqrt(dx * dx + dy * dy) - radius(node) - 6);
					}

					if (gap < least) least = gap;
				});
			});

			cards.forEach(function (other) {
				if (other.id === job.id) return;

				points.forEach(function (point) {
					var bx = Math.max(other.x - 6, Math.min(point[0], other.x + other.width + 6));
					var by = Math.max(other.y - 6, Math.min(point[1], other.y + other.height + 6));
					var gap = Math.sqrt((point[0] - bx) * (point[0] - bx) + (point[1] - by) * (point[1] - by)) - 4;

					if (gap < least) least = gap;
				});
			});

			return least;
		}

		function side(a, b, c) {
			return (b[0] - a[0]) * (c[1] - a[1]) - (b[1] - a[1]) * (c[0] - a[0]);
		}

		function crosses(a, b, c, d) {
			return side(a, b, c) * side(a, b, d) < 0 && side(c, d, a) * side(c, d, b) < 0;
		}

		// otherLinks samples every link the card's own may have to cross.
		function otherLinks(job) {
			var out = [];

			edges.forEach(function (edge) {
				var from = typeof edge.source === "object" ? edge.source.id : edge.source;
				var to = typeof edge.target === "object" ? edge.target.id : edge.target;

				if (from === job.id || to === job.id) return;
				if (edge._points && edge._points.length) out.push(edge._points);
			});

			return out;
		}

		function crossed(points, others) {
			var count = 0;

			others.forEach(function (line) {
				for (var i = 1; i < points.length; i++) {
					for (var j = 1; j < line.length; j++) {
						if (crosses(points[i - 1], points[i], line[j - 1], line[j])) {
							count++;
							return;
						}
					}
				}
			});

			return count;
		}

		// cardCurve bows the card's link through the widest gap between the drawing's links.
		function cardCurve(job, card) {
			var end = [card.x + card.width / 2, card.y];
			var others = otherLinks(job);
			var reach = Math.min(140, Math.max(40, Math.hypot(end[0] - job.x, end[1] - job.y) * 0.3));
			var best = null;

			[-1, 0, 1].forEach(function (dir) {
				var dx0 = end[0] - job.x, dy0 = end[1] - job.y;
				var len0 = Math.sqrt(dx0 * dx0 + dy0 * dy0) || 1;
				var start = dir === 0
					? [job.x + dx0 / len0 * (radius(job) + 3), job.y + dy0 / len0 * (radius(job) + 3)]
					: [job.x + dir * (radius(job) + 3), job.y];
				var dx = end[0] - start[0], dy = end[1] - start[1];
				var len = Math.sqrt(dx * dx + dy * dy) || 1;
				var px = -dy / len, py = dx / len;

				[-1, 1].forEach(function (turn) {
					[0.35, 0.55, 0.75].forEach(function (frac) {
						var bend = turn * reach * frac;
						var c1 = [start[0] + dx * 0.33 + px * bend, start[1] + dy * 0.33 + py * bend];
						var c2 = [start[0] + dx * 0.67 + px * bend, start[1] + dy * 0.67 + py * bend];
						var points = [];
						for (var t = 1; t < 14; t++) points.push(cubicAt(start, c1, c2, end, t / 14));
						var score = Math.min(cardGap(points, job), 20) - Math.abs(bend) * 0.12 - crossed(points, others) * 12;

						if (!best || score > best.score) {
							best = { score: score, start: start, c1: c1, c2: c2, end: end };
						}
					});
				});
			});

			return "M" + best.start[0] + "," + best.start[1] + "C" + best.c1[0] + "," + best.c1[1] + " " + best.c2[0] + "," + best.c2[1] + " " + best.end[0] + "," + best.end[1];
		}

		function convex(points) {
			var list = points.slice().sort(function (a, b) { return a[0] - b[0] || a[1] - b[1]; });
			var lower = [], upper = [];

			function turn(o, a, b) {
				return (a[0] - o[0]) * (b[1] - o[1]) - (a[1] - o[1]) * (b[0] - o[0]);
			}

			list.forEach(function (point) {
				while (lower.length >= 2 && turn(lower[lower.length - 2], lower[lower.length - 1], point) <= 0) lower.pop();
				lower.push(point);
			});
			list.slice().reverse().forEach(function (point) {
				while (upper.length >= 2 && turn(upper[upper.length - 2], upper[upper.length - 1], point) <= 0) upper.pop();
				upper.push(point);
			});

			lower.pop();
			upper.pop();

			return lower.concat(upper);
		}

		// hullPath draws the soft boundary around the jobs of one pipeline file.
		function hullPath(group) {
			var points = [];

			group.forEach(function (item) {
				var rx = radius(item) + 22, ry = radius(item) + 34;

				for (var at = 0; at < 10; at++) {
					var angle = Math.PI * 2 * at / 10;
					points.push([item.x + Math.cos(angle) * rx, item.y + Math.sin(angle) * ry]);
				}
			});

			var hull = convex(points);

			if (hull.length < 3) return "";

			return d3.line().curve(d3.curveBasisClosed)(hull);
		}

		// groups partitions the jobs around the root jobs that run one or more of them.
		function groups() {
			var runs = {}, called = {}, adj = {}, owner = {}, queue = [], order = [];

			nodes.forEach(function (item) {
				adj[item.id] = [];
			});

			edges.forEach(function (edge) {
				var from = typeof edge.source === "object" ? edge.source.id : edge.source;
				var to = typeof edge.target === "object" ? edge.target.id : edge.target;

				if (!adj[from] || !adj[to]) return;

				adj[from].push(to);
				adj[to].push(from);

				if (edge.kind === "invoke") {
					runs[from] = true;
					if (byID[to] && byID[to].kind === "job") called[to] = true;
				}
			});

			nodes.forEach(function (item) {
				if (item.kind !== "job" || !runs[item.id] || called[item.id]) return;

				owner[item.id] = item.id;
				queue.push(item.id);
				order.push(item.id);
			});

			for (var at = 0; at < queue.length; at++) {
				adj[queue[at]].forEach(function (next) {
					if (owner[next]) return;

					owner[next] = owner[queue[at]];
					queue.push(next);
				});
			}

			var out = {};

			order.forEach(function (key) { out[key] = []; });

			nodes.forEach(function (item) {
				if (item.kind === "job" && owner[item.id]) out[owner[item.id]].push(item);
			});

			return order.map(function (key) { return { id: key, root: byID[key], items: out[key] }; });
		}

		function ringRadius(count, list, minimum) {
			if (count <= 1) return Math.max(minimum, 120);
			var need = 0;
			list.forEach(function (item) { need = Math.max(need, collide(item)); });
			var spacing = need * 1.45 + 16;
			return Math.max(minimum, spacing / (2 * Math.sin(Math.PI / count)));
		}

		// layout places each root group in its own box: the root at its center and its jobs around it.
		function layout(sets) {
			var groupOf = {};
			var extras = sets.map(function () { return []; });
			var loose = [];

			sets.forEach(function (set, index) {
				set.items.forEach(function (item) { groupOf[item.id] = index; });
			});

			nodes.forEach(function (item) {
				if (groupOf[item.id] !== undefined) return;
				var at;
				if (item.kind === "external") {
					edges.forEach(function (edge) {
						if (at !== undefined) return;
						var from = typeof edge.source === "object" ? edge.source.id : edge.source;
						var to = typeof edge.target === "object" ? edge.target.id : edge.target;
						if (from === item.id && groupOf[to] !== undefined) at = groupOf[to];
						else if (to === item.id && groupOf[from] !== undefined) at = groupOf[from];
					});
				}
				if (at !== undefined) extras[at].push(item);
				else loose.push(item);
			});

			var boxes = [];
			sets.forEach(function (set, index) {
				var root = set.root;
				var members = set.items;
				if (!root || members.length === 0) return;
				var member = {};
				members.forEach(function (item) { member[item.id] = true; });
				var children = {}, depth = {}, parent = {}, queue = [root.id];
				members.forEach(function (item) { children[item.id] = []; });
				edges.forEach(function (edge) {
					var from = typeof edge.source === "object" ? edge.source.id : edge.source;
					var to = typeof edge.target === "object" ? edge.target.id : edge.target;
					if (!member[from] || !member[to]) return;
					children[from].push(to);
				});
				depth[root.id] = 0;
				for (var at = 0; at < queue.length; at++) {
					children[queue[at]].forEach(function (next) {
						if (depth[next] !== undefined) return;
						depth[next] = depth[queue[at]] + 1;
						parent[next] = queue[at];
						queue.push(next);
					});
				}
				members.forEach(function (item) { if (depth[item.id] === undefined) depth[item.id] = 1; });
				var levels = {};
				members.forEach(function (item) {
					if (item === root) return;
					var d = depth[item.id];
					(levels[d] = levels[d] || []).push(item);
				});
				var angle = {};
				root.x = 0;
				root.y = 0;
				angle[root.id] = 0;
				var inner = radius(root) + 34;
				Object.keys(levels).map(Number).sort(function (a, b) { return a - b; }).forEach(function (d) {
					var list = levels[d].slice().sort(function (a, b) {
						var pa = angle[parent[a.id]], pb = angle[parent[b.id]];
						if (pa !== undefined && pb !== undefined && Math.abs(pa - pb) > 0.001) return pa - pb;
						return String(a.id).localeCompare(String(b.id));
					});
					var r = ringRadius(list.length, list, inner + 64);
					list.forEach(function (item, i) {
						var a = -Math.PI / 2 + Math.PI * 2 * i / list.length;
						item.x = Math.cos(a) * r;
						item.y = Math.sin(a) * r;
						angle[item.id] = a;
					});
					inner = r;
				});
				var extra = extras[index] || [];
				if (extra.length) {
					var r = inner + 78;
					extra.forEach(function (item, i) {
						var a = (i - (extra.length - 1) / 2) * 0.35;
						var linked = null;
						edges.forEach(function (edge) {
							if (linked) return;
							var from = typeof edge.source === "object" ? edge.source.id : edge.source;
							var to = typeof edge.target === "object" ? edge.target.id : edge.target;
							if (from === item.id) linked = to;
							else if (to === item.id) linked = from;
						});
						var base = linked !== null && angle[linked] !== undefined ? angle[linked] : -Math.PI / 2;
						item.x = Math.cos(base + a) * r;
						item.y = Math.sin(base + a) * r;
					});
				}
				var all = members.concat(extra), minX = Infinity, maxX = -Infinity, minY = Infinity, maxY = -Infinity;
				all.forEach(function (item) {
					var half = labelWidth(item) / 2 + 8;
					var top = item.y - radius(item) - 8;
					var bottom = item.y + radius(item) + 30;
					minX = Math.min(minX, item.x - half);
					maxX = Math.max(maxX, item.x + half);
					minY = Math.min(minY, top);
					maxY = Math.max(maxY, bottom);
				});
				all.forEach(function (item) {
					item.x -= minX;
					item.y -= minY;
				});
				boxes.push({ set: set, items: all, width: maxX - minX, height: maxY - minY });
			});

			var cursor = PAD, shelfY = PAD, shelfH = 0, bottom = PAD;
			boxes.forEach(function (box) {
				if (cursor > PAD && cursor + box.width > width - PAD) {
					cursor = PAD;
					shelfY += shelfH + GROUP_GAP;
					shelfH = 0;
				}
				box.items.forEach(function (item) {
					item.x += cursor;
					item.y += shelfY;
				});
				cursor += box.width + GROUP_GAP;
				shelfH = Math.max(shelfH, box.height);
				bottom = shelfY + shelfH;
			});

			if (loose.length) {
				var x = PAD, y = bottom + 32, rowH = 0;
				loose.forEach(function (item) {
					var w = Math.max(130, labelWidth(item) + 32);
					if (x > PAD && x + w > width - PAD) {
						x = PAD;
						y += rowH + 26;
						rowH = 0;
					}
					item.x = x + w / 2;
					item.y = y + 34;
					x += w;
					rowH = Math.max(rowH, 78);
				});
				bottom = y + rowH;
			}

			assignPorts();
			return Math.max(300, bottom + PAD);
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
			routeEdges();
			hulls.attr("d", hullPath);
			link.attr("d", curve);
			node.attr("transform", function (item) { return "translate(" + item.x + "," + item.y + ")"; });
			cardLinkLayer.selectAll("path").attr("d", function (item) { return cardCurve(item.job, item); });
		}

		var link, node, hulls;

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
			layer.selectAll("g.dag-hulls, g.dag-links, g.dag-nodes, g.dag-cards").remove();
			hullLayer = layer.append("g").attr("class", "dag-hulls");
			linkLayer = layer.append("g").attr("class", "dag-links");
			cardLinkLayer = layer.append("g").attr("class", "dag-links dag-cards-links");
			nodeLayer = layer.append("g").attr("class", "dag-nodes");
			cardLayer = layer.append("g").attr("class", "dag-cards");

			nodes = source.map(function (item) { return Object.assign({}, item); });
			byID = {};
			nodes.forEach(function (item) { byID[item.id] = item; });

			var near = linked();

			nodes.forEach(function (item) {
				item.maxLabel = item.maxLabel || Math.max(70, Math.min(180, width / 4));
				item.r = item.kind === "external" ? 8 : JOB_R * (1 + 0.1 * (calls[item.id] || 0));
				item.connected = !!near[item.id];
				item.role = role(item);
			});

			var sets = groups();
			edges.forEach(function (edge) {
				edge._from = typeof edge.source === "object" ? edge.source : byID[edge.source];
				edge._to = typeof edge.target === "object" ? edge.target : byID[edge.target];
			});
			base = layout(sets);
			routeEdges();

			hulls = hullLayer.selectAll("path")
				.data(sets.map(function (set) { return set.items; })).join("path")
				.attr("class", "dag-hull");

			link = linkLayer.selectAll("path")
				.data(edges).join("path")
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
				.on("drag", function (event, item) {
					item.x = event.x;
					item.y = event.y;
					tick();
				}));

			tick();
			buildCards();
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
