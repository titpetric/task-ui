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

	function size(host) {
		var width = Math.max(320, host.clientWidth || 960);
		var height = Math.min(820, Math.max(460, Math.round(width * 0.62)));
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

		var link = layer.append("g").attr("class", "dag-links").selectAll("line")
			.data(links).join("line")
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

		// The jobs sit inside the files, which sit on the outer circle; each
		// file's jobs lean towards it, so a place with many workflows keeps
		// its own under its own file.
		var fileIndex = {};
		files.forEach(function (file, index) {
			var angle = (2 * Math.PI * index) / Math.max(1, files.length) - Math.PI / 2;
			file.angle = angle;
			fileIndex[file.id] = index;
		});

		function ring(item) {
			if (item.kind === "file") return Math.min(width, height) * 0.4;
			if (item.kind === "external") return Math.min(width, height) * 0.16;
			return Math.min(width, height) * 0.26;
		}

		var simulation = d3.forceSimulation(nodes)
			.force("link", d3.forceLink(links).id(function (item) { return item.id; })
				.distance(function (edge) { return edge.kind === "root" ? 150 : edge.kind === "exec" ? 34 : 90; })
				.strength(function (edge) { return edge.kind === "root" ? 0.18 : edge.kind === "exec" ? 0.9 : 0.55; }))
			.force("charge", d3.forceManyBody().strength(function (item) { return item.kind === "step" ? -40 : -260; }))
			.force("radial", d3.forceRadial(ring, width / 2, height / 2).strength(function (item) { return item.kind === "step" ? 0 : 0.08; }))
			.force("collide", d3.forceCollide().radius(function (item) { return radius(item) + (item.kind === "job" ? 38 : 18); }))
			.on("tick", function () {
				link
					.attr("x1", function (edge) { return edge.source.x; })
					.attr("y1", function (edge) { return edge.source.y; })
					.attr("x2", function (edge) { return edge.target.x; })
					.attr("y2", function (edge) { return edge.target.y; });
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

			link = layer.select("g.dag-links").selectAll("line").data(links).join("line")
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
				item.fx = item.kind === "file" ? width / 2 + ring(item) * Math.cos(item.angle) : null;
				item.fy = item.kind === "file" ? height / 2 + ring(item) * Math.sin(item.angle) : null;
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
				simulation.force("radial", d3.forceRadial(ring, width / 2, height / 2).strength(function (item) { return item.kind === "step" ? 0 : 0.08; })).alpha(0.2).restart();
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
