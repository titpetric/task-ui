<?php

namespace Task;

// Filters builds the scope of the shared filters component: a GET form of
// labelled fields, optional advanced fields and a clear link.
class Filters {
	var $data;

	function __construct($action, $class = "filters", $submit = "Filter") {
		$this->data = [
			"action" => $action,
			"class" => $class,
			"submit" => $submit,
			"fields" => [],
			"advanced" => [],
			"hidden" => [],
			"clear" => "",
			"clearLabel" => "Clear",
			"details" => false,
			"detailsLabel" => "Filters",
			"open" => false,
			"detailed" => false,
			"htmx" => false,
			"datalist" => [],
			"moreClass" => $class . "-more",
			"fieldsClass" => $class . "-fields",
			"actionsClass" => $class . "-actions",
		];
	}

	/** choices turns a list of values into select options. */
	static function choices($values, $selected = "") {
		$out = [];

		foreach ($values as $value) {
			$out[] = [
				"value" => (string)$value,
				"label" => (string)$value,
				"selected" => (string)$value === (string)$selected,
			];
		}

		return $out;
	}

	/** field adds a field to the form. */
	function field($field) {
		$this->data["fields"][] = self::normalize($field);

		return $this;
	}

	/** advanced adds a field under the Filters fold. */
	function advanced($field) {
		$this->data["advanced"][] = self::normalize($field);

		return $this;
	}

	/** hidden adds a hidden query value. */
	function hidden($name, $value) {
		$this->data["hidden"][] = ["name" => $name, "value" => $value];

		return $this;
	}

	/** clear adds a link that resets the filters. */
	function clear($href, $label = "Clear") {
		$this->data["clear"] = $href;
		$this->data["clearLabel"] = $label;

		return $this;
	}

	/** fold puts the advanced fields under a details summary. */
	function fold($label, $open = false, $detailed = false) {
		$this->data["details"] = true;
		$this->data["detailsLabel"] = $label;
		$this->data["open"] = $open;
		$this->data["detailed"] = $detailed;

		return $this;
	}

	/** htmx swaps the runs view in place. */
	function htmx() {
		$this->data["htmx"] = true;

		return $this;
	}

	/** datalist adds a datalist of suggestions for a field. */
	function datalist($id, $values) {
		$this->data["datalist"][] = ["id" => $id, "values" => $values];

		return $this;
	}

	/** classes overrides the fold's class names. */
	function classes($more, $fields, $actions) {
		$this->data["moreClass"] = $more;
		$this->data["fieldsClass"] = $fields;
		$this->data["actionsClass"] = $actions;

		return $this;
	}

	/** normalize fills a field's defaults. */
	static function normalize($field) {
		return $field + [
			"name" => "",
			"label" => "",
			"type" => "text",
			"value" => "",
			"id" => "",
			"class" => "",
			"labelClass" => "",
			"placeholder" => "",
			"aria" => "",
			"shortcut" => "",
			"title" => "",
			"list" => "",
			"empty" => "",
			"options" => [],
		];
	}

	/** data is the scope the component reads. */
	function data() {
		return $this->data;
	}
}
