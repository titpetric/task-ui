// The folder page's pipeline graph: one canvas for every pipeline file of the
// place, its jobs around a circle, and the steps of a job opened under it.
(function () {
	"use strict";

	function radius(node) {
		if (node.kind === "file") return 26;
		if (node.kind === "external") return 8;
		if (node.kind === "step") return 6;
		return 13;
	}

	function short(text) {
		text = String(text || "");
		return text.length > 22 ? text.slice(0, 21) + "..." : text;
	}

	// arc is a link drawn between the rims of two balls: it leaves and meets
	// each rim along the line of the centres, which is square to the circle,
	// and bows to the side of whatever ball sits near its middle.
	function arc(edge, nodes) {
		var s = edge.source, t = edge.target;
		var dx = t.x - s.x, dy = t.y - s.y;
		var len = Math.sqrt(dx * dx + dy * dy) || 1;
		var ux = dx / len, uy = dy / len;
		var r0 = radius(s) + 2, r1 = radius(t) + 5;
		var stub = Math.min(26, len * 0.18);
		var p0x = s.x + ux * r0, p0y = s.y + uy * r0;
		var p3x = t.x - ux * r1, p3y = t.y - uy * r1;
		var ax = s.x + ux * (r0 + stub), ay = s.y + uy * (r0 + stub);
		var bx = t.x - ux * (r1 + stub), by = t.y - uy * (r1 + stub);
		var bend = bow(edge, nodes, (ax + bx) / 2, (ay + by) / 2, ux, uy, len);
		var c1x = ax + (bx - ax) * 0.33 - uy * bend, c1y = ay + (by - ay) * 0.33 + ux * bend;
		var c2x = ax + (bx - ax) * 0.67 - uy * bend, c2y = ay + (by - ay) * 0.67 + ux * bend;

		return "M" + p0x + "," + p0y + "L" + ax + "," + ay +
			"C" + c1x + "," + c1y + " " + c2x + "," + c2y + " " + bx + "," + by +
			"L" + p3x + "," + p3y;
	}

	// bow is how far a link curves aside: a gentle alternation, and a push
	// away from every ball whose rim the middle of the link comes near.
	function bow(edge, nodes, mx, my, ux, uy, len) {
		var bend = ((edge.index || 0) % 2 === 0 ? 1 : -1) * Math.min(18, len * 0.06);

		nodes.forEach(function (item) {
			if (item === edge.source || item === edge.target) return;
			var dx = mx - item.x, dy = my - item.y;
			var away = Math.sqrt(dx * dx + dy * dy) || 1;
			var clear = radius(item) + 26;
			if (away > clear * 2.2) return;
			var side = dx * -uy + dy * ux;
			var push = (1 - away / (clear * 2.2)) * Math.min(38, len * 0.2);
			bend += (side >= 0 ? -1 : 1) * push;
		});

		return Math.max(-len * 0.35, Math.min(len * 0.35, bend));
	}

	function size(host) {
		var width = Math.max(320, host.clientWidth || 960);
		var height = Math.min(820, Math.max(420, Math.round(width * 0.55)));
		return [width, height];
	}

	function draw(host) {
		var data;
		try {
			data = JSON.parse(host.getAttribute("data-graph"));
		} catch (e) {
			return;
		}
		if (!data || !data.nodes || !window.d3) return;

		var box = size(host);
		var width = box[0], height = box[1];
		var svg = d3.select(host).select("svg.dag-svg");
		var layer = svg.append("g").attr("class", "dag-canvas");
		var nodes = data.nodes.map(function (node) { return Object.assign({}, node); });
		var links = data.links.map(function (link) { return Object.assign({}, link); });
		var steps = 0;
		var marker = "dag-arrow";
		var files = nodes.filter(function (node) { return node.kind === "file"; });
		var jobs = nodes.filter(function (node) { return node.kind === "job"; });

		svg.attr("viewBox", [0, 0, width, height].join(" ")).attr("width", "100%").attr("height", height);

		var defs = svg.append("defs");
		var glow = defs.append("filter").attr("id", "dag-glow").attr("x", "-60%").attr("y", "-60%").attr("width", "220%").attr("height", "220%");
		glow.append("feGaussianBlur").attr("stdDeviation", "3").attr("result", "blur");
		var merge = glow.append("feMerge");
		merge.append("feMergeNode").attr("in", "blur");
		merge.append("feMergeNode").attr("in", "SourceGraphic");

		defs.append("marker")
			.attr("id", marker)
			.attr("viewBox", "0 -4 8 8")
			.attr("refX", 8)
			.attr("refY", 0)
			.attr("markerWidth", 6)
			.attr("markerHeight", 6)
			.attr("orient", "auto")
			.append("path").attr("d", "M0,-4L8,0L0,4").style("fill", "var(--signal)");

		var link = layer.append("g").attr("class", "dag-links").selectAll("path")
			.data(links).join("path")
			.attr("class", function (edge) { return "dag-link " + edge.kind; })
			.attr("marker-end", function (edge) { return edge.kind === "invoke" ? "url(#" + marker + ")" : null; });

		var node = layer.append("g").attr("class", "dag-nodes").selectAll("g")
			.data(nodes).join("g")
			.attr("class", function (item) { return "dag-node dag-" + item.kind + (item.default ? " dag-default" : "") + (item.href ? " has-href" : ""); })
			.attr("tabindex", function (item) { return item.href ? 0 : null; })
			.attr("role", function (item) { return item.href ? "link" : null; });

		node.append("circle").attr("r", radius);
		node.append("text").attr("class", "dag-label").attr("dy", function (item) { return radius(item) + 13; }).text(function (item) { return short(item.label); });
		node.append("text").attr("class", "dag-sub").attr("dy", function (item) { return radius(item) + 24; }).text(function (item) { return item.sub || ""; });
		node.append("title").text(function (item) {
			return item.label + (item.sub ? " - " + item.sub : "") + (item.href ? "\n" + item.href : "");
		});

		// The graph is top-down: the files in a row across the top, the jobs
		// under them and the steps of an opened job at the bottom. Each file
		// holds its column, so a place with many workflows keeps its jobs
		// under its own file.
		function anchor(item) {
			var index = files.indexOf(item);
			return width * (index + 1) / (files.length + 1);
		}

		function layerY(item) {
			if (item.kind === "file") return height * 0.16;
			if (item.kind === "external") return height * 0.5;
			if (item.kind === "step") return height * 0.86;
			return height * 0.52;
		}

		function pullY(item) {
			if (item.kind === "file") return 0.5;
			if (item.kind === "step") return 0.35;
			if (item.kind === "external") return 0.25;
			return 0.35;
		}

		// columnX is the ball a node hangs under: a job follows its file and a
		// step its job, so the drawing reads down the page and not around.
		function columnX(item) {
			if (item.kind === "file") return anchor(item);
			var up = null;
			if (item.kind === "job" && item.file) {
				up = nodes.find(function (one) { return one.id === item.file; });
			} else if (item.kind === "step" && item.parent) {
				up = nodes.find(function (one) { return one.id === item.parent; });
			}
			return up && up.x != null ? up.x : width / 2;
		}

		var simulation = d3.forceSimulation(nodes)
			.force("link", d3.forceLink(links).id(function (item) { return item.id; })
				.distance(function (edge) { return edge.kind === "root" ? Math.max(140, height * 0.34) : edge.kind === "exec" ? 34 : 90; })
				.strength(function (edge) { return edge.kind === "root" ? 0.35 : edge.kind === "exec" ? 0.8 : 0.5; }))
			.force("charge", d3.forceManyBody().strength(function (item) { return item.kind === "step" ? -40 : -320; }))
			.force("x", d3.forceX(columnX)
				.strength(function (item) { return item.kind === "file" ? 0.4 : item.kind === "job" ? 0.12 : 0.05; }))
			.force("y", d3.forceY(layerY).strength(pullY))
			.force("collide", d3.forceCollide().radius(function (item) { return radius(item) + (item.kind === "job" ? 38 : 18); }))
			.on("tick", function () {
				link.attr("d", function (edge) { return arc(edge, nodes); });
				node.attr("transform", function (item) { return "translate(" + item.x + "," + item.y + ")"; });
			});

		function open(item) {
			if (!item.steps || item.steps.length === 0 || item.open) return;
			item.open = true;

			item.steps.forEach(function (text, index) {
				var step = {
					id: "s" + steps++, label: text, sub: "step", kind: "step",
					href: item.href, x: item.x, y: item.y,
					parent: item.id,
				};
				nodes.push(step);
				links.push({ source: item.id, target: step.id, kind: "exec" });
			});

			node = layer.select("g.dag-nodes").selectAll("g")
				.data(nodes).join("g")
				.attr("class", function (entry) { return "dag-node dag-" + entry.kind + (entry.href ? " has-href" : ""); })
				.attr("tabindex", function (entry) { return entry.href ? 0 : null; })
				.attr("role", function (entry) { return entry.href ? "link" : null; });

			node.append("circle").attr("r", radius);
			node.append("text").attr("class", "dag-label").attr("dy", function (entry) { return radius(entry) + 13; }).text(function (entry) { return short(entry.label); });
			node.append("text").attr("class", "dag-sub").attr("dy", function (entry) { return radius(entry) + 24; }).text(function (entry) { return entry.sub || ""; });
			node.append("title").text(function (entry) { return entry.label + (entry.href ? "\n" + entry.href : ""); });
			bind();

			link = layer.select("g.dag-links").selectAll("path").data(links).join("path")
				.attr("class", function (edge) { return "dag-link " + edge.kind; })
				.attr("marker-end", function (edge) { return edge.kind === "invoke" ? "url(#" + marker + ")" : null; });

			simulation.nodes(nodes);
			simulation.force("link").links(links);
			simulation.alpha(0.5).restart();
		}

		function press(event, item) {
			if (event.defaultPrevented) return;
			if (item.kind === "job" && item.steps && item.steps.length > 0 && !item.open) {
				event.preventDefault();
				open(item);
				return;
			}
			if (!item.href) return;
			window.location.href = item.href;
		}

		function bind() {
			node.on("click", press).on("keydown", function (event, item) {
				if (event.key !== "Enter" && event.key !== " ") return;
				event.preventDefault();
				press(event, item);
			});
		}

		bind();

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
				item.fx = item.kind === "file" ? anchor(item) : null;
				item.fy = item.kind === "file" ? layerY(item) : null;
			}));

		var zoom = d3.zoom().scaleExtent([0.35, 3]).on("zoom", function (event) {
			layer.attr("transform", event.transform);
		});

		svg.call(zoom).on("dblclick.zoom", null);

		if (window.ResizeObserver) {
			var resize = new ResizeObserver(function () {
				var next = size(host);
				width = next[0];
				height = next[1];
				svg.attr("viewBox", [0, 0, width, height].join(" ")).attr("height", height);
				simulation.force("y", d3.forceY(layerY).strength(pullY)).alpha(0.2).restart();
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
