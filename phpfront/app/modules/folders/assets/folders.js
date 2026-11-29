// The folder page's pipeline graphs: one force drawing per pipeline file,
// from the file to its targets and from each target to what it invokes.
(function () {
	"use strict";

	var graphs = 0;

	function radius(node) {
		if (node.kind === "file") return 24;
		if (node.kind === "standalone") return 18;
		if (node.kind === "external") return 9;
		return 13;
	}

	function short(text) {
		text = String(text || "");
		return text.length > 24 ? text.slice(0, 23) + "..." : text;
	}

	function size(host, data) {
		var width = Math.max(320, host.clientWidth || 900);
		var height = Math.min(760, Math.max(360, 280 + data.nodes.length * 14));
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

		var box = size(host, data);
		var width = box[0], height = box[1];
		var svg = d3.select(host).select("svg.dag-svg");
		var layer = svg.append("g");
		var marker = "dag-arrow-" + graphs++;
		var nodes = data.nodes.map(function (node) { return Object.assign({}, node); });
		var links = data.links.map(function (link) { return Object.assign({}, link); });

		svg.attr("viewBox", [0, 0, width, height].join(" ")).attr("width", "100%").attr("height", height);

		var defs = svg.append("defs");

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
			.attr("class", function (item) { return "dag-node dag-" + item.kind + (item.href ? " has-href" : ""); })
			.attr("tabindex", function (item) { return item.href ? 0 : null; })
			.attr("role", function (item) { return item.href ? "link" : null; });

		node.append("circle").attr("r", radius);
		node.append("text").attr("class", "dag-label").attr("dy", function (item) { return radius(item) + 14; }).text(function (item) { return short(item.label); });
		node.append("text").attr("class", "dag-sub").attr("dy", function (item) { return radius(item) + 26; }).text(function (item) { return item.sub || ""; });
		node.append("title").text(function (item) {
			return item.label + (item.sub ? " - " + item.sub : "") + (item.href ? "\n" + item.href : "");
		});

		node.on("click", function (event, item) {
			if (event.defaultPrevented || !item.href) return;
			window.location.href = item.href;
		}).on("keydown", function (event, item) {
			if (!item.href || (event.key !== "Enter" && event.key !== " ")) return;
			event.preventDefault();
			window.location.href = item.href;
		});

		var file = nodes.filter(function (item) { return item.kind === "file"; })[0];
		var side = nodes.filter(function (item) { return item.kind === "standalone"; })[0];

		function anchor(item, x, y) {
			if (!item) return;
			item.fx = x;
			item.fy = y;
		}

		anchor(file, width / 2, 48);
		anchor(side, width / 2, height - 48);

		var simulation = d3.forceSimulation(nodes)
			.force("link", d3.forceLink(links).id(function (item) { return item.id; })
				.distance(function (edge) { return edge.kind === "root" ? 120 : edge.kind === "standalone" ? 150 : 86; })
				.strength(function (edge) { return edge.kind === "root" ? 0.35 : 0.7; }))
			.force("charge", d3.forceManyBody().strength(-320))
			.force("center", d3.forceCenter(width / 2, height / 2))
			.force("collide", d3.forceCollide().radius(function (item) { return radius(item) + 28; }))
			.on("tick", function () {
				link
					.attr("x1", function (edge) { return edge.source.x; })
					.attr("y1", function (edge) { return edge.source.y; })
					.attr("x2", function (edge) { return edge.target.x; })
					.attr("y2", function (edge) { return edge.target.y; });
				node.attr("transform", function (item) { return "translate(" + item.x + "," + item.y + ")"; });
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
				if (item.kind !== "file" && item.kind !== "standalone") {
					item.fx = null;
					item.fy = null;
				}
			}));

		var zoom = d3.zoom().scaleExtent([0.4, 3]).on("zoom", function (event) {
			layer.attr("transform", event.transform);
		});

		svg.call(zoom).on("dblclick.zoom", null);

		if (window.ResizeObserver) {
			var resize = new ResizeObserver(function () {
				var box = size(host, data);
				width = box[0];
				height = box[1];
				svg.attr("viewBox", [0, 0, width, height].join(" ")).attr("height", height);
				anchor(file, width / 2, 48);
				anchor(side, width / 2, height - 48);
				simulation.force("center", d3.forceCenter(width / 2, height / 2)).alpha(0.25).restart();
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
