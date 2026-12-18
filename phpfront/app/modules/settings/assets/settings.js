(function () {
  "use strict";

  function contextLabel(size) {
    if (!size) return "";
    if (size >= 1000000) return (size / 1000000).toFixed(1).replace(/\.0$/, "") + "M";
    if (size >= 1000) return Math.round(size / 1000) + "k";
    return String(size);
  }

  document.querySelectorAll("[data-model-picker]").forEach(function (picker) {
    var form = picker.closest("form");
    if (!form) return;
    var list = picker.querySelector("[data-model-list]");
    var button = picker.querySelector("[data-model-load]");
    var field = picker.closest(".field");
    var status = field ? field.querySelector("[data-model-status]") : null;

    function setStatus(text, bad) {
      if (!status) return;
      status.textContent = text;
      status.classList.toggle("bad", !!bad);
    }

    button.addEventListener("click", function () {
      var body = {
        id: picker.dataset.id || "",
        provider: form.elements.provider ? form.elements.provider.value : "",
        base_url: form.elements.base_url ? form.elements.base_url.value : "",
        api_key: form.elements.api_key ? form.elements.api_key.value : "",
        clear_key: form.elements.clear_key ? form.elements.clear_key.checked : false
      };
      button.disabled = true;
      setStatus("Fetching models from the endpoint...", false);
      fetch(picker.dataset.probe || "/api/model-resources/probe", {
        method: "POST",
        credentials: "same-origin",
        headers: { "Content-Type": "application/json", "Accept": "application/json" },
        body: JSON.stringify(body)
      }).then(function (res) {
        return res.text().then(function (text) {
          var data = {};
          try { data = text ? JSON.parse(text) : {}; } catch (e) { data = { error: text }; }
          if (!res.ok) throw new Error(data.error || ("HTTP " + res.status));
          return data;
        });
      }).then(function (data) {
        var models = Array.isArray(data.models) ? data.models : [];
        list.innerHTML = "";
        models.forEach(function (model) {
          if (!model || !model.id) return;
          var detail = model.name && model.name !== model.id ? model.name + " · " + model.id : model.id;
          if (model.context_length) detail += " · " + contextLabel(model.context_length) + " context";
          var option = document.createElement("option");
          option.value = model.id;
          option.label = detail;
          option.textContent = detail;
          list.appendChild(option);
        });
        if (!models.length) setStatus("The endpoint returned no models.", false);
        else setStatus(models.length + (models.length === 1 ? " model" : " models") + " available. Type to search or pick one.", false);
      }).catch(function (err) {
        list.innerHTML = "";
        setStatus(err.message || "Could not fetch models.", true);
      }).then(function () {
        button.disabled = false;
      });
    });
  });
})();
