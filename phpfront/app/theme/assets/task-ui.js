// task-ui: the run dialog, the forms, and the live parts of the pages.
//
// A run is a session on the server; the dialog is a window on it. Opening
// the dialog attaches, closing it detaches, and the run goes on either way.
// Binary frames are terminal bytes, text frames are JSON control messages.
// Every change a page makes goes through the JSON API under /api.
(function () {
  "use strict";

  var dialog = document.getElementById("run-dialog");
  var els = dialog && {
    kind: document.getElementById("run-kind"),
    title: document.getElementById("run-title"),
    subtitle: document.getElementById("run-subtitle"),
    who: document.getElementById("run-who"),
    state: document.getElementById("run-state"),
    elapsed: document.getElementById("run-elapsed"),
    host: document.getElementById("run-terminal"),
    notice: document.getElementById("run-notice"),
    hint: document.getElementById("run-hint"),
    attach: document.getElementById("run-attach"),
    force: document.getElementById("run-force"),
    again: document.getElementById("run-again"),
    stop: document.getElementById("run-stop"),
    kill: document.getElementById("run-kill"),
    close: document.getElementById("run-close"),
    page: document.getElementById("run-page"),
    reason: document.getElementById("run-reason"),
    reasonText: document.getElementById("run-reason-text"),
    rec: document.getElementById("run-rec"),
    replay: document.getElementById("run-replay"),
    pause: document.getElementById("run-pause"),
    restart: document.getElementById("run-restart"),
    take: document.getElementById("run-take"),
    input: document.getElementById("run-input"),
    chain: document.getElementById("run-chain"),
    prev: document.getElementById("run-prev"),
    pos: document.getElementById("run-pos"),
    next: document.getElementById("run-next"),
    report: document.getElementById("run-report"),
  };

  var session = null; // { run, spec, ws, term, fit, timer, onResize, finished, changed }

  // ---------------------------------------------------------------- mount

  // The pages answer under a prefix while the port runs, and a link this
  // script writes has to stay on the front end that drew the page. The
  // brand links the home page, so its href names the mount: "/" is no
  // prefix. The API is one mount for both, so an /api call never asks.
  var prefix = null;
  function mount() {
    if (prefix === null) {
      var home = document.querySelector("header h1 a");
      var href = home ? home.getAttribute("href") : "/";
      prefix = href === "/" ? "" : href.replace(/\/+$/, "");
    }
    return prefix;
  }

  // ------------------------------------------------------------------ api

  function api(method, url, body) {
    var init = { method: method, credentials: "same-origin", headers: { Accept: "application/json" } };
    if (body !== undefined) {
      init.headers["Content-Type"] = "application/json";
      init.body = JSON.stringify(body);
    }
    return fetch(url, init).then(function (res) {
      if (res.status === 204) return { status: res.status, data: {} };
      return res.text().then(function (text) {
        var data = {};
        try { data = text ? JSON.parse(text) : {}; } catch (e) { data = { error: text }; }
        return { status: res.status, data: data };
      });
    });
  }

  function escapeHTML(s) {
    return String(s).replace(/[&<>"']/g, function (c) {
      return { "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c];
    });
  }

  function initials(name) {
    var words = String(name || "?").trim().split(/[\s._@-]+/).filter(Boolean);
    var text = words.length >= 2 ? words[0].charAt(0) + words[1].charAt(0) : (words[0] || "?").slice(0, 2);
    return text.toUpperCase();
  }

  // The role of each user by name, which the page carries on its body.
  var roles = (function () {
    try {
      return JSON.parse(document.body.dataset.roles || "{}") || {};
    } catch (e) {
      return {};
    }
  })();

  // The named workspaces, which the page carries on its body.
  var workspaces = (function () {
    try {
      return JSON.parse(document.body.dataset.workspaces || "{}") || {};
    } catch (e) {
      return {};
    }
  })();

  // The workspace the page is in, which the page carries on its body.
  var workspace = document.body.dataset.workspace || "";

  // pageHref is a main page's link in the workspace being read.
  function pageHref(path) {
    if (workspace === "") return mount() + path;
    return workspaceHref(workspace, path === "/" ? "" : path);
  }

  // workspaceHref is a page's link in a named workspace.
  function workspaceHref(folder, path) {
    return mount() + "/w/" + encodeURIComponent(folder) + path;
  }

  // Picking a workspace stores it for the pages that name none, then opens
  // it. The link carries the page, so it works without the script.
  document.addEventListener("click", function (event) {
    var pick = event.target.closest(".workspace-option");
    if (!pick || event.metaKey || event.ctrlKey || event.shiftKey || event.button !== 0) return;
    var match = /\/w\/([^\/?#]+)/.exec(pick.getAttribute("href") || "");
    if (!match) return;
    event.preventDefault();
    var href = pick.href;
    api("PUT", "/api/me/settings", { workspace: decodeURIComponent(match[1]) }).then(function () {
      window.location.href = href;
    });
  });

  // The workspace switch's arrow opens and closes its list; a click elsewhere
  // or Escape closes it, and the arrow keys move through its options.
  var workspaceSwitch = document.querySelector(".workspace-switch");
  if (workspaceSwitch) {
    var workspaceToggle = workspaceSwitch.querySelector("summary");
    var syncWorkspaceSwitch = function () {
      if (workspaceToggle) workspaceToggle.setAttribute("aria-expanded", workspaceSwitch.open ? "true" : "false");
    };
    syncWorkspaceSwitch();
    workspaceSwitch.addEventListener("toggle", syncWorkspaceSwitch);
    document.addEventListener("click", function (event) {
      if (workspaceSwitch.open && !workspaceSwitch.contains(event.target)) workspaceSwitch.removeAttribute("open");
    });
    workspaceSwitch.addEventListener("keydown", function (event) {
      var options = Array.prototype.slice.call(workspaceSwitch.querySelectorAll(".workspace-option"));
      if (!options.length) return;
      if (!workspaceSwitch.open && (event.key === "ArrowDown" || event.key === "ArrowUp" || event.key === "Home" || event.key === "End")) {
        workspaceSwitch.open = true;
        syncWorkspaceSwitch();
      }
      var at = options.indexOf(document.activeElement);
      if (event.key === "ArrowDown") {
        event.preventDefault();
        options[(at + 1) % options.length].focus();
      } else if (event.key === "ArrowUp") {
        event.preventDefault();
        options[(at <= 0 ? options.length : at) - 1].focus();
      } else if (event.key === "Home") {
        event.preventDefault();
        options[0].focus();
      } else if (event.key === "End") {
        event.preventDefault();
        options[options.length - 1].focus();
      } else if (event.key === "Escape") {
        event.preventDefault();
        workspaceSwitch.removeAttribute("open");
        if (workspaceToggle) workspaceToggle.focus();
      }
    });
  }

  // folderHref returns the path of a folder's page, as Page.Href does: /f
  // for the root and /f/<id> for every folder under it.
  function folderHref(id) {
    if (id === "" || id === "internal") return mount() + "/f";
    return mount() + "/f/" + id;
  }

  // avatarHTML draws the initials of a user in the colour of their role,
  // as the avatar template does.
  function avatarHTML(name) {
    var role = Object.prototype.hasOwnProperty.call(roles, name) ? roles[name] : "";
    return '<span class="avatar sm' + (role ? " role-" + escapeHTML(role) : "") + '" title="' + escapeHTML(name) + '">' + escapeHTML(initials(name)) + "</span>";
  }

  // menuHTML draws a [...] menu as the menu template does, for the rows
  // a script adds: label names the button, details are [label, value]
  // pairs, items are {icon, label, href, attrs, danger}, attrs an object
  // of data-* attributes, false or null left out. The danger items go
  // last, after a line; a null item ends a group. No item draws nothing.
  function menuHTML(label, details, items) {
    var groups = [[]], danger = [];
    items.forEach(function (item) {
      if (item === null) groups.push([]);
      else if (item && item.danger) danger.push(item);
      else if (item) groups[groups.length - 1].push(item);
    });
    groups.push(danger);
    groups = groups.filter(function (g) { return g.length; });
    details = (details || []).filter(Boolean);
    if (!groups.length && !details.length) return "";
    var draw = function (item) {
      var attrs = Object.keys(item.attrs || {}).map(function (name) {
        return " " + name + '="' + escapeHTML(item.attrs[name]) + '"';
      }).join("");
      var body = '<i class="ic ic-' + escapeHTML(item.icon) + '" aria-hidden="true"></i><span>' + escapeHTML(item.label) + "</span>";
      var cls = "more-item" + (item.danger ? " danger" : "");
      return item.href ?
        '<a class="' + cls + '" role="menuitem" href="' + escapeHTML(item.href) + '"' + attrs + ">" + body + "</a>" :
        '<button type="button" class="' + cls + '" role="menuitem"' + attrs + ">" + body + "</button>";
    };
    var who = escapeHTML(label);
    return '<details class="more-menu"><summary class="btn-icon" aria-haspopup="menu" aria-expanded="false" title="' + who + '" aria-label="' + who + '">' +
      '<i class="ic ic-more" aria-hidden="true"></i></summary><div class="more-list">' +
      (details.length ? '<dl class="more-details">' + details.map(function (d) {
        return "<dt>" + escapeHTML(d[0]) + "</dt><dd" + (d[2] ? ' class="mono"' : "") + ">" + escapeHTML(d[1]) + "</dd>";
      }).join("") + "</dl>" : "") +
      '<div class="more-items" role="menu" aria-label="' + who + '">' +
      groups.map(function (g) { return g.map(draw).join(""); }).join('<hr class="more-sep">') +
      "</div></div></details>";
  }

  // userHTML draws a user's avatar and name as a link to their profile, as
  // the user template does. The body says who is signed in and what they may
  // see of users; a name no user holds, such as the agent a note names, has
  // no profile and draws without a link.
  function userHTML(name) {
    var me = document.body.dataset.me || "", may = document.body.dataset.userMenu || "";
    var q = encodeURIComponent(name), who = escapeHTML(name);
    var known = Object.prototype.hasOwnProperty.call(roles, name);
    var body = avatarHTML(name) + ' <span class="user-name">' + who + "</span>";
    if (!known || (name !== me && !may)) return '<span class="user-ref">' + body + "</span>";
    return '<span class="user-ref"><a class="user-link" href="' + mount() + "/users/" + q + '">' + body + "</a></span>";
  }

  // A button with data-download saves its text as a file named by
  // data-filename, such as a key's public half.
  document.addEventListener("click", function (event) {
    var btn = event.target.closest("[data-download]");
    if (!btn) return;
    var link = document.createElement("a");
    link.href = URL.createObjectURL(new Blob([btn.dataset.download + "\n"], { type: "text/plain" }));
    link.download = btn.dataset.filename || "download.txt";
    document.body.appendChild(link);
    link.click();
    link.remove();
    setTimeout(function () { URL.revokeObjectURL(link.href); }, 1000);
  });

  // A row with data-href opens that page on a click anywhere in it, but
  // not on a link, a button or a menu of its own, nor when text is
  // selected.
  document.addEventListener("click", function (event) {
    var row = event.target.closest("tr[data-href]");
    if (!row || event.target.closest("a, button, summary, details, input, label, select, textarea")) return;
    if (String(window.getSelection() || "") !== "") return;
    window.location.href = row.dataset.href;
  });

  // ------------------------------------------------------------- terminal

  function css(name) {
    return getComputedStyle(document.documentElement).getPropertyValue(name).trim();
  }

  function theme() {
    var light = window.matchMedia && window.matchMedia("(prefers-color-scheme: light)").matches;
    var base = {
      background: css("--term-bg"),
      foreground: css("--term-fg"),
      cursor: css("--signal"),
      cursorAccent: css("--term-bg"),
      selectionBackground: light ? "rgba(154,93,13,0.25)" : "rgba(224,164,79,0.3)",
    };
    var palette = light
      ? ["#23201a", "#a63232", "#1c6f56", "#7d5800", "#2f5d8a", "#7a3f8a", "#1f6f78", "#3a352c",
         "#857e6e", "#c0392b", "#228b68", "#9a5d0d", "#3a74ad", "#9450a8", "#2a8a95", "#23201a"]
      : ["#10161d", "#e06c6c", "#57b894", "#e0a44f", "#6ea8dc", "#c38fd9", "#5fc1c9", "#d5dee7",
         "#5a6b79", "#f08a8a", "#78d1ae", "#f0c070", "#93c1ea", "#d7aee8", "#86d8de", "#ffffff"];
    var names = ["black", "red", "green", "yellow", "blue", "magenta", "cyan", "white"];
    names.forEach(function (n, i) {
      base[n] = palette[i];
      base["bright" + n.charAt(0).toUpperCase() + n.slice(1)] = palette[i + 8];
    });
    return base;
  }

  function newTerminal() {
    els.host.innerHTML = "";
    var term = new window.Terminal({
      fontFamily: css("--font") || "monospace",
      fontSize: 13,
      lineHeight: 1.15,
      cursorBlink: true,
      convertEol: false,
      scrollback: 10000,
      theme: theme(),
    });
    var fit = new window.FitAddon.FitAddon();
    term.loadAddon(fit);
    term.open(els.host);
    try { fit.fit(); } catch (e) { /* hidden host */ }
    return { term: term, fit: fit };
  }

  // ------------------------------------------------------------- viewport

  // --app-vh is the visible height: visualViewport.height, which an on-screen
  // keyboard shrinks and 100dvh does not. A full-screen dialog sizes itself
  // off it, and so does the thread page, whose composer has to stay above the
  // keyboard. Every change also re-fits the terminal in an open run.
  var viewport = window.visualViewport;

  function measure() {
    if (!viewport) return;
    document.documentElement.style.setProperty("--app-vh", viewport.height + "px");
    if (session && session.onResize) session.onResize();
  }

  if (viewport) {
    viewport.addEventListener("resize", measure);
    viewport.addEventListener("scroll", measure);
    measure();
  }

  // ------------------------------------------------------------------ seam

  // window.taskUI is the whole of what the voice module may do: paste a
  // string, read whether there is a run to paste into, put a prompt or a
  // reply to Claude, and read where a prompt from this page goes. The socket
  // and the session stay in this closure, so nothing outside can stream into
  // a run - dictation reaches the process through paste and a button press or
  // not at all. ask and place are added by the header prompt below.
  //
  // #run-dialog fires a run-buttons event whenever the foot is redrawn, so a
  // module reads the gate below without reading the session.
  window.taskUI = {
    paste: function (text) {
      if (!text || !session || !session.ws || session.ws.readyState !== 1) return false;
      session.ws.send(JSON.stringify({ type: "input", message: text }));
      return true;
    },
    attached: function () {
      return !!(session && session.ws && session.ws.readyState === 1 && session.run && session.run.can_run);
    },
    toast: toast,
    // mount draws the editors and the mention layers of a part of the page
    // that arrived after load, and unmount drops the ones about to go.
    mount: function (root) {
      mountEditors(root);
      mentionFields(root);
      composeForms(root);
    },
    unmount: function (root) {
      destroyEditors(root);
    },
    // read marks the chat the page now shows as read.
    read: function () {
      chatRead();
    },
    confirm: confirm,
  };

  // --------------------------------------------------------------- dialog

  function setState(state, text) {
    els.state.innerHTML = "";
    if (!state) return;
    var badge = document.createElement("span");
    var cls = { running: "signal", ok: "ok", failed: "bad", killed: "bad", error: "bad", busy: "signal", stopped: "" }[state];
    badge.className = "badge" + (cls ? " " + cls : "");
    badge.textContent = text || state;
    els.state.appendChild(badge);
  }

  function notice(text, tone) {
    els.notice.textContent = text || "";
    els.notice.className = "run-notice" + (text ? " show" : "") + (tone ? " " + tone : "");
  }

  function elapsedText(ms) {
    var s = Math.floor(ms / 1000);
    var m = Math.floor(s / 60);
    return (m > 0 ? m + "m" : "") + String(s % 60).padStart(m > 0 ? 2 : 1, "0") + "s";
  }

  function startClock(since) {
    stopClock();
    var start = since || Date.now();
    var tick = function () { els.elapsed.textContent = elapsedText(Date.now() - start); };
    tick();
    session.timer = setInterval(tick, 1000);
  }

  function stopClock() {
    if (session && session.timer) {
      clearInterval(session.timer);
      session.timer = null;
    }
  }

  function buttons(opts) {
    els.attach.hidden = !opts.attach;
    els.force.hidden = !opts.force;
    els.again.hidden = !opts.again;
    els.stop.hidden = !opts.stop;
    els.kill.hidden = !opts.kill;
    els.pause.hidden = !opts.pause;
    els.restart.hidden = !opts.restart;
    els.take.hidden = !opts.take;
  }

  // taking shows whether the window holds input on a run of a job that
  // takes none: its keystrokes reach the process while it does.
  function taking(s, on, who) {
    s.taking = on;
    dialog.classList.toggle("taking-input", on);
    els.take.textContent = on ? "Release input" : "Take input";
    els.take.setAttribute("aria-pressed", on ? "true" : "false");
    els.input.hidden = !on && !who;
    els.input.textContent = on ? "Input on" : "Input: " + who;
    if (on) s.term.focus();
  }

  // teardown closes the window: the socket and the terminal go, the run
  // does not. A page that showed a run that changed is refreshed.
  function teardown() {
    if (!session) return;
    stopClock();
    if (session.stop) session.stop();
    els.rec.hidden = true;
    els.input.hidden = true;
    dialog.classList.remove("replaying", "taking-input");
    if (session.ws && session.ws.readyState <= 1) session.ws.close();
    if (session.term) session.term.dispose();
    if (session.onResize) window.removeEventListener("resize", session.onResize);
    var changed = session.changed;
    termTitle("");
    session = null;
    if (/^#run=/.test(location.hash)) history.replaceState(null, "", location.pathname + location.search);
    // A page that follows its topic drew the change already.
    if (changed && !follows) window.location.reload();
  }

  // termTitle shows the title the run's terminal set, under the job's
  // name in the window and in the browser tab while the window is open;
  // "" clears it and gives the tab its own title back.
  var pageTitle = document.title;
  function termTitle(title) {
    if (!els.subtitle) return;
    els.subtitle.textContent = title || "";
    els.subtitle.title = title || "";
    els.subtitle.hidden = !title;
    document.title = title ? title + " · " + pageTitle : pageTitle;
  }

  function open(kind, title, who) {
    if (session) teardown();
    els.kind.textContent = kind;
    els.title.textContent = title;
    termTitle("");
    els.who.textContent = who || "";
    els.elapsed.textContent = "";
    els.hint.textContent = "";
    setState(null);
    notice("");
    buttons({});
    els.reason.hidden = true;
    els.reasonText.value = "";
    pageLink("");
    chainNav(null);
    reportLink("");
    els.rec.hidden = true;
    els.replay.hidden = true;
    if (!dialog.open) dialog.showModal();
    session = newTerminal();
    measure();
    session.term.focus();
    return session;
  }

  // reportLink shows Report in the foot when the window's run has a
  // report page: a finished prompt's answer, or a run's summary.
  function reportLink(href) {
    if (!els.report) return;
    els.report.hidden = !href;
    els.report.href = href || "#";
  }

  // reportOnEnd looks again for the report of a prompt's run that ended
  // in the window: Claude's answer lands just after its run ends.
  function reportOnEnd(s) {
    if (!s.run || !s.run.id) return;
    var tries = 0;
    var look = function () {
      if (session !== s) return;
      api("GET", "/api/runs/" + encodeURIComponent(s.run.id)).then(function (res) {
        if (session !== s || res.status !== 200) return;
        if (res.data.report) reportLink(res.data.report);
        else if (++tries < 3) setTimeout(look, 1500 * tries);
      });
    };
    setTimeout(look, 800);
  }

  // pageLink points Open run page at the run of the window, and hides it
  // while the window has no run yet.
  function pageLink(id) {
    if (!els.page) return;
    els.page.hidden = !id;
    els.page.href = mount() + "/runs/" + encodeURIComponent(id || "");
  }

  // ------------------------------------------------------------------ runs

  // start runs a job: the dialog opens first so the terminal size is known,
  // then the run is started and attached to.
  function start(spec) {
    var s = open("Run", spec.title, "");
    s.spec = spec;
    setState("running", "starting");
    var body = { folder: spec.folder, job: spec.job, force: !!spec.force, reason: spec.reason || "", cols: s.term.cols, rows: s.term.rows };
    // A job of a directory inside the folder names it; arguments go as
    // the list a run row keeps, or the line typed.
    if (spec.dir) body.dir = spec.dir;
    if (spec.args && spec.args.length) body.args = spec.args;
    if (spec.interactive) body.interactive = true;
    // Run and summarize: Claude summarises the run on its page when it
    // ends.
    if (spec.summarize) body.summarize = true;
    api("POST", "/api/runs", body).then(function (res) {
      if (session !== s) return;
      if (res.status === 201) {
        s.changed = true;
        connect(s, res.data);
        return;
      }
      if (res.data.out_of_hours) {
        // The job's hours do not allow a run now. Force needs a reason,
        // which the run keeps: the log entry of why.
        s.outOfHours = true;
        setState("busy", "out of hours");
        notice("Out of hours: " + spec.title + " runs " + (res.data.hours || "never").replace(/\n/g, ", ") + ". To run it anyway, give a reason and press Run force.", "signal");
        els.hint.textContent = "task-ui saves the reason with the run, and everyone can see it.";
        els.reason.hidden = false;
        els.reasonText.focus();
        buttons({ force: true });
        return;
      }
      if (res.status === 409 && res.data.run) {
        s.run = res.data.run;
        setState("busy", "already running");
        notice("Already running, started by " + (res.data.run.user_name || "someone") + ". Attach to follow it, or press Run force to kill it and start over.", "signal");
        buttons({ attach: true, force: true });
        return;
      }
      setState("error");
      notice(res.data.error || ("HTTP " + res.status), "bad");
    }).catch(function (err) {
      if (session !== s) return;
      setState("error");
      notice(err.message, "bad");
    });
  }

  // attach opens a window on a run: live over the socket, finished from
  // the recording.
  // attach opens the window on a run; opened on a run of a chain whose
  // newer runs have started, it goes to the newest, the chain's end.
  function attach(id, stay) {
    var s = open("Run", "", "");
    s.id = id;
    pageLink(id);
    history.replaceState(null, "", location.pathname + location.search + "#run=" + id);
    setState("running", "loading");
    api("GET", "/api/runs/" + encodeURIComponent(id)).then(function (res) {
      if (session !== s) return;
      if (res.status !== 200) {
        setState("error");
        notice(res.data.error || ("HTTP " + res.status), "bad");
        return;
      }
      var run = res.data;
      els.title.textContent = runTitle(run);
      els.who.textContent = run.user_name || "";
      termTitle(run.title);
      s.spec = { folder: run.folder, dir: run.dir || "", job: run.job, args: runArgs(run), title: runTitle(run) };
      s.chain = run.chain || null;
      if (!stay && s.chain && s.chain.last && s.chain.last !== run.id) {
        attach(s.chain.last, true);
        return;
      }
      chainNav(s.chain);
      reportLink(run.report);
      // A finished run stays live in memory for a while, for the windows
      // on it; opened afterwards it is history and shows as a recording.
      if (run.live && !ended(run.state)) {
        connect(s, run);
      } else {
        playback(s, run);
      }
    });
  }

  // ended reports whether a run's state is one it ended in: neither
  // queued, waiting for the run of its job before it, nor running.
  function ended(state) {
    return !!state && state !== "queued" && state !== "running";
  }

  // runTitle names a run as its window does: folder, the directory
  // inside it when the job is one of that directory's, and the job; a
  // job of the root, internal, by its name alone, as Run.Name does.
  function runTitle(run) {
    return run.folder === "internal" && !run.dir ? run.job : runPlace(run) + " / " + run.job;
  }

  // runPlace is the folder a run names: folder/dir, a directory of the
  // root without the internal/, as Run.Place does.
  function runPlace(run) {
    if (run.folder === "internal" && run.dir) return run.dir;
    return run.folder + (run.dir ? "/" + run.dir : "");
  }

  // runArgs reads the arguments a run row keeps, a JSON list.
  function runArgs(run) {
    try { return JSON.parse(run.args || "[]"); } catch (e) { return []; }
  }

  // connect attaches the terminal to a live run over the socket.
  function connect(s, run) {
    s.run = run;
    pageLink(run.id);
    els.title.textContent = runTitle(run);
    els.who.textContent = run.user_name || "";
    var term = s.term;
    var proto = location.protocol === "https:" ? "wss:" : "ws:";
    var ws = new WebSocket(proto + "//" + location.host + "/api/runs/" + encodeURIComponent(run.id) + "/attach");
    ws.binaryType = "arraybuffer";
    s.ws = ws;
    // A window that sees its run end follows the chain of the run on.
    s.follow = true;
    setState("running", "attaching");
    buttons({ stop: run.can_run, kill: run.can_run, take: run.can_input });
    taking(s, false, run.input_by || "");
    els.hint.textContent = run.can_run ? "" : "You're watching. You don't have permission to type into this run or end it.";

    term.onData(function (data) {
      if (ws.readyState === 1) ws.send(JSON.stringify({ type: "input", message: data }));
    });
    s.onResize = function () {
      try { s.fit.fit(); } catch (e) { return; }
      if (ws.readyState === 1) ws.send(JSON.stringify({ type: "resize", cols: term.cols, rows: term.rows }));
    };
    window.addEventListener("resize", s.onResize);

    ws.onopen = function () {
      setState("running");
      startClock(run.started_at ? Date.parse(run.started_at) : Date.now());
      if (run.can_run) ws.send(JSON.stringify({ type: "resize", cols: term.cols, rows: term.rows }));
    };
    ws.onmessage = function (event) {
      if (typeof event.data !== "string") {
        term.write(new Uint8Array(event.data));
        return;
      }
      var msg;
      try { msg = JSON.parse(event.data); } catch (e) { return; }
      if (msg.type === "status") {
        finish(s, msg);
        if (s.run && s.run.job === "@claude-prompt") reportOnEnd(s);
      }
      if (msg.type === "chain") onChain(s, msg.chain);
      if (msg.type === "title") termTitle(msg.title);
      if (msg.type === "input") {
        taking(s, msg.state === "on", "");
        if (msg.message) notice(msg.message, "bad");
      }
    };
    ws.onclose = function () {
      if (session !== s || s.finished) return;
      s.finished = true;
      stopClock();
      if (s.taking) taking(s, false, "");
      setState("error", "detached");
      notice("The connection closed, but the run continues. Attach again to follow it.", "bad");
      buttons({ attach: true, again: run.can_run });
    };
  }

  // finish shows how a run ended.
  function finish(s, msg) {
    s.finished = true;
    if (s.taking) taking(s, false, "");
    s.changed = true;
    stopClock();
    s.term.write("\x1b[?25l");
    if (msg.state === "error") {
      setState("error");
      notice(msg.message, "bad");
      buttons({});
      return;
    }
    setState(msg.state, msg.state === "ok" ? "ok" : msg.state + (msg.exit_code ? " " + msg.exit_code : ""));
    if (msg.state === "killed") notice("Killed from another window, by Run force, or by the server.", "bad");
    else if (msg.state === "failed") notice(msg.message || ("The job exited with status " + msg.exit_code + "."), "bad");
    else if (msg.state === "stopped") notice("Stopped.", "");
    else notice("");
    els.hint.textContent = endHint(s);
    // A run that ended well is run again; one that did not is forced,
    // which also gets past what refused it.
    var can = s.run && s.run.can_run;
    buttons({ again: can && msg.state === "ok", force: can && msg.state !== "ok" });
  }

  // endHint says how a run that ended goes on: Finished once its chain
  // is complete, or with none; the run to come while it is not.
  function endHint(s) {
    var c = s.chain;
    if (c && !c.complete) {
      return c.kind === "summary" && c.position === 1
        ? "The run ended. Claude's summary of it streams in this window next."
        : "The run ended. The next run of the chain opens in this window when it starts.";
    }
    if (c && c.kind === "summary") return "Finished. The summary stays on the run's page, under the output.";
    return "Finished. You can find the run and its recording in the history.";
  }

  // chainNav draws the paginator of a run's chain in the window's foot:
  // Previous, Run 2/N, and Next, disabled while the next run is yet to
  // start and gone at the end of a complete chain. A run of no chain
  // has none.
  function chainNav(c) {
    if (!els.chain) return;
    els.chain.hidden = !c;
    if (!c) return;
    els.pos.textContent = "Run " + c.position + "/" + (c.total ? c.total : "…");
    els.prev.disabled = !c.prev;
    els.next.hidden = c.complete && !c.next;
    els.next.disabled = !c.next;
  }

  // onChain takes the chain the server says the run stands in: the
  // paginator follows it, and a window that follows its run moves on
  // to the next run once that started.
  function onChain(s, c) {
    if (session !== s || !c) return;
    s.chain = c;
    chainNav(c);
    if (!s.finished) return;
    els.hint.textContent = endHint(s);
    if (s.follow && c.next) goChain(c.next);
  }

  // followChain waits, over the run's socket, for the next run of the
  // chain of a run that ended.
  function followChain(s, run) {
    var proto = location.protocol === "https:" ? "wss:" : "ws:";
    var ws = new WebSocket(proto + "//" + location.host + "/api/runs/" + encodeURIComponent(run.id) + "/attach");
    s.ws = ws;
    s.follow = true;
    ws.onmessage = function (event) {
      if (typeof event.data !== "string") return;
      var msg;
      try { msg = JSON.parse(event.data); } catch (e) { return; }
      if (msg.type === "chain") onChain(s, msg.chain);
    };
  }

  // goChain moves the window to another run of its chain; the page
  // refreshes for a change once the window closes, as for the first.
  function goChain(id) {
    var changed = session && session.changed;
    if (session) session.changed = false;
    attach(id, true);
    if (session) session.changed = !!changed;
  }

  // playback writes the recording of a finished run into the terminal.
  function playback(s, run) {
    s.run = run;
    pageLink(run.id);
    els.kind.textContent = "History";
    els.hint.textContent = "Recorded " + (run.started_at ? new Date(run.started_at).toLocaleString() : "") + ".";
    buttons({ again: run.can_run });
    fetch("/api/runs/" + encodeURIComponent(run.id) + "/cast", { credentials: "same-origin" })
      .then(function (res) {
        if (!res.ok) throw new Error(res.status === 404 ? "no recording" : res.status === 410 ? "the recording expired under the Data retention settings" : "HTTP " + res.status);
        return res.text();
      })
      .then(function (text) {
        if (session !== s) return;
        var lines = text.split("\n").filter(Boolean);
        var out = [];
        for (var i = 1; i < lines.length; i++) {
          try {
            var ev = JSON.parse(lines[i]);
            if (ev[1] === "o") out.push(ev[2]);
          } catch (e) { /* torn last line */ }
        }
        s.term.write(out.join("") + "\x1b[?25l");
        finish(s, { state: run.state, exit_code: run.exit_code, message: run.status && run.status.message });
        s.changed = false;
        els.replay.hidden = false;
        // A chain that waits for the run after this one moves the window
        // on to it once it starts.
        if (s.chain && !s.chain.complete && !s.chain.next) followChain(s, run);
      })
      .catch(function (err) {
        if (session !== s) return;
        setState(run.state);
        notice("Couldn't load the recording: " + err.message, "bad");
      });
  }

  // replay plays the recording of a finished run into the window at
  // the pace it printed, idle gaps and all. It asks the server for the
  // recording and nothing else: no run, no socket, nothing in the
  // recents, and what is typed into the terminal goes nowhere. The
  // recording streams in, so a long one starts playing at once.
  function replay(id, title, who) {
    var s = open("Recording", title, who);
    s.replaying = true;
    dialog.classList.add("replaying");
    var term = s.term;
    term.options.disableStdin = true;
    term.options.cursorBlink = false;
    els.rec.hidden = false;
    pageLink(id);
    els.hint.textContent = "A recording, played as the run printed it. Nothing runs, and what you type goes nowhere.";
    buttons({ pause: true, restart: true });
    els.pause.textContent = "Pause";

    var size = null, events = [], at = 0, done = false, timer = null;
    var base = 0, pausedAt = 0, total = 0;
    var ctrl = window.AbortController ? new AbortController() : null;
    var clock = function () { return base ? (pausedAt || performance.now()) - base : 0; };
    var show = function () {
      var now = Math.min(clock(), done ? total : Infinity);
      els.elapsed.textContent = elapsedText(now) + (done ? " / " + elapsedText(total) : "");
    };
    var resize = function (cols, rows) {
      if (cols > 0 && rows > 0) term.write("", function () { term.resize(cols, rows); });
    };
    var step = function () {
      timer = null;
      if (session !== s || pausedAt || !base) return;
      var now = clock(), out = "";
      while (at < events.length && events[at][0] * 1000 <= now) {
        var ev = events[at++];
        if (ev[1] === "o") {
          out += ev[2];
        } else if (ev[1] === "r") {
          var wh = String(ev[2]).split("x");
          term.write(out);
          out = "";
          resize(parseInt(wh[0], 10), parseInt(wh[1], 10));
        }
      }
      if (out) term.write(out);
      if (at < events.length) {
        timer = setTimeout(step, events[at][0] * 1000 - now);
      } else if (done) {
        term.write("\x1b[?25l");
        pausedAt = base + total;
        show();
        notice("End of the recording.");
        buttons({ restart: true });
      }
    };
    var line = function (text) {
      if (!text) return;
      var v;
      try { v = JSON.parse(text); } catch (e) { return; /* torn last line */ }
      if (!size) {
        size = v;
        resize(v.width, v.height);
        base = performance.now();
        return;
      }
      if (Array.isArray(v) && typeof v[0] === "number") {
        events.push(v);
        total = Math.max(total, v[0] * 1000);
      }
    };
    s.stop = function () {
      if (timer) clearTimeout(timer);
      timer = null;
      if (ctrl) ctrl.abort();
    };
    s.pause = function () {
      if (done && at >= events.length) return;
      if (pausedAt) {
        base += performance.now() - pausedAt;
        pausedAt = 0;
        els.pause.textContent = "Pause";
        step();
      } else {
        pausedAt = performance.now();
        if (timer) clearTimeout(timer);
        timer = null;
        els.pause.textContent = "Resume";
      }
      show();
    };
    s.restart = function () {
      if (timer) clearTimeout(timer);
      timer = null;
      term.reset();
      term.options.disableStdin = true;
      if (size) resize(size.width, size.height);
      at = 0;
      pausedAt = 0;
      base = performance.now();
      notice("");
      buttons({ pause: true, restart: true });
      els.pause.textContent = "Pause";
      step();
    };
    s.timer = setInterval(show, 250);

    var buf = "";
    var feed = function (chunk, last) {
      var lines = (buf + chunk).split("\n");
      buf = last ? "" : lines.pop();
      lines.forEach(line);
      if (last) done = true;
      if (!timer) step();
      show();
    };
    fetch("/api/runs/" + encodeURIComponent(id) + "/cast", { credentials: "same-origin", signal: ctrl ? ctrl.signal : undefined })
      .then(function (res) {
        if (!res.ok) throw new Error(res.status === 404 ? "no recording" : res.status === 410 ? "the recording expired under the Data retention settings" : "HTTP " + res.status);
        if (!res.body || !res.body.getReader || !window.TextDecoder) return res.text().then(function (text) { feed(text, true); });
        var reader = res.body.getReader(), dec = new TextDecoder();
        var pump = function () {
          return reader.read().then(function (r) {
            if (session !== s) return reader.cancel();
            if (r.done) return feed(dec.decode(), true);
            feed(dec.decode(r.value, { stream: true }), false);
            return pump();
          });
        };
        return pump();
      })
      .catch(function (err) {
        if (session !== s) return;
        setState("error");
        notice("Couldn't load the recording: " + err.message, "bad");
        buttons({});
      });
  }

  function endRun(id, how) {
    return api("POST", "/api/runs/" + encodeURIComponent(id) + "/" + how).then(function (res) {
      if (res.status >= 300) fail(null, res);
      else if (!session && !follows && !document.querySelector("[data-thread-pane]")) window.location.reload();
    });
  }

  function endThread(id, how) {
    return api("POST", "/api/threads/" + encodeURIComponent(id) + "/" + how).then(function (res) {
      if (res.status >= 300) fail(null, res);
      else window.location.reload();
    });
  }

  if (dialog) {
    dialog.addEventListener("close", teardown);
    els.close.addEventListener("click", function () { dialog.close(); });
    els.stop.addEventListener("click", function () {
      if (session && session.ws && session.ws.readyState === 1) {
        session.ws.send(JSON.stringify({ type: "stop" }));
        els.stop.hidden = true;
      }
    });
    els.kill.addEventListener("click", function () {
      if (session && session.ws && session.ws.readyState === 1) {
        session.ws.send(JSON.stringify({ type: "kill" }));
        els.kill.hidden = true;
      }
    });
    els.take.addEventListener("click", function () {
      if (session && session.ws && session.ws.readyState === 1) {
        session.ws.send(JSON.stringify({ type: session.taking ? "release" : "take" }));
      }
    });
    els.attach.addEventListener("click", function () {
      var run = session && session.run;
      if (run) attach(run.id);
    });
    els.force.addEventListener("click", function () {
      var spec = session && session.spec;
      if (!spec) return;
      var reason = els.reasonText.value.trim();
      if (session.outOfHours && !reason) {
        notice("Enter a reason to run outside its hours.", "bad");
        els.reasonText.focus();
        return;
      }
      start(Object.assign({}, spec, { force: true, reason: reason }));
    });
    els.replay.addEventListener("click", function () {
      var run = session && session.run;
      if (run) replay(run.id, runTitle(run), run.user_name || "");
    });
    els.pause.addEventListener("click", function () { if (session && session.pause) session.pause(); });
    // The terminal keeps Esc for the job; a replay has none, so Esc
    // closes its window.
    dialog.addEventListener("keydown", function (event) {
      if (event.key === "Escape" && session && session.replaying) dialog.close();
    }, true);
    els.restart.addEventListener("click", function () { if (session && session.restart) session.restart(); });
    if (els.chain) {
      els.prev.addEventListener("click", function () {
        if (session && session.chain && session.chain.prev) goChain(session.chain.prev);
      });
      els.next.addEventListener("click", function () {
        if (session && session.chain && session.chain.next) goChain(session.chain.next);
      });
    }
    els.again.addEventListener("click", function () {
      var spec = session && session.spec;
      if (spec) start(Object.assign({}, spec, { force: false }));
    });
  }

  // --------------------------------------------------------------- confirm

  var confirmDialog = document.getElementById("confirm-dialog");
  var confirmResolve = null;

  // confirm asks in a dialog of our own, and resolves to the answer. A
  // phrase asks the reader to type it, for a change nothing undoes and no
  // window's Cancel brings back: OK stays off until the words match.
  var confirmPhraseField = document.getElementById("confirm-phrase-field");
  var confirmPhraseInput = document.getElementById("confirm-phrase");

  function confirm(text, okLabel, phrase) {
    if (!confirmDialog || typeof confirmDialog.showModal !== "function") {
      if (phrase) return Promise.resolve(window.prompt(text + " Type " + phrase + " to go ahead") === phrase);
      return Promise.resolve(window.confirm(text));
    }
    document.getElementById("confirm-text").textContent = text;
    var ok = document.getElementById("confirm-ok");
    ok.textContent = okLabel || "Delete";
    ok.disabled = false;
    if (confirmPhraseField) {
      confirmPhraseField.hidden = !phrase;
      if (phrase) {
        document.getElementById("confirm-phrase-text").textContent = phrase;
        confirmPhraseInput.value = "";
        ok.disabled = true;
        confirmPhraseInput.dataset.phrase = phrase;
      }
    } else if (phrase) {
      // A phrase with no field to type it in is no confirmation: OK stays
      // off, and the window can only be cancelled.
      ok.disabled = true;
    }
    confirmDialog.showModal();
    if (phrase && confirmPhraseInput) confirmPhraseInput.focus();
    return new Promise(function (resolve) { confirmResolve = resolve; });
  }

  if (confirmDialog) {
    document.getElementById("confirm-cancel").addEventListener("click", function () { confirmDialog.close(); });
    document.getElementById("confirm-ok").addEventListener("click", function () {
      if (document.getElementById("confirm-ok").disabled) return;
      var resolve = confirmResolve;
      confirmResolve = null;
      confirmDialog.close();
      if (resolve) resolve(true);
    });
    if (confirmPhraseInput) {
      confirmPhraseInput.addEventListener("input", function () {
        var phrase = confirmPhraseInput.dataset.phrase || "";
        document.getElementById("confirm-ok").disabled = confirmPhraseInput.value.trim() !== phrase;
      });
      // Enter in the field is the button, once the words match.
      confirmPhraseInput.addEventListener("keydown", function (event) {
        if (event.key !== "Enter") return;
        event.preventDefault();
        if (!document.getElementById("confirm-ok").disabled) document.getElementById("confirm-ok").click();
      });
    }
    confirmDialog.addEventListener("close", function () {
      var resolve = confirmResolve;
      confirmResolve = null;
      if (resolve) resolve(false);
    });
  }

  // ----------------------------------------------------------- file dialog

  // filePrompt asks for a name, a file, or a commit message for a file action.
  var fileDialog = document.getElementById("file-dialog");
  var fileDialogResolve = null;
  var fileDialogCurrent = null;

  function filePrompt(options) {
    if (!fileDialog || typeof fileDialog.showModal !== "function") return Promise.resolve(null);
    options = options || {};
    var title = document.getElementById("file-dialog-title");
    var ok = document.getElementById("file-dialog-ok");
    var nameField = document.getElementById("file-dialog-name-field");
    var name = document.getElementById("file-dialog-name");
    var fileField = document.getElementById("file-dialog-file-field");
    var file = document.getElementById("file-dialog-file");
    var messageField = document.getElementById("file-dialog-message-field");
    var message = document.getElementById("file-dialog-message");
    var error = document.getElementById("file-dialog-error");
    title.textContent = options.title || "File";
    ok.textContent = options.ok || "Save";
    ok.className = "btn " + (options.danger ? "btn-danger" : "btn-primary");
    nameField.hidden = !options.name;
    name.value = "";
    if (options.placeholder) name.placeholder = options.placeholder;
    else name.removeAttribute("placeholder");
    fileField.hidden = !options.file;
    file.value = "";
    file.multiple = !!options.multiple;
    messageField.hidden = !options.message;
    message.value = options.messageValue || "";
    message.placeholder = options.messagePlaceholder || "";
    error.hidden = true;
    error.textContent = "";
    fileDialogCurrent = options;
    fileDialog.showModal();
    if (options.file) file.focus();
    else if (options.name) name.focus();
    else message.focus();
    return new Promise(function (resolve) { fileDialogResolve = resolve; });
  }

  if (fileDialog) {
    var fileDialogForm = document.getElementById("file-dialog-form");
    var fileDialogError = function (text) {
      var box = document.getElementById("file-dialog-error");
      box.textContent = text;
      box.hidden = false;
    };
    fileDialogForm.addEventListener("submit", function (event) {
      event.preventDefault();
      if (!fileDialogCurrent) return;
      var name = document.getElementById("file-dialog-name");
      var file = document.getElementById("file-dialog-file");
      var message = document.getElementById("file-dialog-message");
      var files = Array.prototype.slice.call(file.files || []);
      if (fileDialogCurrent.name && !name.value.trim()) {
        fileDialogError("Write a name.");
        name.focus();
        return;
      }
      if (fileDialogCurrent.file && files.length === 0) {
        fileDialogError("Pick a file to upload.");
        file.focus();
        return;
      }
      if (fileDialogCurrent.message && !message.value.trim()) {
        fileDialogError("Write a commit message.");
        message.focus();
        return;
      }
      var resolve = fileDialogResolve;
      fileDialogResolve = null;
      fileDialogCurrent = null;
      fileDialog.close();
      if (resolve) resolve({ name: name.value.trim(), message: message.value.trim(), files: files });
    });
    document.getElementById("file-dialog-cancel").addEventListener("click", function () { fileDialog.close(); });
    fileDialog.addEventListener("close", function () {
      var resolve = fileDialogResolve;
      fileDialogResolve = null;
      fileDialogCurrent = null;
      if (resolve) resolve(null);
    });
  }

  // ----------------------------------------------------------------- forms

  // argsOf is the args a job's field sends: the line as typed, which
  // the API splits as a shell splits words, or for a job of a host,
  // @host:<host>, the line whole, the command ssh runs; null for none.
  function argsOf(line, job) {
    line = line.trim();
    if (!line) return null;
    return job.indexOf("@host:") === 0 ? [line] : line;
  }

  // serialize reads a form into the JSON the API takes. data-type says
  // what a field is: a list splits on commas, a bool parses, an int too,
  // and args go as argsOf has them for the form's job.
  function serialize(form) {
    var body = {}, joined = {};
    Array.prototype.forEach.call(form.elements, function (el) {
      if (!el.name || el.disabled) return;
      // A group of radios is the value of the checked one.
      if (el.type === "radio" && !el.checked) return;
      // A joined set is the checked values of the boxes that share a
      // name, as one comma separated value: a setting of a "map.key" form.
      if (el.dataset.type === "joined") {
        joined[el.name] = joined[el.name] || [];
        if (el.checked) joined[el.name].push(el.value);
        return;
      }
      // A set is the same as a list, empty when none is checked; under a
      // "map.key" name it is that key's list, left out while empty, so a
      // job without its own inherits the folder's.
      if (el.dataset.type === "set") {
        var at = el.name.indexOf(".");
        if (at > 0) {
          if (!el.checked) return;
          var group = el.name.slice(0, at), item = el.name.slice(at + 1);
          body[group] = body[group] || {};
          body[group][item] = body[group][item] || [];
          body[group][item].push(el.value);
          return;
        }
        body[el.name] = body[el.name] || [];
        if (el.checked) body[el.name].push(el.value);
        return;
      }
      var value = el.type === "checkbox" ? el.checked : el.value;
      switch (el.dataset.type) {
        case "list":
          value = value.split(",").map(function (s) { return s.trim(); }).filter(Boolean);
          break;
        case "bool":
          value = value === "true" || value === "1" || value === "on";
          break;
        case "toggle":
          value = el.checked ? "1" : "0";
          break;
        case "int":
          value = parseInt(value, 10) || 0;
          break;
        case "args":
          value = argsOf(value, form.elements.job ? form.elements.job.value : "");
          if (value === null) return;
          break;
      }
      // "map.key" fields build an object; empty entries are left out, so
      // a job without an override inherits the folder's.
      var dot = el.name.indexOf(".");
      if (dot > 0) {
        var map = el.name.slice(0, dot), key = el.name.slice(dot + 1);
        if (value === "" || (Array.isArray(value) && !value.length)) return;
        body[map] = body[map] || {};
        body[map][key] = value;
        return;
      }
      body[el.name] = value;
    });
    Object.keys(joined).forEach(function (name) {
      var dot = name.indexOf("."), value = joined[name].join(", ");
      if (dot < 0) { body[name] = value; return; }
      if (!value) return;
      var map = name.slice(0, dot);
      body[map] = body[map] || {};
      body[map][name.slice(dot + 1)] = value;
    });
    return body;
  }

  // A user's folders: All folders turns the boxes off, so the form sends
  // none and the user sees everything; Custom turns them on.
  document.addEventListener("change", function (event) {
    var radio = event.target.closest("[data-folder-pick] input[name=scope]");
    if (!radio) return;
    var custom = radio.value === "custom" && radio.checked;
    radio.closest("[data-folder-pick]").querySelectorAll("input[name=folders]").forEach(function (box) { box.disabled = !custom; });
  });

  // A project's Workspace select moves it: picking another workspace
  // makes the save ask first, naming the new ID and the rows that stay
  // behind under the old one.
  document.addEventListener("change", function (event) {
    var pick = event.target.closest("select[data-move]");
    if (!pick) return;
    var form = pick.form, id = pick.dataset.move;
    if (pick.value === pick.dataset.moveFrom) {
      delete form.dataset.confirm;
      delete form.dataset.confirmOk;
      form.dataset.next = "reload";
      return;
    }
    var last = id.slice(id.lastIndexOf("/") + 1);
    var to = pick.value === "internal" ? last : pick.value + "/" + last;
    var left = pick.dataset.moveLeft;
    form.dataset.confirm = "Move " + id + " to " + to + "? The checkout, the project and the users' folder access move with it; earlier runs stay under " + id + ". " +
      (left ? "These still point to " + id + " and won't move: " + left + "." : "Nothing else points to " + id + ".");
    form.dataset.confirmOk = "Move";
    form.dataset.next = workspaceHref(pick.value, "/settings?notice=" + encodeURIComponent("Workspace moved"));
  });

  // The algorithm of a new key carries its size: the bits field takes
  // the chosen option's, 0 for ed25519.
  document.addEventListener("change", function (event) {
    var pick = event.target.closest("select[data-key-algo]");
    if (pick) pick.form.elements.bits.value = pick.selectedOptions[0].dataset.bits || "0";
  });

  // The parent environment's choice shows at once which variables a run
  // would get under it, before the save: every one under all.
  document.addEventListener("change", function (event) {
    var radio = event.target.closest("form[data-parent-env] input[name=parent_env]");
    if (!radio) return;
    var section = radio.closest("section");
    section.querySelectorAll("tr[data-env-none]").forEach(function (row) {
      var on = radio.value === "all" || row.getAttribute("data-env-" + radio.value) === "true";
      var cell = row.querySelector("[data-env-forwarded]");
      cell.innerHTML = on ? '<span class="badge ok">yes</span>' : '<span class="badge">no</span>';
    });
  });

  // The "who gets it" element: each user's state follows the boxes,
  // their own (gets it), a checked role that is their effective role
  // (gets it as the role), neither (doesn't), or nothing checked at all,
  // which data-who-empty words: everyone gets it, or, with no sentence,
  // no run does and every user doesn't. The summary line counts them; a
  // compact element has none and says nothing per user while nothing is
  // checked.
  function whoState(field) {
    var roles = {}, any = false, users = field.querySelectorAll(".who-user"), getting = 0, without = [];
    var empty = field.dataset.whoEmpty || "", compact = field.classList.contains("compact");
    field.querySelectorAll(".who-roles input").forEach(function (box) {
      if (box.checked) { roles[box.value] = true; any = true; }
    });
    users.forEach(function (label) { if (label.querySelector("input").checked) any = true; });
    users.forEach(function (label) {
      var box = label.querySelector("input"), role = label.dataset.role, state, text;
      if (!any && !empty) { state = "who-none"; text = "doesn't"; }
      else if (!any) { state = "who-all"; text = compact ? "" : "gets it (everyone)"; }
      else if (box.checked) { state = "who-direct"; text = "gets it"; }
      else if (roles[role]) { state = "who-role"; text = "gets it as " + role; }
      else { state = "who-none"; text = "doesn't"; }
      label.classList.remove("who-all", "who-direct", "who-role", "who-none");
      label.classList.add(state);
      label.querySelector(".who-state").textContent = text;
      if (state === "who-none") without.push(box.value); else getting++;
    });
    var summary = field.querySelector(".who-summary");
    if (!summary) return;
    if (!any) summary.textContent = "None checked: " + (empty || "no run gets it") + ".";
    else summary.textContent = getting + " of " + users.length + (users.length === 1 ? " user gets" : " users get") + " it" +
      (without.length && without.length <= 5 ? "; not " + without.join(", ") : "") + ".";
  }
  function initWho() {
    document.querySelectorAll(".whofield").forEach(whoState);
  }
  document.addEventListener("change", function (event) {
    var field = event.target.closest(".whofield");
    if (field && event.target.matches("input[type=checkbox]")) whoState(field);
  });
  initWho();

  // ---------------------------------------------------------------- feedback

  // toast shows a line of feedback at the foot of the page, in the ok
  // colour or, with tone bad, the bad one; it hides by itself, a bad one
  // later, and a click hides it sooner. Several stack.
  var toasts = document.getElementById("toasts");
  var toastKey = "task-ui.toast";
  function toast(text, tone) {
    if (!toasts || !text) return;
    var item = document.createElement("div");
    item.className = "toast " + (tone || "ok");
    item.textContent = text;
    var hide = function () { if (item.parentNode) item.parentNode.removeChild(item); };
    item.addEventListener("click", hide);
    toasts.appendChild(item);
    setTimeout(hide, tone === "bad" ? 8000 : 4000);
  }

  // A toast kept for the page a reload brings shows once it loads.
  try {
    var kept = sessionStorage.getItem(toastKey);
    if (kept) {
      sessionStorage.removeItem(toastKey);
      toast(kept);
    }
  } catch (e) { /* no storage: no toast across the reload */ }

  // errorText is what a failed answer says, the output of a job after it.
  function errorText(res) {
    return (res.data.error || ("HTTP " + res.status)) + (res.data.output ? "\n\n" + res.data.output : "");
  }

  // fail reports a failed answer, or a message: in the form the element
  // sits in, over its fields, or else as a bad toast.
  function fail(el, res) {
    var text = typeof res === "string" ? res : errorText(res);
    var form = el && el.closest ? el.closest("form:not([method=dialog])") : null;
    if (form) formError(form, text);
    else toast(text.charAt(0).toUpperCase() + text.slice(1), "bad");
  }

  // fieldOf names the field an error is about, by the words it starts
  // with: the first pair whose words the error holds and whose field
  // the form has. Nothing when no pair fits.
  var fieldWords = [
    [/cron expression|\bexpression\b/, "expression"],
    [/folder name/, "id"],
    [/variable name|secret name|\bname\b/, "name"],
    [/\burl\b/, "url"],
    [/\bfolder\b/, "folder"],
    [/\bjob\b/, "job"],
    [/\bargs\b|\barguments\b/, "args"],
    [/passphrase/, "passphrase"],
    [/password/, "password"],
    [/backlog/, "backlog_length"],
  ];
  function fieldOf(form, text) {
    var head = text.toLowerCase().split("\n")[0];
    for (var i = 0; i < fieldWords.length; i++) {
      if (!fieldWords[i][0].test(head)) continue;
      var el = form.elements[fieldWords[i][1]];
      if (el && el.nodeType === 1) return el;
    }
    return null;
  }

  // formError writes an error over a form's fields, its first letter a
  // capital, and marks the field it names; empty text clears both.
  function formError(form, text) {
    var box = form.querySelector(".form-error");
    if (!box) {
      box = document.createElement("div");
      box.className = "form-error";
      box.setAttribute("role", "alert");
      form.insertBefore(box, form.firstChild);
    }
    text = text || "";
    box.textContent = text.charAt(0).toUpperCase() + text.slice(1);
    form.querySelectorAll("[aria-invalid]").forEach(unmark);
    var field = text && fieldOf(form, text);
    if (field) {
      field.setAttribute("aria-invalid", "true");
      var wrap = field.closest(".field");
      if (wrap) wrap.classList.add("invalid");
      field.addEventListener("input", function () { unmark(field); }, { once: true });
      field.addEventListener("change", function () { unmark(field); }, { once: true });
    }
  }

  function unmark(field) {
    field.removeAttribute("aria-invalid");
    var wrap = field.closest(".field");
    if (wrap) wrap.classList.remove("invalid");
  }

  // pastTense is the toast of a change that reloads the page, from what
  // the element that made it says: its data-notice, or by its method
  // and its confirm button, Deleted, Removed, Cleared, Disabled, Added
  // or Saved.
  function pastTense(el, method) {
    if (!el) return "Saved";
    if (el.dataset.notice) return el.dataset.notice;
    var ok = (el.dataset.confirmOk || "").split(" ")[0];
    var done = { Delete: "Deleted", Remove: "Removed", Clear: "Cleared", Disable: "Disabled" }[ok];
    if (done) return done;
    method = (method || el.dataset.method || "POST").toUpperCase();
    return { DELETE: "Deleted", POST: "Added" }[method] || "Saved";
  }

  // next goes where a change leads; a reload keeps the notice, from the
  // element that made the change, for a toast on the page it brings.
  function next(target, el, method) {
    if (!target || target === "reload") {
      try { sessionStorage.setItem(toastKey, pastTense(el, method)); } catch (e) { /* no toast */ }
      window.location.reload();
    } else window.location.href = target;
  }

  // filled puts the answer's fields into a data-next: {rekeyed} becomes
  // the count of secrets a rotation wrote again.
  function filled(target, data) {
    if (!target) return target;
    return target.replace(/\{(\w+)\}/g, function (all, name) {
      return data && data[name] !== undefined ? encodeURIComponent(data[name]) : "";
    });
  }

  // filledPath puts the form's fields in a data-api path the way filled
  // does, a field's slashes kept as path separators: {folder} of a
  // workspace in a key's route.
  function filledPath(target, data) {
    if (!target) return target;
    return target.replace(/\{(\w+)\}/g, function (all, name) {
      var value = data && data[name] !== undefined ? String(data[name]) : "";
      return value.split("/").map(encodeURIComponent).join("/");
    });
  }

  // fill puts an answer's fields into a template as they read: {token}
  // becomes the token a POST answered with, and a *_at field reads as a
  // local time, because the reader's clock is what spells a stamp. filled
  // is the same substitution for a link, where a value is escaped.
  function fill(template, data) {
    return template.replace(/\{(\w+)\}/g, function (all, name) {
      var value = data && data[name] !== undefined && data[name] !== null ? String(data[name]) : "";
      if (/_at$/.test(name) && value) value = new Date(value).toLocaleString();
      return value;
    });
  }

  // copy puts a value on the clipboard and marks the element that asked
  // for it, which is the only sign a click leaves. A path copies as a
  // whole link, to paste anywhere. A browser that refuses the clipboard,
  // over plain HTTP or once the gesture the click gave is spent, shows the
  // value to copy by hand rather than dropping it. The promise settles
  // either way, so a caller that reloads after copying waits for the write.
  function copy(value, el) {
    if (value.charAt(0) === "/") value = location.origin + value;
    var byHand = function () { window.prompt("Copy:", value); };
    if (!navigator.clipboard || !window.isSecureContext) {
      byHand();
      return Promise.resolve();
    }
    return navigator.clipboard.writeText(value).then(function () {
      el.classList.add("copied");
      setTimeout(function () { el.classList.remove("copied"); }, 1200);
    }).catch(byHand);
  }

  // reveal shows what an answer holds once, such as a new token, in the
  // block a form's data-reveal names, and hides what it replaces: the
  // block's section's [data-before-reveal]. Each [data-fill] there takes
  // its template with the answer's fields put in; a copy button takes it
  // as what it copies. Nothing keeps the answer: a reload shows it no more.
  function reveal(selector, data) {
    var target = document.querySelector(selector);
    if (!target) return;
    var section = target.closest("section") || target.parentNode;
    section.querySelectorAll("[data-before-reveal]").forEach(function (el) { el.hidden = true; });
    target.querySelectorAll("[data-fill]").forEach(function (el) {
      var value = fill(el.dataset.fill, data);
      if (el.hasAttribute("data-copy")) el.setAttribute("data-copy", value);
      else el.textContent = value;
    });
    target.hidden = false;
  }

  function submit(form) {
    var method = (form.dataset.method || "POST").toUpperCase();
    var button = form.querySelector("[type=submit]");
    if (button) button.disabled = true;
    formError(form, "");
    var body = serialize(form);
    if (form.hasAttribute("data-workflow")) {
      if (!workflowValid(form)) {
        if (button) button.disabled = false;
        return;
      }
      body.steps = workflowSteps(form);
    }
    if (form.hasAttribute("data-sidebar")) body = sidebarBody(form);
    api(method, filledPath(form.dataset.api, body), body).then(function (res) {
      if (res.status >= 300) {
        if (button) button.disabled = false;
        fail(form, res);
        if (form.hasAttribute("data-workflow")) stepError(form, res.data.error || "");
        return;
      }
      // A prompt is a note: the form empties and its thread shows at the
      // top of the list under it, where the answer lands.
      if (form.hasAttribute("data-refresh-notes")) {
        if (button) button.disabled = false;
        form.reset();
        syncEditors(form);
        if (form.dataset.next) {
          window.location.href = filled(form.dataset.next, res.data);
          return;
        }
        refreshNotes();
        return;
      }
      if (form.dataset.reveal) {
        reveal(form.dataset.reveal, res.data);
        return;
      }
      next(filled(form.dataset.next, res.data), form, method);
    }).catch(function (err) {
      if (button) button.disabled = false;
      formError(form, err.message);
    });
  }

  document.addEventListener("submit", function (event) {
    var form = event.target.closest("form[data-api]");
    if (!form) return;
    event.preventDefault();
    if (form.dataset.confirm) {
      confirm(form.dataset.confirm, form.dataset.confirmOk).then(function (ok) { if (ok) submit(form); });
      return;
    }
    submit(form);
  });

  // A table of flags holds its Save until a box changes, and sending it
  // PUTs each changed row to its own endpoint before the page reloads.
  function flagDirty(box) {
    return box.checked !== (box.dataset.was === "1");
  }

  function flagButton(box) {
    var table = box.closest("[data-flags]");
    return table ? table.querySelector("[data-flag-save]") : null;
  }

  document.addEventListener("change", function (event) {
    var box = event.target.closest("[data-flag]");
    if (!box) return;
    var button = flagButton(box);
    if (!button) return;
    var table = button.closest("[data-flags]");
    var dirty = Array.prototype.some.call(table.querySelectorAll("[data-flag]"), flagDirty);
    button.disabled = !dirty;
  });

  document.addEventListener("click", function (event) {
    var button = event.target.closest("[data-flag-save]");
    if (!button || button.disabled) return;
    var table = button.closest("[data-flags]");
    var changed = [];
    table.querySelectorAll("[data-flag-row]").forEach(function (row) {
      var body = {};
      row.querySelectorAll("[data-flag]").forEach(function (box) {
        if (flagDirty(box)) body[box.dataset.flag] = box.checked;
      });
      if (Object.keys(body).length) changed.push({ row: row, body: body });
    });
    if (!changed.length) return;
    button.disabled = true;
    Promise.all(changed.map(function (item) {
      return api("PUT", item.row.dataset.flagApi, item.body).then(function (res) {
        if (res.status >= 300) throw new Error((res.data && res.data.error) || "the change was not saved");
        item.row.querySelectorAll("[data-flag]").forEach(function (box) { box.dataset.was = box.checked ? "1" : "0"; });
      });
    })).then(function () {
      next("reload", button, "PUT");
    }).catch(function (err) {
      button.disabled = false;
      toast(err.message, "bad");
    });
  });

  // A plain form, one the page or a module posts itself, asks its question
  // in the same dialog; the confirmed form submits once.
  document.addEventListener("submit", function (event) {
    var form = event.target.closest("form[data-confirm]");
    if (!form || form.dataset.confirmed === "1") return;
    if (form.hasAttribute("data-api") || form.hasAttribute("data-send")) return;
    event.preventDefault();
    confirm(form.dataset.confirm, form.dataset.confirmOk).then(function (ok) {
      if (!ok) return;
      form.dataset.confirmed = "1";
      if (form.requestSubmit) form.requestSubmit(); else form.submit();
    });
  }, true);

  // A button with data-dialog-open opens the dialog of that ID, and
  // one with data-dialog-close inside a dialog closes it. Its
  // data-fill-<name> attributes set the dialog's field of that name and
  // the text of its [data-fill-text=<name>].
  document.addEventListener("click", function (event) {
    var open = event.target.closest("[data-dialog-open]");
    if (open) {
      var dialog = document.getElementById(open.dataset.dialogOpen);
      if (!dialog || typeof dialog.showModal !== "function" || dialog.open) return;
      Object.keys(open.dataset).forEach(function (key) {
        if (key.indexOf("fill") !== 0 || key.length === 4) return;
        var name = key.charAt(4).toLowerCase() + key.slice(5);
        dialog.querySelectorAll('[name="' + name + '"]').forEach(function (field) { field.value = open.dataset[key]; });
        dialog.querySelectorAll('[data-fill-text="' + name + '"]').forEach(function (el) { el.textContent = open.dataset[key]; });
      });
      dialog.showModal();
      return;
    }
    var close = event.target.closest("[data-dialog-close]");
    if (close && close.closest("dialog")) close.closest("dialog").close();
  });

  // minPassphrase is the length an export's passphrase takes at least,
  // as the server checks it.
  var minPassphrase = 12;

  // generatePassphrase returns 24 random base32 characters, 120 bits,
  // in groups of four.
  function generatePassphrase() {
    var alphabet = "abcdefghijklmnopqrstuvwxyz234567";
    var bytes = new Uint8Array(24);
    window.crypto.getRandomValues(bytes);
    var out = "";
    for (var i = 0; i < bytes.length; i++) {
      if (i && i % 4 === 0) out += "-";
      out += alphabet.charAt(bytes[i] & 31);
    }
    return out;
  }

  // passphraseMode shows a generated passphrase in the clear with its
  // copy button and the note to store it, or a typed one hidden with
  // its confirm field.
  function passphraseMode(form, generated) {
    var input = form.elements.passphrase;
    var copy = form.querySelector("[data-passphrase-copy]");
    input.type = generated ? "text" : "password";
    form.dataset.generated = generated ? "1" : "";
    copy.hidden = !generated;
    copy.setAttribute("data-copy", generated ? input.value : "");
    form.querySelector("[data-passphrase-note]").hidden = !generated;
    form.querySelector("[data-passphrase-confirm]").hidden = generated;
    form.elements.confirm.value = "";
  }

  document.addEventListener("click", function (event) {
    var button = event.target.closest("[data-passphrase-generate]");
    if (!button) return;
    var form = button.closest("form[data-export]");
    form.elements.passphrase.value = generatePassphrase();
    passphraseMode(form, true);
    formError(form, "");
  });

  document.addEventListener("input", function (event) {
    var form = event.target.closest("form[data-export]");
    if (form && event.target.name === "passphrase" && form.dataset.generated) passphraseMode(form, false);
  });

  // A workspace's Export posts the passphrase, which keeps it out of the
  // URL, and saves the bundle the answer carries under its file name. A
  // typed passphrase needs its confirmation.
  document.addEventListener("submit", function (event) {
    var form = event.target.closest("form[data-export]");
    if (!form) return;
    event.preventDefault();
    var passphrase = form.elements.passphrase.value;
    if (passphrase.length < minPassphrase) {
      formError(form, "A passphrase takes at least " + minPassphrase + " characters.");
      return;
    }
    if (!form.dataset.generated && form.elements.confirm.value !== passphrase) {
      formError(form, "The passphrases don't match.");
      return;
    }
    var button = form.querySelector("[type=submit]");
    button.disabled = true;
    formError(form, "");
    fetch(form.dataset.export, {
      method: "POST", credentials: "same-origin",
      headers: { "Content-Type": "application/json", Accept: "application/octet-stream" },
      body: JSON.stringify({ passphrase: passphrase })
    }).then(function (res) {
      if (!res.ok) {
        return res.text().then(function (text) {
          var data = {};
          try { data = JSON.parse(text); } catch (e) { data = { error: text }; }
          throw new Error(data.error || ("HTTP " + res.status));
        });
      }
      var name = (/filename="?([^";]+)"?/.exec(res.headers.get("Content-Disposition") || "") || [])[1] || "workspace.tui.age";
      return res.blob().then(function (blob) {
        var link = document.createElement("a");
        link.href = URL.createObjectURL(blob);
        link.download = name;
        document.body.appendChild(link);
        link.click();
        link.remove();
        setTimeout(function () { URL.revokeObjectURL(link.href); }, 1000);
        form.reset();
        passphraseMode(form, false);
        var dialog = form.closest("dialog");
        if (dialog) dialog.close();
      });
    }).catch(function (err) {
      formError(form, err.message);
    }).then(function () {
      button.disabled = false;
    });
  });

  // Import sends the bundle as a multipart form. A workspace whose every
  // project cloned opens its configure page; otherwise the form names
  // the projects that did not clone, with git's output, and the users
  // its grants name that this instance does not have.
  document.addEventListener("submit", function (event) {
    var form = event.target.closest("form[data-import]");
    if (!form) return;
    event.preventDefault();
    var button = form.querySelector("[type=submit]");
    button.disabled = true;
    formError(form, "");
    fetch(form.dataset.import, {
      method: "POST", credentials: "same-origin", headers: { Accept: "application/json" }, body: new FormData(form)
    }).then(function (res) {
      return res.text().then(function (text) {
        var data = {};
        try { data = text ? JSON.parse(text) : {}; } catch (e) { data = { error: text }; }
        return { status: res.status, data: data };
      });
    }).then(function (res) {
      button.disabled = false;
      if (res.status >= 300) {
        formError(form, (res.data.error || ("HTTP " + res.status)) + (res.data.output ? "\n\n" + res.data.output : ""));
        return;
      }
      var folder = res.data.workspace.folder;
      var failed = (res.data.projects || []).filter(function (p) { return !p.cloned && p.output; });
      var unknown = res.data.unknown_users || [];
      if (!failed.length && !unknown.length) {
        next(mount() + "/settings/workspaces/" + encodeURIComponent(folder) + "?notice=Workspace+imported");
        return;
      }
      var lines = ["Imported " + folder + "."];
      failed.forEach(function (p) { lines.push(p.folder + " didn't clone; it stays listed:\n" + p.output); });
      if (unknown.length) lines.push("Some grants name users this instance doesn't have: " + unknown.join(", ") + ".");
      form.reset();
      formError(form, lines.join("\n\n"));
    }).catch(function (err) {
      button.disabled = false;
      formError(form, err.message);
    });
  });

  // keepFolder keeps the options of a folder in a job select, each in
  // the group it came in, such as Hosts, and drops the rest.
  function keepFolder(select, folder) {
    keepOptions(select, "folder", folder, false);
  }

  // keepOptions keeps the options of a select whose data-<key> is value,
  // and those without one when bare, each in the group it came in.
  function keepOptions(select, key, value, bare) {
    if (!select.allOptions) {
      select.allOptions = Array.prototype.map.call(select.options, function (option) {
        return { option: option, group: option.parentNode.tagName === "OPTGROUP" ? option.parentNode.label : "" };
      });
    }
    select.innerHTML = "";
    var groups = {};
    select.allOptions.forEach(function (item) {
      var of = item.option.dataset[key];
      if (of !== value && !(bare && of === undefined)) return;
      if (!item.group) {
        select.appendChild(item.option);
        return;
      }
      if (!groups[item.group]) {
        groups[item.group] = document.createElement("optgroup");
        groups[item.group].label = item.group;
        select.appendChild(groups[item.group]);
      }
      groups[item.group].appendChild(item.option);
    });
  }

  // A select that narrows another keeps only the options of its folder:
  // the job list follows the folder picked for a schedule.
  function narrow(select) {
    var target = document.getElementById(select.dataset.narrows);
    if (!target) return;
    keepFolder(target, select.value);
    if (target.dropdown) target.dropdown();
  }
  document.querySelectorAll("select[data-narrows]").forEach(function (select) {
    narrow(select);
    select.addEventListener("change", function () { narrow(select); });
  });

  // A select with data-submit saves its form on a change: who a
  // schedule runs as.
  document.querySelectorAll("select[data-submit]").forEach(function (select) {
    select.addEventListener("change", function () { select.form.requestSubmit(); });
  });

  // ------------------------------------------------------------ cc-menus

  // A menu, a row's [...] or a control centre's Other, is a <details>
  // that opens on a click, never a hover. Its list opens over the page,
  // placed against its button so a table's scrolling box cannot clip it:
  // under the button, or over it when the screen ends first, its right
  // edge on the button's in the right half of the screen. On a phone,
  // a [...] list is a sheet at the bottom (menus.css). One menu is open
  // at a time; a click outside, Escape, a scroll of the page and the
  // pick of an item close it, Escape giving the focus back to the
  // button. The arrow keys, Home and End move between the items.
  var menuSelector = "details.more-menu, details.cc-more";
  var menuList = function (menu) { return menu.querySelector(":scope > .more-list, :scope > .cc-menu"); };
  var menuItems = function (menu) {
    return Array.prototype.filter.call(menu.querySelectorAll('.more-item, .cc-menu [role="menuitem"], .cc-menu .cc'), function (el) {
      return !el.disabled && el.offsetParent !== null;
    });
  };
  var closeMenu = function (menu, focus) {
    menu.removeAttribute("open");
    if (focus) menu.querySelector("summary").focus();
  };
  var sheet = window.matchMedia ? window.matchMedia("(max-width: 640px)") : { matches: false };
  document.addEventListener("toggle", function (event) {
    var menu = event.target;
    if (!menu.matches || !menu.matches(menuSelector)) return;
    var summary = menu.querySelector("summary");
    summary.setAttribute("aria-expanded", menu.open ? "true" : "false");
    if (!menu.open) return;
    document.querySelectorAll(menuSelector).forEach(function (other) {
      if (other !== menu && other.open && !other.contains(menu)) other.removeAttribute("open");
    });
    var list = menuList(menu);
    if (!list) return;
    if (sheet.matches && menu.classList.contains("more-menu")) {
      list.style.top = list.style.left = "";
    } else {
      var at = summary.getBoundingClientRect();
      var left = at.left + at.width / 2 > window.innerWidth / 2 ? at.right - list.offsetWidth : at.left;
      list.style.left = Math.max(8, Math.min(left, window.innerWidth - list.offsetWidth - 8)) + "px";
      var below = window.innerHeight - at.bottom;
      list.style.top = (below < list.offsetHeight + 8 && at.top > below ? Math.max(8, at.top - list.offsetHeight - 4) : at.bottom + 4) + "px";
    }
    if (menu.dataset.keyed) {
      delete menu.dataset.keyed;
      var first = menuItems(menu)[0];
      if (first) first.focus();
    }
  }, true);
  window.addEventListener("scroll", function (event) {
    document.querySelectorAll(menuSelector).forEach(function (menu) {
      if (menu.open && !(event.target.nodeType === 1 && menuList(menu) && menuList(menu).contains(event.target))) closeMenu(menu);
    });
  }, true);
  document.addEventListener("click", function (event) {
    document.querySelectorAll(menuSelector).forEach(function (menu) {
      if (!menu.open) return;
      if (!menu.contains(event.target) || event.target.closest(".more-item, .cc-menu .cc, .cc-menu [data-run], .cc-menu [data-attach]")) closeMenu(menu);
    });
  });
  document.addEventListener("keydown", function (event) {
    var summary = event.target.closest && event.target.closest("summary");
    var menu = event.target.closest && event.target.closest(menuSelector);
    // Enter and Space open a menu from its button, as a click does, and
    // put the focus on its first item; so does the down arrow.
    if (summary && menu && summary.parentNode === menu) {
      if (event.key === "Enter" || event.key === " ") {
        if (!menu.open) menu.dataset.keyed = "1";
        return;
      }
      if (event.key === "ArrowDown" && !menu.open) {
        event.preventDefault();
        menu.dataset.keyed = "1";
        menu.open = true;
        return;
      }
    }
    if (event.key === "Escape") {
      document.querySelectorAll(menuSelector).forEach(function (open) {
        if (open.open) closeMenu(open, true);
      });
      return;
    }
    if (!menu || !menu.open || ["ArrowDown", "ArrowUp", "Home", "End"].indexOf(event.key) < 0) return;
    // A field inside a menu keeps its own keys.
    if (event.target.matches("input, select, textarea")) return;
    var items = menuItems(menu);
    if (!items.length) return;
    event.preventDefault();
    var i = items.indexOf(document.activeElement);
    if (event.key === "Home") i = 0;
    else if (event.key === "End") i = items.length - 1;
    else if (event.key === "ArrowDown") i = i < 0 ? 0 : (i + 1) % items.length;
    else i = i <= 0 ? items.length - 1 : i - 1;
    items[i].focus();
  });
  // #actions opens the [...] menu of the first row of the page on load,
  // #actions=<n> the menu of row n, #actions=head the page head's, so a
  // shot can show one open.
  var actionsHash = /^#actions(?:=(\d+|head))?$/.exec(location.hash);
  if (actionsHash) {
    var rowMenu = actionsHash[1] === "head" ? document.querySelector(".page-head details.more-menu")
      : document.querySelectorAll("td.actions details.more-menu")[(parseInt(actionsHash[1], 10) || 1) - 1];
    if (rowMenu) rowMenu.open = true;
  }
  // A button with data-api, an item of a [...] menu, puts data-body, its
  // JSON, with data-method, after its data-confirm, as a form with
  // data-api does: on success it goes to data-next, the answer's fields
  // put in.
  //
  // With data-copy-fill it copies instead: the answer's fields go into
  // that template and the result lands on the clipboard, which is how one
  // click makes a token and hands over the settings that carry it. Nothing
  // keeps the answer, so a click that copies is the only time it shows.
  document.addEventListener("click", function (event) {
    var btn = event.target.closest("button[data-api]");
    if (!btn || btn.form) return;
    event.preventDefault();
    var send = function () {
      var body = {};
      try { body = btn.dataset.body ? JSON.parse(btn.dataset.body) : {}; } catch (e) { body = {}; }
      btn.disabled = true;
      api((btn.dataset.method || "POST").toUpperCase(), btn.dataset.api, body).then(function (res) {
        btn.disabled = false;
        if (res.status >= 300) {
          fail(btn, res);
          return;
        }
        if (btn.dataset.copyFill) {
          copy(fill(btn.dataset.copyFill, res.data), btn).then(function () {
            if (btn.dataset.next) next(filled(btn.dataset.next, res.data), btn);
            else toast(btn.dataset.notice || "Copied");
          });
          return;
        }
        next(filled(btn.dataset.next, res.data), btn);
      });
    };
    if (btn.dataset.confirm) confirm(btn.dataset.confirm, btn.dataset.confirmOk).then(function (ok) { if (ok) send(); });
    else send();
  });

  // A permission matrix: a cell cycles inherit, allow (✓) and deny (✕) on
  // a click. Its hidden field turns on while it differs from what the
  // page loaded with, so Save puts only the cells that changed.
  document.addEventListener("click", function (event) {
    var cell = event.target.closest("form[data-matrix] button[data-tri]");
    if (!cell) return;
    var next = { "": "allow", allow: "deny", deny: "" }[cell.dataset.tri || ""];
    var field = cell.parentNode.querySelector("input[type=hidden]");
    var label = cell.dataset.title + ": " + (next || "inherit");
    cell.dataset.tri = next;
    cell.textContent = next === "allow" ? "\u2713" : next === "deny" ? "\u2715" : "";
    cell.title = label;
    cell.setAttribute("aria-label", label);
    field.value = next;
    field.disabled = next === field.dataset.was;
    var form = cell.closest("form"), changed = form.querySelectorAll("input[type=hidden]:not([disabled])").length;
    var note = form.querySelector("[data-matrix-changed]");
    if (note) note.textContent = changed ? changed + (changed === 1 ? " change" : " changes") + " to save." : "No changes yet.";
  });

  // ------------------------------------------------------------- dropdowns

  // Every select gets a dropdown drawn in the page's own style: a button
  // showing the choice, and a list under it. The select stays in the
  // form, hidden, so forms, validation and change handlers read it as
  // before; the dropdown follows its options, its value and whether it is
  // hidden, as scripts change them. data-native keeps a select as it is.
  var openDropdown = null;

  function enhanceSelect(select) {
    if (select.multiple || select.hasAttribute("data-native") || select.closest(".dd")) return;
    var wrap = document.createElement("div");
    wrap.className = "dd";
    select.parentNode.insertBefore(wrap, select);
    wrap.appendChild(select);
    select.tabIndex = -1;
    select.setAttribute("aria-hidden", "true");

    var button = document.createElement("button");
    button.type = "button";
    button.className = "dd-button";
    button.setAttribute("aria-haspopup", "listbox");
    button.setAttribute("aria-expanded", "false");
    var label = select.getAttribute("aria-label") || (select.id && document.querySelector('label[for="' + select.id + '"]') || {}).textContent;
    if (label) button.setAttribute("aria-label", label.trim());
    if (select.required) button.setAttribute("aria-required", "true");
    var text = document.createElement("span");
    text.className = "dd-text";
    button.appendChild(text);
    var chev = document.createElement("i");
    chev.className = "ic ic-chev dd-chev";
    chev.setAttribute("aria-hidden", "true");
    button.appendChild(chev);
    wrap.appendChild(button);

    var list = document.createElement("div");
    list.className = "dd-list";
    list.setAttribute("role", "listbox");
    list.hidden = true;
    wrap.appendChild(list);

    var active = -1;
    var typed = "", typedAt = 0;

    function render() {
      var picked = select.options[select.selectedIndex];
      text.textContent = picked ? picked.textContent : "";
      wrap.hidden = select.hidden;
      button.disabled = select.disabled;
      if (!list.hidden) fill();
    }
    function fill() {
      list.innerHTML = "";
      Array.prototype.forEach.call(select.children, function (child) {
        if (child.tagName === "OPTGROUP") {
          var head = document.createElement("div");
          head.className = "dd-group";
          head.textContent = child.label;
          list.appendChild(head);
          Array.prototype.forEach.call(child.children, addOption);
        } else {
          addOption(child);
        }
      });
      mark();
    }
    function addOption(option) {
      var item = document.createElement("div");
      item.className = "dd-option";
      item.setAttribute("role", "option");
      item.dataset.index = option.index;
      item.textContent = option.textContent;
      if (option.disabled) item.setAttribute("aria-disabled", "true");
      list.appendChild(item);
    }
    function items() {
      return Array.prototype.slice.call(list.querySelectorAll(".dd-option:not([aria-disabled])"));
    }
    function mark() {
      Array.prototype.forEach.call(list.querySelectorAll(".dd-option"), function (item) {
        var index = Number(item.dataset.index);
        item.setAttribute("aria-selected", index === select.selectedIndex ? "true" : "false");
        item.classList.toggle("active", index === active);
        if (index === active) item.scrollIntoView({ block: "nearest" });
      });
    }
    function open() {
      if (openDropdown && openDropdown !== close) openDropdown();
      fill();
      active = select.selectedIndex;
      list.hidden = false;
      wrap.classList.add("open");
      button.setAttribute("aria-expanded", "true");
      // Opens upward when the space under it is short of the list.
      var rect = button.getBoundingClientRect();
      wrap.classList.toggle("up", window.innerHeight - rect.bottom < Math.min(list.scrollHeight, 288) + 8 && rect.top > window.innerHeight - rect.bottom);
      mark();
      openDropdown = close;
    }
    function close() {
      list.hidden = true;
      wrap.classList.remove("open", "up");
      button.setAttribute("aria-expanded", "false");
      if (openDropdown === close) openDropdown = null;
    }
    function choose(index) {
      if (index < 0) return;
      var changed = select.selectedIndex !== index;
      select.selectedIndex = index;
      close();
      render();
      button.focus();
      if (changed) {
        select.dispatchEvent(new Event("input", { bubbles: true }));
        select.dispatchEvent(new Event("change", { bubbles: true }));
      }
    }
    function move(step) {
      var all = items();
      if (!all.length) return;
      var at = all.findIndex(function (item) { return Number(item.dataset.index) === active; });
      at = at < 0 ? 0 : Math.max(0, Math.min(all.length - 1, at + step));
      active = Number(all[at].dataset.index);
      mark();
    }

    button.addEventListener("click", function () {
      if (list.hidden) open(); else close();
    });
    list.addEventListener("mousedown", function (event) { event.preventDefault(); });
    list.addEventListener("click", function (event) {
      var item = event.target.closest(".dd-option");
      if (item && !item.hasAttribute("aria-disabled")) choose(Number(item.dataset.index));
    });
    list.addEventListener("mousemove", function (event) {
      var item = event.target.closest(".dd-option");
      if (item && Number(item.dataset.index) !== active) { active = Number(item.dataset.index); mark(); }
    });
    button.addEventListener("keydown", function (event) {
      var key = event.key;
      if (key === "ArrowDown" || key === "ArrowUp") {
        event.preventDefault();
        if (list.hidden) { open(); return; }
        move(key === "ArrowDown" ? 1 : -1);
      } else if (key === "Home" || key === "End") {
        if (list.hidden) return;
        event.preventDefault();
        var all = items();
        if (all.length) { active = Number(all[key === "Home" ? 0 : all.length - 1].dataset.index); mark(); }
      } else if (key === "Enter" || key === " ") {
        if (list.hidden) return;
        event.preventDefault();
        choose(active);
      } else if (key === "Escape") {
        if (list.hidden) return;
        event.preventDefault();
        event.stopPropagation();
        close();
      } else if (key === "Tab") {
        close();
      } else if (key.length === 1 && !event.ctrlKey && !event.metaKey && !event.altKey) {
        // Typing jumps to the first option that starts with what was typed.
        var now = Date.now();
        typed = (now - typedAt > 700 ? "" : typed) + key.toLowerCase();
        typedAt = now;
        var hit = Array.prototype.find.call(select.options, function (o) { return !o.disabled && o.textContent.trim().toLowerCase().indexOf(typed) === 0; });
        if (!hit) return;
        if (list.hidden) choose(hit.index);
        else { active = hit.index; mark(); }
      }
    });
    // A label pointing at the select, or a script focusing it, focuses
    // the dropdown; the form's own reset puts the shown choice back.
    select.addEventListener("focus", function () { button.focus(); });
    select.addEventListener("change", render);
    if (select.form) select.form.addEventListener("reset", function () { setTimeout(render, 0); });
    new MutationObserver(render).observe(select, { childList: true, subtree: true, characterData: true, attributes: true, attributeFilter: ["hidden", "disabled"] });
    select.dropdown = render;
    render();
  }

  document.addEventListener("mousedown", function (event) {
    if (openDropdown && !event.target.closest(".dd.open")) openDropdown();
  });
  document.querySelectorAll("select").forEach(enhanceSelect);
  // Selects that arrive later, a cloned form row or a window's content,
  // get theirs on arrival.
  new MutationObserver(function (records) {
    records.forEach(function (record) {
      record.addedNodes.forEach(function (node) {
        if (node.nodeType !== 1) return;
        if (node.tagName === "SELECT") enhanceSelect(node);
        else node.querySelectorAll && node.querySelectorAll("select").forEach(enhanceSelect);
      });
    });
  }).observe(document.body, { childList: true, subtree: true });

  // ------------------------------------------------------------- schedules

  // A form with data-sched draws a cron expression from its controls:
  // Repeat picks the mode and the minute, the time, the days of the week
  // or the day of the month compile into the expression field, which is
  // the only field of the builder the form sends. The expression mode
  // leaves the five fields to the reader, and so does an expression no
  // control can draw: the field is read back into the controls whenever
  // its shape is one of theirs.
  //
  // The add form schedules a job or a workflow: the workflow select turns
  // the job's fields off, because a schedule of a workflow takes none of
  // them.
  var SCHED_ALIAS = {
    "@yearly": "0 0 1 1 *",
    "@annually": "0 0 1 1 *",
    "@monthly": "0 0 1 * *",
    "@weekly": "0 0 * * 0",
    "@daily": "0 0 * * *",
    "@midnight": "0 0 * * *",
    "@hourly": "0 * * * *"
  };
  var SCHED_ABBREV = ["sun", "mon", "tue", "wed", "thu", "fri", "sat"];
  var SCHED_NAMES = ["Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"];
  var SCHED_CONTROLS = "[data-sched-mode], [data-sched-minute], [data-sched-time], [data-sched-day], [data-sched-dom]";

  // schedFields is the five fields of an expression, a whole period name
  // resolved to the five it stands for; null for anything else, which
  // only the expression field itself can hold.
  function schedFields(expr) {
    var text = (expr || "").trim().toLowerCase();
    if (SCHED_ALIAS[text]) text = SCHED_ALIAS[text];
    var fields = text.split(/\s+/).filter(Boolean);
    return fields.length === 5 ? fields : null;
  }

  // schedNum is the number a field names, -1 for a field that names
  // anything else: a star, a range, a step or a list.
  function schedNum(field) {
    return /^\d{1,2}$/.test(field) ? parseInt(field, 10) : -1;
  }

  // schedDays is the days a day of the week field names, the three letter
  // names included and 7 counted as Sunday, empty for every day; null for
  // a field the day boxes cannot draw, a range or a step among them.
  function schedDays(field) {
    if (field === "*") return [];
    var parts = field.split(","), out = [];
    for (var i = 0; i < parts.length; i++) {
      var named = SCHED_ABBREV.indexOf(parts[i]);
      var day = named >= 0 ? named : schedNum(parts[i]);
      if (day < 0 || day > 7) return null;
      out.push(day === 7 ? 0 : day);
    }
    out.sort(function (a, b) { return a - b; });
    return out;
  }

  // schedShape is the mode whose controls draw an expression, "" for one
  // only the expression field can hold. A month of its own is always "":
  // no control names a month.
  function schedShape(f) {
    if (!f || f[3] !== "*") return "";
    var minute = schedNum(f[0]), hour = schedNum(f[1]), day = schedNum(f[2]), days = schedDays(f[4]);
    if (minute < 0 || minute > 59 || days === null) return "";
    if (f[1] === "*" && f[2] === "*" && !days.length) return "hourly";
    if (hour < 0 || hour > 23) return "";
    if (f[2] === "*") return days.length ? "weekly" : "daily";
    if (!days.length && day >= 1 && day <= 28) return "monthly";
    return "";
  }

  // schedValue is a control's value, "" on a form that has none.
  function schedValue(root, selector) {
    var el = root.querySelector(selector);
    return el ? el.value : "";
  }

  function schedSet(root, selector, value) {
    var el = root.querySelector(selector);
    if (el) el.value = value;
  }

  // schedBound holds a number inside its bounds, and takes the low one
  // for a field that holds nothing.
  function schedBound(n, low, high) {
    if (!(n >= low)) return low;
    return n > high ? high : n;
  }

  function schedInt(root, selector, low, high) {
    return schedBound(parseInt(schedValue(root, selector), 10), low, high);
  }

  // schedPad is a field as a clock writes it, two digits.
  function schedPad(field) {
    var n = schedNum(field);
    return (n < 10 ? "0" : "") + n;
  }

  // schedClock is the time an hour field and a minute field name, as the
  // time control takes it.
  function schedClock(hour, minute) {
    return schedPad(hour) + ":" + schedPad(minute);
  }

  // schedCompile is the expression the controls draw, "" in the
  // expression mode, where the five fields are the reader's own.
  function schedCompile(root) {
    var mode = schedValue(root, "[data-sched-mode]");
    var time = schedValue(root, "[data-sched-time]").split(":");
    var hour = schedBound(parseInt(time[0], 10), 0, 23), at = schedBound(parseInt(time[1], 10), 0, 59);
    if (mode === "hourly") return schedInt(root, "[data-sched-minute]", 0, 59) + " * * * *";
    if (mode === "daily") return at + " " + hour + " * * *";
    if (mode === "weekly") {
      var days = [];
      root.querySelectorAll("[data-sched-day]").forEach(function (box) {
        if (box.checked) days.push(parseInt(box.value, 10));
      });
      days.sort(function (a, b) { return a - b; });
      return at + " " + hour + " * * " + (days.length ? days.join(",") : "*");
    }
    if (mode === "monthly") return at + " " + hour + " " + schedInt(root, "[data-sched-dom]", 1, 28) + " * *";
    return "";
  }

  // schedList is a list of names as a sentence reads it.
  function schedList(names) {
    if (names.length < 2) return names.join("");
    return names.slice(0, -1).join(", ") + " and " + names[names.length - 1];
  }

  // schedOrdinal is the day of the month a monthly expression names: 1st,
  // 2nd, 3rd, 11th.
  function schedOrdinal(n) {
    var tens = n % 100, ones = n % 10;
    if (tens >= 11 && tens <= 13) return n + "th";
    return n + ({ 1: "st", 2: "nd", 3: "rd" }[ones] || "th");
  }

  // schedSays reads an expression out in words, under the field: when it
  // runs where the controls draw it, the five fields named where they do
  // not, and what is missing where it is not five fields at all.
  function schedSays(f) {
    if (!f) return "Not five fields: write five, or one of the @ names below.";
    switch (schedShape(f)) {
      case "hourly":
        return "Every hour, at " + schedNum(f[0]) + " minutes past.";
      case "daily":
        return "Every day at " + schedClock(f[1], f[0]) + ".";
      case "weekly":
        return "Every " + schedList(schedDays(f[4]).map(function (day) { return SCHED_NAMES[day]; })) + " at " + schedClock(f[1], f[0]) + ".";
      case "monthly":
        return "The " + schedOrdinal(schedNum(f[2])) + " of every month at " + schedClock(f[1], f[0]) + ".";
    }
    return "Minute " + f[0] + ", hour " + f[1] + ", day of the month " + f[2] + ", month " + f[3] + ", day of the week " + f[4] + ".";
  }

  // schedShow follows the mode: a field says which modes it belongs to
  // and the rest go off. The legend takes the five fields of whatever the
  // expression field holds now, and the line under it reads them out.
  function schedShow(root) {
    var mode = schedValue(root, "[data-sched-mode]") || "expression";
    root.querySelectorAll("[data-sched-when]").forEach(function (field) {
      field.hidden = field.dataset.schedWhen.split(" ").indexOf(mode) < 0;
    });
    var f = schedFields(schedValue(root, "[data-sched-expr]"));
    root.querySelectorAll("[data-sched-pos]").forEach(function (cell) {
      cell.textContent = f ? f[parseInt(cell.dataset.schedPos, 10)] : "?";
    });
    var says = root.querySelector("[data-sched-says]");
    if (says) says.textContent = schedSays(f);
  }

  // schedWrite puts what the controls draw into the expression field; in
  // the expression mode they draw nothing and the field stays as typed.
  function schedWrite(root) {
    var expr = schedCompile(root), field = root.querySelector("[data-sched-expr]");
    if (field && expr) {
      field.value = expr;
      unmark(field);
    }
    schedShow(root);
  }

  // schedApply reads an expression into the controls: the mode its shape
  // names, and the fields of that mode. An expression no control draws
  // takes the expression mode and leaves the controls as they were.
  function schedApply(root, expr) {
    var f = schedFields(expr), shape = schedShape(f);
    var mode = root.querySelector("[data-sched-mode]");
    if (mode) {
      mode.value = shape || "expression";
      if (mode.dropdown) mode.dropdown();
    }
    if (shape === "hourly") schedSet(root, "[data-sched-minute]", String(schedNum(f[0])));
    if (shape && shape !== "hourly") schedSet(root, "[data-sched-time]", schedClock(f[1], f[0]));
    if (shape === "weekly") {
      var days = schedDays(f[4]);
      root.querySelectorAll("[data-sched-day]").forEach(function (box) {
        box.checked = days.indexOf(parseInt(box.value, 10)) >= 0;
      });
    }
    if (shape === "monthly") schedSet(root, "[data-sched-dom]", String(schedNum(f[2])));
    schedShow(root);
  }

  // schedTarget follows the workflow picker: a workflow is scheduled in
  // place of a job, so the job's fields go off and the form sends the
  // workflow and the expression alone.
  function schedTarget(form) {
    var select = form.querySelector("[data-sched-workflow]");
    if (!select) return;
    var flow = select.value !== "";
    form.querySelectorAll("[data-sched-job]").forEach(function (field) {
      field.hidden = flow;
      field.querySelectorAll("input, select, textarea").forEach(function (el) {
        el.disabled = flow;
      });
    });
  }

  document.addEventListener("change", function (event) {
    var form = event.target.closest("form[data-sched]");
    if (!form) return;
    if (event.target.matches("[data-sched-workflow]")) schedTarget(form);
    else if (event.target.matches(SCHED_CONTROLS)) schedWrite(form);
    // An expression typed by hand goes into the controls once the typing
    // stops: the mode it draws, and the fields of that mode.
    else if (event.target.matches("[data-sched-expr]")) schedApply(form, event.target.value);
  });

  document.addEventListener("input", function (event) {
    var form = event.target.closest("form[data-sched]");
    if (!form) return;
    if (event.target.matches(SCHED_CONTROLS)) schedWrite(form);
    // As it is typed the expression only reads itself out, so the caret
    // stays where it is.
    else if (event.target.matches("[data-sched-expr]")) schedShow(form);
  });

  document.addEventListener("click", function (event) {
    var form = event.target.closest("form[data-sched]");
    if (form) {
      // A preset checks the days it names, or clears them for every day.
      var preset = event.target.closest("[data-sched-days]");
      if (preset) {
        var want = preset.dataset.schedDays.split(",").filter(Boolean);
        form.querySelectorAll("[data-sched-day]").forEach(function (box) { box.checked = want.indexOf(box.value) >= 0; });
        schedWrite(form);
        return;
      }
      var pick = event.target.closest("[data-sched-pick]");
      if (pick) {
        schedSet(form, "[data-sched-dom]", pick.dataset.schedPick);
        schedWrite(form);
        return;
      }
    }
  });

  // On load a form takes the expression it holds, or, holding none, the
  // one its controls draw: the add form opens on Daily with the field
  // already saying what it would send.
  document.querySelectorAll("form[data-sched]").forEach(function (form) {
    var field = form.querySelector("[data-sched-expr]");
    if (field && field.value.trim()) schedApply(form, field.value);
    else schedWrite(form);
    schedTarget(form);
  });

  // ------------------------------------------------------------- workflows

  // The workflow form's steps are cards on a rail, one per step, each of
  // a kind: data-kind is job, workflow, script, prompt or summary, and
  // data-off a step a run skips. A script card is a job step of @script,
  // its command the one arg. A command card's folder select also lists the
  // workflows, as workflow:<id>, and picking one makes it a workflow
  // step. A card folds to its head, the step in one line; its [...] menu
  // moves, disables, duplicates and removes it, and its grip drags it, or
  // takes the up and down arrows.
  var WORKFLOW = "workflow:";
  var SCRIPT = "@script";
  var STEP_KINDS = {
    job: ["Command", "i-terminal"],
    workflow: ["Workflow", "i-flow"],
    script: ["Script", "i-script"],
    prompt: ["Prompt", "i-prompt"],
    summary: ["Summary", "i-summary"],
    check: ["Check", "i-rotate"]
  };

  // stepPlace is where a prompt or summary card asks: its folder, empty
  // for no workspace, and the directory inside it without slashes around
  // it.
  function stepPlace(row) {
    return {
      folder: row.querySelector("[data-step-place]").value,
      dir: row.querySelector("[data-step-dir]").value.trim().replace(/^\/+|\/+$/g, "")
    };
  }

  // workflowSteps reads a workflow form's cards, in their order, into
  // the steps of its request.
  function workflowSteps(form) {
    return Array.prototype.map.call(form.querySelectorAll("[data-step]"), function (row) {
      var kind = row.dataset.kind, enabled = !row.hasAttribute("data-off");
      if (kind === "prompt" || kind === "summary") {
        var place = stepPlace(row);
        var asks = { kind: kind, folder: place.folder, dir: place.dir, enabled: enabled };
        if (kind === "prompt") asks.prompt = row.querySelector("[data-step-prompt-text]").value;
        return asks;
      }
      if (kind === "script") {
        var cmd = row.querySelector("[data-step-script]").value.trim();
        return { kind: "job", folder: row.querySelector("[data-step-place]").value, job: SCRIPT, args: [cmd], enabled: enabled };
      }
      if (kind === "check") {
        return {
          kind: kind,
          markers: row.querySelector("[data-step-markers]").value.trim(),
          tries: parseInt(row.querySelector("[data-step-tries]").value, 10) || 0,
          enabled: enabled
        };
      }
      var folder = row.querySelector("[data-step-folder]").value;
      if (folder.indexOf(WORKFLOW) === 0) return { kind: "workflow", workflow: folder.slice(WORKFLOW.length), enabled: enabled };
      var step = { kind: "job", folder: folder, job: row.querySelector("[data-step-job]").value, enabled: enabled };
      var args = argsOf(row.querySelector("[data-step-args]").value, step.job);
      if (args !== null) step.args = args;
      return step;
    });
  }

  // stepSpaceFolder is the folder select a card's workspace narrows: a
  // command's folder or workflow, or where a prompt or summary asks.
  function stepSpaceFolder(row) {
    return row.querySelector("[data-step-folder], [data-step-place]");
  }

  // narrowSpace keeps the folders of a card's workspace in its folder
  // select, and the folder picked when it still belongs, else the one
  // of the same data-rel, the folder relative to its workspace. A card
  // whose workspace the user changed, moved, says under it what the new
  // workspace lacks: a command goes back to pick one, a prompt or
  // summary to the workspace's root or first folder. Workflows lists
  // the workflows in its place.
  function narrowSpace(row, moved) {
    var space = row.querySelector("[data-step-space]");
    var folder = space && stepSpaceFolder(row);
    if (!folder) return;
    var picked = folder.value;
    var was = folder.options[folder.selectedIndex];
    var rel = was && was.value ? was.dataset.rel : "";
    keepOptions(folder, "workspace", space.value, true);
    var kept = Array.prototype.filter.call(folder.options, function (o) { return o.dataset.workspace === space.value; });
    var same = kept.find(function (o) { return o.value === picked; }) || kept.find(function (o) { return rel && o.dataset.rel === rel; });
    var place = folder.matches("[data-step-place]") && row.dataset.kind !== "script";
    if (same) folder.value = same.value;
    else {
      var root = kept.find(function (o) { return o.dataset.rel === "."; });
      folder.value = place && kept.length ? (root || kept[0]).value : "";
    }
    if (moved) {
      var title = space.options[space.selectedIndex].text;
      stepHint(row, rel && !same && space.value !== WORKFLOW ? (rel === "." ? "the root" : rel) + " is not in " + title + "." : "");
    }
    var label = row.querySelector("[data-step-folder-label]");
    if (label) label.textContent = space.value === WORKFLOW ? "Workflow" : "Folder";
    if (folder.dropdown) folder.dropdown();
  }

  // stepHint says under a card what a move to another workspace did not
  // find there; no text clears it.
  function stepHint(row, text) {
    var hint = row.querySelector("[data-step-hint]");
    if (!hint) return;
    hint.textContent = text || "";
    hint.hidden = !text;
  }

  // narrowStep keeps the jobs of a command card's folder in its job
  // select, and the job picked when it still belongs; a workflow picked
  // in the folder select makes the card a workflow step, with no job or
  // args. A card moved to another workspace keeps no other job in place
  // of its own, and says so.
  function narrowStep(row, moved) {
    var folder = row.querySelector("[data-step-folder]");
    if (!folder) return;
    var job = row.querySelector("[data-step-job]");
    var flow = folder.value.indexOf(WORKFLOW) === 0;
    row.dataset.kind = flow ? "workflow" : "job";
    row.querySelector("[data-step-job-field]").hidden = flow || !folder.value;
    row.querySelector("[data-step-args-field]").hidden = flow || !folder.value;
    if (flow) return;
    var picked = job.value;
    keepFolder(job, folder.value);
    if (picked && Array.prototype.some.call(job.options, function (o) { return o.value === picked; })) job.value = picked;
    else if (picked && moved && folder.value) {
      job.value = "";
      var space = row.querySelector("[data-step-space]");
      stepHint(row, folder.options[folder.selectedIndex].text + " has no job " + picked + " in " + space.options[space.selectedIndex].text + ".");
    }
    if (job.dropdown) job.dropdown();
  }

  // stepLine writes a card's head from its fields: its kind and the
  // step in one line, as the page drew it.
  function stepLine(row) {
    var kind = row.dataset.kind, line = "";
    var named = STEP_KINDS[kind] || STEP_KINDS.job;
    row.className = row.className.replace(/\bkind-\w+/, "kind-" + kind);
    row.querySelector("[data-step-kind]").textContent = named[0];
    setIcon(row.querySelector("[data-step-icon]"), named[1]);
    if (kind === "prompt") {
      line = row.querySelector("[data-step-prompt-text]").value.trim().split("\n")[0];
    } else if (kind === "script") {
      var cmd = row.querySelector("[data-step-script]").value.trim().split("\n")[0];
      var where = row.querySelector("[data-step-place]").value;
      line = cmd ? (where ? where + ": " : "") + cmd : "";
    } else if (kind === "summary") {
      var place = stepPlace(row);
      var at = place.dir ? place.folder + "/" + place.dir : place.folder;
      line = "of the steps before it, in " + (at === "" ? "the workspace root" : at === "internal" ? "the root" : at);
    } else if (kind === "check") {
      var markers = row.querySelector("[data-step-markers]").value.trim();
      line = markers ? "the steps go round again while the step before it writes " + markers : "";
    } else {
      var folder = row.querySelector("[data-step-folder]");
      if (kind === "workflow") {
        line = folder.options[folder.selectedIndex].text;
      } else if (folder.value) {
        var job = row.querySelector("[data-step-job]").value;
        var args = row.querySelector("[data-step-args]").value.trim();
        line = job ? folder.value + " / " + job + (args ? " " + args : "") : "";
      }
    }
    var head = row.querySelector("[data-step-line]");
    head.textContent = line || (kind === "prompt" ? "no prompt yet" : kind === "script" ? "no command yet" : kind === "check" ? "nothing to look for yet" : "no job picked yet");
    head.classList.toggle("unset", !line);
  }

  // stepFold opens a card on its fields, or folds it to its head.
  function stepFold(row, open) {
    row.classList.toggle("open", open);
    row.querySelector("[data-step-toggle]").setAttribute("aria-expanded", open ? "true" : "false");
    if (open) row.querySelectorAll("[data-step-prompt-text], [data-step-script]").forEach(fitText);
  }

  // fitText grows a prompt's field to its text, up to about 24 lines,
  // so a long prompt reads whole once its card opens.
  function fitText(text) {
    text.style.height = "";
    text.style.height = Math.min(text.scrollHeight + 2, 34 * 16) + "px";
  }

  // stepOff turns a step off, which a run skips, or back on; its menu
  // item says what a pick does next.
  function stepOff(row, off) {
    row.classList.toggle("off", off);
    row.toggleAttribute("data-off", off);
    var item = row.querySelector("[data-step-off]");
    item.querySelector("span").textContent = off ? "Enable" : "Disable";
    setIcon(item, off ? "play" : "stop");
  }

  // stepsChanged numbers the cards on the rail, enables the moves that
  // have somewhere to go, and shows the empty line without a step.
  function stepsChanged(form) {
    var rows = form.querySelectorAll("[data-step]");
    Array.prototype.forEach.call(rows, function (row, i) {
      row.querySelector("[data-step-num]").textContent = i + 1;
      row.querySelector("[data-step-grip]").setAttribute("aria-label", "Move step " + (i + 1) + " of " + rows.length);
      row.querySelector('[data-step-move="up"]').disabled = i === 0;
      row.querySelector('[data-step-move="down"]').disabled = i === rows.length - 1;
    });
    form.querySelector("[data-steps-empty]").hidden = rows.length > 0;
  }

  // stepSay tells a screen reader what a move or a change did.
  function stepSay(form, text) {
    var live = form.querySelector("[data-steps-live]");
    live.textContent = "";
    window.setTimeout(function () { live.textContent = text; }, 30);
  }

  // stepAdd puts a new card of a kind after the cards, or after the card
  // given, open; a command starts in the folder of the command before it.
  function stepAdd(form, kind, after) {
    var tpl = form.querySelector('[data-step-template="' + kind + '"]');
    if (!tpl) return null;
    var list = form.querySelector("[data-steps]");
    var row = tpl.content.firstElementChild.cloneNode(true);
    list.insertBefore(row, after ? after.nextElementSibling : null);
    row.querySelectorAll("select").forEach(enhanceSelect);
    if (kind === "job" && !after) {
      var commands = list.querySelectorAll('[data-step][data-kind="job"]');
      var prev = commands.length > 1 ? commands[commands.length - 2] : null;
      if (prev) {
        setValue(row.querySelector("[data-step-space]"), prev.querySelector("[data-step-space]").value);
        narrowSpace(row);
        setValue(row.querySelector("[data-step-folder]"), prev.querySelector("[data-step-folder]").value);
      }
    }
    narrowSpace(row);
    narrowStep(row);
    stepLine(row);
    stepsChanged(form);
    return row;
  }

  // setValue picks a value in a field, a select's dropdown with it.
  function setValue(field, value) {
    field.value = value;
    if (field.dropdown) field.dropdown();
  }

  // stepDuplicate copies a card, its fields and its state, under it.
  function stepDuplicate(form, row) {
    var copy = stepAdd(form, row.dataset.kind === "workflow" ? "job" : row.dataset.kind, row);
    if (!copy) return null;
    setValue(copy.querySelector("[data-step-space]"), row.querySelector("[data-step-space]").value);
    narrowSpace(copy);
    ["[data-step-folder]", "[data-step-prompt-text]", "[data-step-script]", "[data-step-place]", "[data-step-dir]", "[data-step-markers]", "[data-step-tries]"].forEach(function (sel) {
      var from = row.querySelector(sel), to = copy.querySelector(sel);
      if (from && to) setValue(to, from.value);
    });
    narrowStep(copy);
    ["[data-step-job]", "[data-step-args]"].forEach(function (sel) {
      var from = row.querySelector(sel), to = copy.querySelector(sel);
      if (from && to) setValue(to, from.value);
    });
    stepOff(copy, row.hasAttribute("data-off"));
    stepLine(copy);
    return copy;
  }

  // stepMove moves a card by delta places, and keeps the focus where it
  // was.
  function stepMove(form, row, delta) {
    var list = form.querySelector("[data-steps]");
    var focused = document.activeElement;
    if (delta < 0 && row.previousElementSibling) list.insertBefore(row, row.previousElementSibling);
    else if (delta > 0 && row.nextElementSibling) list.insertBefore(row.nextElementSibling, row);
    else return;
    stepsChanged(form);
    if (focused && row.contains(focused)) focused.focus();
    var rows = Array.prototype.indexOf.call(list.children, row);
    stepSay(form, "Step moved to " + (rows + 1) + " of " + list.children.length);
  }

  // stepProblem marks a card with what is wrong with it, and opens it;
  // no text clears it.
  function stepProblem(row, text) {
    var box = row.querySelector("[data-step-error]");
    box.textContent = text || "";
    box.hidden = !text;
    row.classList.toggle("invalid", !!text);
    if (text) stepFold(row, true);
  }

  // workflowValid checks the form before it goes: a name, a step, and
  // each card its folder and job, or its prompt; it marks what is
  // missing and says so on top.
  function workflowValid(form) {
    var first = null;
    form.querySelectorAll("[data-step]").forEach(function (row) {
      var kind = row.dataset.kind, problem = "";
      if (kind === "job") {
        var folder = row.querySelector("[data-step-folder]").value, job = row.querySelector("[data-step-job]").value;
        if (!folder) problem = "Pick a folder and its job, or a workflow.";
        else if (!job) problem = "Pick the job of " + folder + ".";
      } else if (kind === "prompt" && !row.querySelector("[data-step-prompt-text]").value.trim()) {
        problem = "Write the prompt Claude answers.";
      } else if (kind === "script") {
        if (!row.querySelector("[data-step-script]").value.trim()) problem = "Write the command the step runs.";
        else if (!row.querySelector("[data-step-place]").value) problem = "Pick the folder the command runs in.";
      } else if (kind === "check" && !row.querySelector("[data-step-markers]").value.trim()) {
        problem = "Write what the check looks for, as Next:.";
      }
      stepProblem(row, problem);
      if (problem && !first) first = row;
    });
    var name = form.querySelector('[name="name"]');
    var count = form.querySelectorAll("[data-step]").length;
    if (!name.value.trim()) {
      formError(form, "A workflow needs a name.");
      name.focus();
      return false;
    }
    if (!count) {
      formError(form, "Add a step: a workflow needs one to run.");
      return false;
    }
    if (first) {
      formError(form, "Step " + (Array.prototype.indexOf.call(first.parentNode.children, first) + 1) + " needs a look.");
      first.scrollIntoView({ block: "center" });
      return false;
    }
    return true;
  }

  // stepError puts an error of the API that names a step, "step 2: ..."
  // or "step 2, folder / job: ...", under that card. A sentence gets a
  // capital; one that names the step's folder and job before a colon
  // stays as it is, a folder being a path.
  function stepError(form, text) {
    var m = /^step (\d+)[,:]\s*(.*)$/i.exec(text);
    if (!m) return;
    var row = form.querySelectorAll("[data-step]")[parseInt(m[1], 10) - 1];
    if (!row) return;
    var problem = m[2];
    if (problem.indexOf(": ") < 0) problem = problem.charAt(0).toUpperCase() + problem.slice(1);
    stepProblem(row, problem);
    row.scrollIntoView({ block: "center" });
  }

  // A card folds to its head and back, and Fold all folds every card on
  // the page, its aria-pressed the state they share.
  document.addEventListener("click", function (event) {
    var all = event.target.closest("[data-cards-fold]");
    if (all) {
      var open = all.getAttribute("aria-pressed") !== "true";
      all.setAttribute("aria-pressed", open ? "true" : "false");
      all.textContent = open ? "Fold all" : "Expand all";
      document.querySelectorAll("[data-card-toggle]").forEach(function (toggle) {
        var card = toggle.closest(".wf-step");
        if (!card) return;
        card.classList.toggle("open", open);
        toggle.setAttribute("aria-expanded", open ? "true" : "false");
      });
      return;
    }
    var toggle = event.target.closest("[data-card-toggle]");
    if (!toggle) return;
    var card = toggle.closest(".wf-step");
    if (!card) return;
    var opened = !card.classList.contains("open");
    card.classList.toggle("open", opened);
    toggle.setAttribute("aria-expanded", opened ? "true" : "false");
  });

  // An integration form saves only a change: Save starts disabled, and
  // the card takes the accent border while a field differs from the page.
  document.querySelectorAll("form.integration-form").forEach(function (form) {
    var save = form.querySelector('button[type="submit"]');
    if (!save) return;
    var card = form.closest(".integration-step");
    var saved = new URLSearchParams(new FormData(form)).toString();
    function changed() {
      var dirty = new URLSearchParams(new FormData(form)).toString() !== saved;
      save.disabled = !dirty;
      if (card) card.classList.toggle("dirty", dirty);
    }
    form.addEventListener("input", changed);
    form.addEventListener("change", changed);
    changed();
  });

  document.querySelectorAll("form[data-workflow]").forEach(function (form) {
    var list = form.querySelector("[data-steps]");
    list.querySelectorAll("[data-step]").forEach(function (row) {
      narrowSpace(row);
      narrowStep(row);
      stepLine(row);
    });
    stepsChanged(form);

    form.addEventListener("change", function (event) {
      var row = event.target.closest("[data-step]");
      if (!row) return;
      var moved = event.target.matches("[data-step-space]");
      if (!moved) stepHint(row, "");
      if (moved) narrowSpace(row, true);
      if (moved || event.target.matches("[data-step-folder]")) narrowStep(row, moved);
      stepLine(row);
    });
    form.addEventListener("input", function (event) {
      var row = event.target.closest("[data-step]");
      if (!row) return;
      if (event.target.matches("[data-step-prompt-text], [data-step-script]")) fitText(event.target);
      if (row.classList.contains("invalid")) stepProblem(row, "");
      stepLine(row);
    });

    form.addEventListener("click", function (event) {
      var add = event.target.closest("[data-step-add]");
      if (add) {
        event.preventDefault();
        add.closest("details").removeAttribute("open");
        var fresh = stepAdd(form, add.dataset.stepAdd);
        if (!fresh) return;
        stepFold(fresh, true);
        var field = fresh.querySelector("[data-step-prompt-text], [data-step-script], .dd-button, input");
        if (field) field.focus();
        fresh.scrollIntoView({ block: "nearest" });
        stepSay(form, STEP_KINDS[add.dataset.stepAdd][0] + " step added");
        return;
      }
      var fold = event.target.closest("[data-steps-fold]");
      if (fold) {
        var open = fold.getAttribute("aria-pressed") !== "true";
        list.querySelectorAll("[data-step]").forEach(function (row) { stepFold(row, open); });
        fold.setAttribute("aria-pressed", open ? "true" : "false");
        fold.textContent = open ? "Fold all" : "Expand all";
        return;
      }
      var row = event.target.closest("[data-step]");
      if (!row) return;
      if (event.target.closest("[data-step-toggle]")) {
        stepFold(row, !row.classList.contains("open"));
        return;
      }
      var btn = event.target.closest("[data-step-move], [data-step-off], [data-step-duplicate], [data-step-remove]");
      if (!btn) return;
      event.preventDefault();
      if (btn.hasAttribute("data-step-move")) {
        stepMove(form, row, btn.dataset.stepMove === "up" ? -1 : 1);
        row.querySelector("[data-step-grip]").focus();
      } else if (btn.hasAttribute("data-step-off")) {
        stepOff(row, !row.hasAttribute("data-off"));
        stepSay(form, row.hasAttribute("data-off") ? "Step off: a run skips it" : "Step on");
      } else if (btn.hasAttribute("data-step-duplicate")) {
        var copy = stepDuplicate(form, row);
        if (copy) copy.querySelector("[data-step-toggle]").focus();
        stepSay(form, "Step duplicated");
      } else {
        var next = row.nextElementSibling || row.previousElementSibling;
        row.remove();
        stepsChanged(form);
        (next ? next.querySelector("[data-step-toggle]") : form.querySelector(".wf-add-menu summary")).focus();
        stepSay(form, "Step removed");
      }
    });

    // The grip takes the up and down arrows: the step moves one place.
    form.addEventListener("keydown", function (event) {
      var grip = event.target.closest && event.target.closest("[data-step-grip]");
      if (!grip || (event.key !== "ArrowUp" && event.key !== "ArrowDown")) return;
      event.preventDefault();
      stepMove(form, grip.closest("[data-step]"), event.key === "ArrowUp" ? -1 : 1);
      grip.focus();
    });

    // A drag by the grip moves the card under the pointer as it goes:
    // above the middle of a card, it goes before that card.
    var drag = null;
    list.addEventListener("pointerdown", function (event) {
      var grip = event.target.closest("[data-step-grip]");
      if (!grip || event.button !== 0) return;
      event.preventDefault();
      try {
        grip.setPointerCapture(event.pointerId);
      } catch (e) {
        // A pointer the browser does not track moves the card all the same.
      }
      drag = { row: grip.closest("[data-step]"), grip: grip };
      drag.row.classList.add("dragging");
      list.classList.add("sorting");
    });
    list.addEventListener("pointermove", function (event) {
      if (!drag) return;
      var before = null;
      var rows = list.querySelectorAll("[data-step]");
      for (var i = 0; i < rows.length; i++) {
        if (rows[i] === drag.row) continue;
        var box = rows[i].getBoundingClientRect();
        if (event.clientY < box.top + box.height / 2) {
          before = rows[i];
          break;
        }
      }
      if (before !== drag.row.nextElementSibling) {
        list.insertBefore(drag.row, before);
        stepsChanged(form);
      }
    });
    var drop = function () {
      if (!drag) return;
      drag.row.classList.remove("dragging");
      list.classList.remove("sorting");
      var at = Array.prototype.indexOf.call(list.children, drag.row);
      drag.grip.focus();
      drag = null;
      stepSay(form, "Step moved to " + (at + 1) + " of " + list.children.length);
    };
    list.addEventListener("pointerup", drop);
    list.addEventListener("pointercancel", drop);
  });

  // Move up and Move down on the Workspaces page: the workspace trades
  // places with its neighbour, and every workspace whose sort is not its
  // place in the new order gets it, which is the two of them once the
  // sorts are 0, 1, 2 and on.
  document.addEventListener("click", function (event) {
    var btn = event.target.closest("[data-workspace-move]");
    if (!btn) return;
    event.preventDefault();
    btn.disabled = true;
    api("GET", "/api/workspaces").then(function (res) {
      if (res.status >= 300) throw new Error(res.data.error || ("HTTP " + res.status));
      // The default workspace keeps its place, first; the rest swap.
      var list = res.data.workspaces.filter(function (ws) { return ws.folder !== "internal"; });
      var i = list.findIndex(function (ws) { return ws.folder === btn.dataset.folder; });
      var j = btn.dataset.workspaceMove === "up" ? i - 1 : i + 1;
      if (i < 0 || j < 0 || j >= list.length) return null;
      var moved = list[i];
      list[i] = list[j];
      list[j] = moved;
      return Promise.all(list.map(function (ws, sort) {
        if (ws.sort === sort) return null;
        return api("PUT", "/api/workspaces/" + encodeURIComponent(ws.folder), { title: ws.title, description: ws.description, sort: sort });
      }));
    }).then(function (results) {
      var failed = (results || []).find(function (res) { return res && res.status >= 300; });
      if (failed) throw new Error(failed.data.error || ("HTTP " + failed.status));
      next("reload", btn, "PUT");
    }).catch(function (err) {
      btn.disabled = false;
      fail(btn, err.message);
    });
  });

  // ------------------------------------------------------------ sort rows

  // A table whose rows the user orders: the Sidebar settings page.
  //
  // The same grip, the same pointer drag and the same arrow keys as a
  // workflow's steps, over table rows rather than cards. The order is
  // the DOM order and no row carries a number of its own, so nothing can
  // disagree with the order the form posts; sidebarBody reads both out
  // of the DOM when it submits.
  //
  // One Save at the bottom and nothing written until then, which is what
  // makes a change that goes wrong one reload away from the state before
  // it.

  // rowsChanged renumbers the rows after a move and says how many rows
  // differ from the order the page loaded with.
  function rowsChanged(table) {
    var rows = table.querySelectorAll("[data-row]");
    var moved = 0;
    Array.prototype.forEach.call(rows, function (row, i) {
      var num = row.querySelector("[data-row-num]");
      if (num) num.textContent = i + 1;
      var grip = row.querySelector("[data-row-grip]");
      if (grip) grip.setAttribute("aria-label", "Move " + rowName(row) + ", " + (i + 1) + " of " + rows.length);
      var up = row.querySelector('[data-row-move="up"]');
      var down = row.querySelector('[data-row-move="down"]');
      if (up) up.disabled = i === 0;
      if (down) down.disabled = i === rows.length - 1;
      if (row.dataset.rowWas === undefined) row.dataset.rowWas = String(i);
      if (row.dataset.rowWas !== String(i)) moved++;
    });
    rowsNote(table, moved);
  }

  // rowsNote says what Save would write, counting a moved row and a
  // switch the user turned, so the button is never the only feedback.
  function rowsNote(table, moved) {
    var form = table.closest("form");
    if (!form) return;
    var note = form.querySelector("[data-sidebar-changed]");
    if (!note) return;
    var toggled = 0;
    form.querySelectorAll("[data-row-shown]").forEach(function (box) {
      if (String(box.checked) !== box.dataset.rowShown) toggled++;
    });
    var parts = [];
    if (moved) parts.push(moved === 1 ? "1 row moved" : moved + " rows moved");
    if (toggled) parts.push(toggled === 1 ? "1 switch turned" : toggled + " switches turned");
    note.textContent = parts.length ? parts.join(", ") + " to save." : "No changes yet.";
  }

  // rowName is what a row is called, for the live region and the labels.
  function rowName(row) {
    var cell = row.querySelector(".key");
    return (cell ? cell.textContent : row.dataset.href || "the row").trim();
  }

  // rowSay writes a line to the form's live region, so a move made with
  // the keyboard is announced rather than only seen.
  function rowSay(table, text) {
    var form = table.closest("form");
    var live = form && form.querySelector("[data-rows-live]");
    if (live) live.textContent = text;
  }

  // rowMove moves a row one place and reports where it landed.
  function rowMove(table, row, delta) {
    var body = row.parentNode;
    var focused = document.activeElement;
    if (delta < 0 && row.previousElementSibling) body.insertBefore(row, row.previousElementSibling);
    else if (delta > 0 && row.nextElementSibling) body.insertBefore(row.nextElementSibling, row);
    else return;
    rowsChanged(table);
    if (focused && row.contains(focused)) focused.focus();
    var rows = table.querySelectorAll("[data-row]");
    var at = Array.prototype.indexOf.call(rows, row);
    rowSay(table, rowName(row) + " moved to " + (at + 1) + " of " + rows.length);
  }

  // sidebarBody is what the Sidebar form posts: the links in the order
  // the rows stand now, and whether each one is shown.
  function sidebarBody(form) {
    var items = [], shown = {};
    form.querySelectorAll("[data-row]").forEach(function (row) {
      var href = row.dataset.href;
      if (!href) return;
      items.push(href);
      var box = row.querySelector("[data-row-shown]");
      shown[href] = box ? box.checked : true;
    });
    return { items: items, shown: shown };
  }

  document.querySelectorAll("[data-sort-rows]").forEach(function (table) {
    rowsChanged(table);

    table.addEventListener("click", function (event) {
      var btn = event.target.closest("[data-row-move]");
      if (!btn) return;
      event.preventDefault();
      rowMove(table, btn.closest("[data-row]"), btn.dataset.rowMove === "up" ? -1 : 1);
    });

    // A switch turned changes what Save would write, and nothing else.
    table.addEventListener("change", function (event) {
      if (!event.target.matches("[data-row-shown]")) return;
      rowsChanged(table);
    });

    // The grip takes the up and down arrows: the row moves one place.
    table.addEventListener("keydown", function (event) {
      var grip = event.target.closest && event.target.closest("[data-row-grip]");
      if (!grip || (event.key !== "ArrowUp" && event.key !== "ArrowDown")) return;
      event.preventDefault();
      rowMove(table, grip.closest("[data-row]"), event.key === "ArrowUp" ? -1 : 1);
      grip.focus();
    });

    // A drag by the grip moves the row under the pointer as it goes:
    // above the middle of a row, it goes before that row.
    var drag = null;
    table.addEventListener("pointerdown", function (event) {
      var grip = event.target.closest("[data-row-grip]");
      if (!grip || event.button !== 0) return;
      event.preventDefault();
      try {
        grip.setPointerCapture(event.pointerId);
      } catch (e) {
        // A pointer the browser does not track moves the row all the same.
      }
      drag = { row: grip.closest("[data-row]"), grip: grip };
      drag.row.classList.add("dragging");
      table.classList.add("sorting");
    });
    table.addEventListener("pointermove", function (event) {
      if (!drag) return;
      var before = null;
      var rows = table.querySelectorAll("[data-row]");
      for (var i = 0; i < rows.length; i++) {
        if (rows[i] === drag.row) continue;
        var box = rows[i].getBoundingClientRect();
        if (event.clientY < box.top + box.height / 2) {
          before = rows[i];
          break;
        }
      }
      if (before !== drag.row.nextElementSibling) {
        drag.row.parentNode.insertBefore(drag.row, before);
        rowsChanged(table);
      }
    });
    var drop = function () {
      if (!drag) return;
      drag.row.classList.remove("dragging");
      table.classList.remove("sorting");
      var rows = table.querySelectorAll("[data-row]");
      var at = Array.prototype.indexOf.call(rows, drag.row);
      rowSay(table, rowName(drag.row) + " moved to " + (at + 1) + " of " + rows.length);
      drag.grip.focus();
      drag = null;
    };
    table.addEventListener("pointerup", drop);
    table.addEventListener("pointercancel", drop);
  });

  // The workflow page follows its topic; live says so, below. Any page
  // that follows a topic draws its changes and is never reloaded.
  var live = document.querySelector('[data-sse^="workflow:"]');
  var follows = document.querySelector("[data-sse]");

  // workflowInput asks for the input of a workflow with a prompt, in a
  // dialog: resolves to the text, empty for none, or null on Cancel.
  var inputDialog = document.getElementById("workflow-input-dialog");
  var inputResolve = null;
  function workflowInput(name) {
    if (!inputDialog || typeof inputDialog.showModal !== "function") return Promise.resolve("");
    var form = inputDialog.querySelector("form");
    form.reset();
    document.getElementById("workflow-input-title").textContent = "Run " + name;
    inputDialog.showModal();
    form.elements.input.focus();
    return new Promise(function (resolve) { inputResolve = resolve; });
  }
  if (inputDialog) {
    var inputForm = inputDialog.querySelector("form");
    var inputSettle = function (value) {
      var resolve = inputResolve;
      inputResolve = null;
      if (resolve) resolve(value);
    };
    inputForm.addEventListener("submit", function () { inputSettle(inputForm.elements.input.value.trim()); });
    inputForm.querySelector("[data-workflow-input-cancel]").addEventListener("click", function () { inputDialog.close(); });
    inputForm.elements.input.addEventListener("keydown", function (event) {
      if (event.key === "Enter" && (event.ctrlKey || event.metaKey)) {
        event.preventDefault();
        inputForm.requestSubmit();
      }
    });
    inputDialog.addEventListener("close", function () { inputSettle(null); });
  }

  document.addEventListener("click", function (event) {
    var btn = event.target.closest("[data-workflow-run], [data-workflow-stop]");
    if (!btn) return;
    event.preventDefault();
    var run = btn.hasAttribute("data-workflow-run");
    // A workflow with a prompt asks for its input first.
    var asked = run && btn.hasAttribute("data-workflow-prompt") ? workflowInput(btn.dataset.workflowPrompt) : Promise.resolve("");
    asked.then(function (input) {
      if (input === null) return;
      startOrStop(btn, run, input);
    });
  });

  function startOrStop(btn, run, input) {
    btn.disabled = true;
    var path = run
      ? "/api/workflows/" + encodeURIComponent(btn.dataset.workflowRun) + "/runs"
      : "/api/workflow-runs/" + encodeURIComponent(btn.dataset.workflowStop) + "/stop";
    api("POST", path, input ? { input: input } : undefined).then(function (res) {
      // A workflow already running answers 409; its page shows that run.
      if (res.status >= 300 && res.status !== 409) {
        btn.disabled = false;
        fail(btn, res);
        return;
      }
      // The workflow's own page hears of the run from its events and
      // draws it; elsewhere, go there.
      if (live) return;
      if (run) window.location.href = pageHref("/workflows/" + encodeURIComponent(btn.dataset.workflowRun));
      else window.location.reload();
    });
  }

  // The workflow page is drawn on from the events of its topic, no
  // fetch and no reload: `run` resets the pipeline to pending, swaps Run
  // for Stop and adds the run on top of the runs; `step` sets a step's
  // state and links it to its run; `done` ends the run.
  function el(tag, className, text) {
    var node = document.createElement(tag);
    if (className) node.className = className;
    if (text) node.textContent = text;
    return node;
  }

  // icon draws an icon of the theme's library; cls, besides ic, sets it off.
  function icon(name, cls) {
    var el = document.createElement("i");
    el.className = "ic ic-" + String(name).replace(/^i-/, "") + (cls ? " " + cls : "");
    el.setAttribute("aria-hidden", "true");
    return el;
  }

  // setIcon swaps the icon host draws, or the icon inside it, keeping its other classes.
  function setIcon(host, name) {
    if (!host) return;
    var el = host.classList.contains("ic") ? host : host.querySelector(".ic");
    if (!el) return;
    Array.prototype.slice.call(el.classList).forEach(function (cls) {
      if (cls.indexOf("ic-") === 0) el.classList.remove(cls);
    });
    el.classList.add("ic-" + String(name).replace(/^i-/, ""));
  }

  function stateSpan(state, message) {
    var span = el("span", "state");
    span.appendChild(el("i", "dot " + state));
    span.appendChild(document.createTextNode(state));
    if (message) {
      span.appendChild(document.createTextNode(" "));
      span.appendChild(el("span", "faint", message));
    }
    return span;
  }

  // pagedBack reports whether the page shows older runs, through a
  // cursor in its query: a run that starts belongs on the first page.
  function pagedBack() {
    var q = new URLSearchParams(location.search);
    return q.has("before") || q.has("after");
  }

  function workflowEvent(name, data) {
    var nodes = Array.prototype.slice.call(document.querySelectorAll("[data-pipeline] > [data-step]"));
    var latest = document.querySelector("[data-latest]");
    var runs = document.querySelector("[data-runs]");
    var actions = document.querySelector("[data-actions]");
    var row = runs && runs.querySelector('[data-run-id="' + data.run_id + '"]');

    if (name === "run") {
      nodes.forEach(function (node) {
        setStep(node, "pending", null, null);
        // A step that ran a workflow starts over: its chain comes with the run.
        var sub = node.querySelector(".pipeline.sub");
        if (sub) sub.innerHTML = "";
      });
      if (latest) {
        latest.innerHTML = "";
        latest.appendChild(document.createTextNode("Latest run "));
        latest.appendChild(stateSpan("running"));
        latest.appendChild(document.createTextNode(" just now by " + (data.user_name || "")));
      }
      // A page further down the runs leaves the new run to the first page.
      if (runs && !row && !pagedBack()) {
        var empty = runs.querySelector(".empty");
        if (empty) empty.remove();
        row = el("tr");
        row.dataset.runId = data.run_id;
        var page = location.pathname.replace(/\/$/, "") + "/runs/" + encodeURIComponent(data.run_id);
        var started = el("td", "key");
        started.dataset.result = "";
        var fold = el("span", "wf-fold");
        fold.setAttribute("aria-hidden", "true");
        started.appendChild(fold);
        var runLink = el("a");
        runLink.href = page;
        runLink.appendChild(el("i", "dot running"));
        runLink.appendChild(document.createTextNode("just now"));
        started.appendChild(runLink);
        var by = el("td");
        if (data.user_name) by.innerHTML = userHTML(data.user_name);
        by.dataset.label = "By";
        var steps = el("td");
        steps.dataset.label = "Steps";
        var chain = el("span", "chain");
        nodes.forEach(function (node, i) {
          if (i) chain.appendChild(el("span", "faint then"));
          var link = node.querySelector("a");
          var a = el("a", "nowrap");
          a.href = link.dataset.target || link.getAttribute("href");
          a.dataset.pos = i;
          a.appendChild(el("i", "dot pending"));
          if (link.querySelector(".ic")) a.appendChild(icon("i-flow", "lead"));
          a.appendChild(document.createTextNode(link.textContent.trim()));
          chain.appendChild(a);
        });
        steps.appendChild(chain);
        var view = el("td", "actions");
        var viewLink = el("a", "btn btn-sm", "View");
        viewLink.href = page;
        viewLink.dataset.workflowView = "";
        view.appendChild(viewLink);
        row.appendChild(started);
        row.appendChild(by);
        row.appendChild(steps);
        row.appendChild(view);
        runs.insertBefore(row, runs.firstChild);
      }
      if (actions) {
        var runBtn = actions.querySelector("[data-workflow-run]");
        if (runBtn) {
          runBtn.removeAttribute("data-workflow-run");
          runBtn.dataset.workflowStop = data.run_id;
          runBtn.className = "btn";
          runBtn.disabled = false;
          runBtn.innerHTML = "";
          runBtn.appendChild(icon("i-stop"));
          runBtn.appendChild(document.createTextNode("Stop"));
        }
      }
      return;
    }

    if (name === "step") {
      var node = nodes[data.position];
      var href = data.step_run_id ? mount() + "/runs/" + data.step_run_id : null;
      if (node) setStep(node, data.state, href, data.step_run_id || null);
      if (node && data.step_run_id) stepFrame(node, data.step_run_id, data.state === "running");
      if (node && data.workflow_ref && data.workflow_run_ref) subChain(node, data.workflow_ref, data.workflow_run_ref);
      // A window open on this page follows the workflow: as a step
      // starts, the window attaches to its run.
      if (data.state === "running" && data.step_run_id && session && dialog && dialog.open) attach(data.step_run_id);
      if (row) {
        var a = row.querySelector('[data-pos="' + data.position + '"]');
        if (a) {
          a.querySelector(".dot").className = "dot " + data.state;
          if (href) a.href = href;
        }
      }
      return;
    }

    if (name === "done") {
      if (session && dialog && dialog.open) {
        notice("The workflow ended: " + data.state + (data.message ? ", " + data.message : "") + ".", data.state === "ok" ? "" : "bad");
      }
      if (latest) {
        latest.innerHTML = "";
        latest.appendChild(document.createTextNode("Latest run "));
        latest.appendChild(stateSpan(data.state, data.message));
        latest.appendChild(document.createTextNode(" just now by " + (data.user_name || "")));
      }
      if (row) {
        var result = row.querySelector("[data-result]");
        var dot = result.querySelector(".dot");
        if (dot) {
          dot.className = "dot " + data.state;
          dot.title = data.state;
        }
        if (data.message && !result.querySelector(".wf-desc")) result.appendChild(el("small", "faint wf-desc", data.message));
        // An answer comes rendered from the page: the row again, with its
        // chevron, and the folded row under it.
        if (data.answer) answerRow(row, data.run_id);
        // A run that ended takes Summary in its menu, where the page
        // offers it.
        var cell = row.querySelector("td.actions");
        if (cell && runs.hasAttribute("data-summarize") && !cell.querySelector("[data-summary]")) {
          var heading = document.querySelector(".page-head h2");
          var page = location.pathname.replace(/\/$/, "") + "/runs/" + encodeURIComponent(data.run_id);
          var old = cell.querySelector("details.more-menu");
          if (old) old.remove();
          cell.insertAdjacentHTML("beforeend", menuHTML("Actions on the run of " + (heading ? heading.textContent : ""), [["Run", data.run_id, true]], [
            { icon: "file", label: "Open the run's page", href: page },
            { icon: "note", label: "Summary", attrs: { "data-summary": "/api/workflow-runs/" + encodeURIComponent(data.run_id) + "/summary", "data-summary-page": page, "data-summary-title": heading ? heading.textContent : "", title: "Claude's summary of every step's output" } }
          ]));
        }
      }
      if (actions) {
        var stopBtn = actions.querySelector("[data-workflow-stop]");
        if (stopBtn) {
          stopBtn.removeAttribute("data-workflow-stop");
          stopBtn.dataset.workflowRun = data.workflow_id;
          stopBtn.className = "btn btn-primary";
          stopBtn.disabled = false;
          stopBtn.innerHTML = "";
          stopBtn.appendChild(icon("i-play"));
          stopBtn.appendChild(document.createTextNode("Run"));
        }
      }
    }
  }

  // answerRow puts a run's row in again from the page once the run
  // ended with an answer: its chevron and the folded row of the answer,
  // which the server renders from markdown.
  function answerRow(row, id) {
    fetch(location.pathname + location.search, { credentials: "same-origin" }).then(function (res) { return res.text(); }).then(function (text) {
      var doc = new DOMParser().parseFromString(text, "text/html");
      var fresh = doc.querySelector('[data-run-id="' + id + '"]');
      var answer = doc.querySelector('[data-answer-of="' + id + '"]');
      if (!fresh || !answer || !row.isConnected || row.parentNode.querySelector('[data-answer-of="' + id + '"]')) return;
      row.replaceWith(fresh);
      fresh.after(answer);
    });
  }

  // A run's chevron in a list of runs unfolds its answer in the row
  // under it, and folds it again.
  document.addEventListener("click", function (event) {
    var button = event.target.closest("[data-answer-toggle]");
    if (!button) return;
    var body = document.getElementById(button.getAttribute("aria-controls"));
    if (!body) return;
    var open = button.getAttribute("aria-expanded") !== "true";
    button.setAttribute("aria-expanded", open ? "true" : "false");
    var label = open ? "Hide the answer" : "Show the answer";
    button.title = label;
    button.setAttribute("aria-label", label);
    body.hidden = !open;
  });

  // The count of changed files in the git line unfolds the table of the
  // checkout's status under the line, and folds it again.
  document.addEventListener("click", function (event) {
    var button = event.target.closest("[data-git-status]");
    if (!button) return;
    var body = document.getElementById(button.getAttribute("aria-controls"));
    if (!body) return;
    var open = button.getAttribute("aria-expanded") !== "true";
    button.setAttribute("aria-expanded", open ? "true" : "false");
    button.title = open ? "Hide the changed files" : "Show the changed files";
    body.hidden = !open;
  });

  // followThread puts a running workflow run's thread in again once the
  // workflow's topic says the run ended: data-follow names the workflow,
  // and the thread comes from the run's page, data-page, with its answer.
  function followThread(thread) {
    if (!window.EventSource || !thread.dataset.follow) return;
    var source = new EventSource("/api/sse/workflow:" + encodeURIComponent(thread.dataset.follow));
    source.addEventListener("done", function (event) {
      var data;
      try { data = JSON.parse(event.data); } catch (e) { return; }
      if (data.run_id !== thread.dataset.workflowThread) return;
      source.close();
      fetch(thread.dataset.page, { credentials: "same-origin" }).then(function (res) { return res.text(); }).then(function (text) {
        var fresh = new DOMParser().parseFromString(text, "text/html").querySelector('[data-workflow-thread="' + data.run_id + '"]');
        if (fresh && thread.isConnected) thread.replaceWith(fresh);
      });
    });
  }
  document.querySelectorAll("[data-workflow-thread][data-follow]").forEach(followThread);

  // subChain follows the workflow a step runs: its steps are drawn under
  // the step as its topic reports them, with their terminals, and a
  // window open on the page follows into them.
  var subSources = {};
  function subChain(node, workflowId, runId) {
    var sub = node.querySelector(".pipeline.sub");
    if (!sub) {
      sub = el("ol", "pipeline sub");
      node.querySelector(".what").appendChild(sub);
    }
    if (sub.dataset.sub !== runId) {
      sub.innerHTML = "";
      sub.dataset.sub = runId;
      sub.dataset.workflow = workflowId;
    }
    if (subSources[workflowId]) return;
    var source = new EventSource("/api/sse/workflow:" + encodeURIComponent(workflowId));
    subSources[workflowId] = source;
    source.addEventListener("step", function (event) {
      var data;
      try { data = JSON.parse(event.data); } catch (e) { return; }
      var list = document.querySelector('.pipeline.sub[data-sub="' + data.run_id + '"]');
      if (!list) return;
      var item = list.querySelector('[data-step="' + data.position + '"]');
      if (!item) {
        item = el("li", "node");
        item.dataset.step = data.position;
        var rail = el("span", "rail");
        rail.appendChild(el("i", "dot"));
        var what = el("div", "what");
        var a = el("a");
        if (data.workflow_ref) {
          a.href = pageHref("/workflows/" + data.workflow_ref);
          a.appendChild(icon("i-flow", "lead"));
          a.appendChild(document.createTextNode("workflow"));
        } else if (data.prompt) {
          var summary = data.kind === "summary";
          a.href = folderHref(data.folder);
          a.appendChild(icon(summary ? "i-summary" : "i-prompt"));
          a.appendChild(document.createTextNode((summary ? "summary in " : "prompt in ") + data.folder));
        } else {
          a.href = folderHref(data.folder) + "/" + data.job;
          a.textContent = data.folder + " / " + data.job;
        }
        var head = el("div", "step-head");
        head.appendChild(a);
        what.appendChild(head);
        what.appendChild(el("small"));
        item.appendChild(rail);
        item.appendChild(what);
        list.appendChild(item);
      }
      var href = data.step_run_id ? mount() + "/runs/" + data.step_run_id : null;
      setStep(item, data.state, href, data.step_run_id || null);
      if (data.step_run_id) stepFrame(item, data.step_run_id, data.state === "running");
      if (data.state === "running" && data.step_run_id && session && dialog && dialog.open) attach(data.step_run_id);
    });
  }

  // stepFrame puts the step's terminal under its name, with Expand on the
  // name's row: polled while the run goes, fetched once more when it
  // ended, when Expand goes if the screen shows the whole output.
  function stepFrame(node, runId, running) {
    var what = node.querySelector(":scope > .what");
    var head = what.querySelector(":scope > .step-head");
    var frame = what.querySelector(":scope > .frame");
    if (!frame) {
      frame = el("a", "frame");
      frame.setAttribute("role", "img");
      what.insertBefore(frame, what.querySelector(":scope > .pipeline.sub"));
    }
    var button = head.querySelector("[data-expand]");
    if (!button) {
      button = el("button", "btn btn-sm");
      button.type = "button";
      button.setAttribute("aria-expanded", "false");
      button.appendChild(icon("i-expand"));
      button.appendChild(el("span", "", "Expand"));
      head.appendChild(button);
    }
    button.dataset.expand = runId;
    frame.href = mount() + "/runs/" + runId;
    frame.dataset.attach = runId;
    if (running) {
      frame.dataset.frame = runId;
      watchFrames();
      return;
    }
    delete frame.dataset.frame;
    fetch(frameURL(runId, frame.dataset.all), { credentials: "same-origin" })
      .then(function (res) {
        var lines = res.ok && res.headers ? res.headers.get("X-Output-Lines") : null;
        if (res.ok && res.headers && res.headers.get("X-Output-Complete") === "true" && !frame.dataset.all) button.remove();
        else if (lines && !frame.dataset.all) {
          button.dataset.label = "Expand " + lines + " lines";
          button.querySelector("span").textContent = button.dataset.label;
        }
        return res.ok ? res.text() : null;
      })
      .then(function (svg) { if (svg) frame.innerHTML = svg; })
      .catch(function () {});
  }

  // setStep draws a pipeline node in a state, linked to its run when it
  // has one.
  function setStep(node, state, href, runId) {
    node.className = "node " + state;
    node.querySelector(".dot").className = "dot " + state;
    node.querySelector("small").textContent = state === "pending" ? "step " + (Number(node.dataset.step) + 1) : state;
    var a = node.querySelector("a");
    if (href) {
      a.href = href;
      a.dataset.runLink = runId;
    } else if (state === "pending" && a.dataset.runLink) {
      a.href = a.dataset.target || a.href;
      delete a.dataset.runLink;
    }
  }

  if (live && window.EventSource) {
    // Each link keeps where it pointed before a run, to point back to.
    document.querySelectorAll("[data-pipeline] [data-step] > .what > .step-head > a").forEach(function (a) {
      if (!a.dataset.attach) a.dataset.target = a.getAttribute("href");
    });
    // The workflows the steps run are followed too, for their chains.
    document.querySelectorAll("[data-pipeline] > [data-step] .pipeline.sub[data-workflow]").forEach(function (sub) {
      subChain(sub.closest("[data-step]"), sub.dataset.workflow, sub.dataset.sub);
    });
    // The colon between the topic's kind and its ID stays a colon: the
    // route reads the topic as the path has it.
    var source = new EventSource("/api/sse/" + live.dataset.sse.split(":").map(encodeURIComponent).join(":"));
    ["run", "step", "done"].forEach(function (name) {
      source.addEventListener(name, function (event) {
        var data;
        try { data = JSON.parse(event.data); } catch (e) { return; }
        workflowEvent(name, data);
      });
    });
  }

  // Show beside a file a folder's pipeline reads opens it, coloured, in
  // the source window, as large as the run window: one request, kept.
  var sourceDialog = document.getElementById("source-dialog");
  function openSource(title, html) {
    if (!sourceDialog) return;
    document.getElementById("source-title").textContent = title;
    document.getElementById("source-code").innerHTML = html;
    sourceDialog.showModal();
  }
  if (sourceDialog) {
    document.getElementById("source-close").addEventListener("click", function () { sourceDialog.close(); });
  }
  document.addEventListener("click", function (event) {
    var btn = event.target.closest("[data-source][data-file]");
    if (!btn) return;
    event.preventDefault();
    var title = btn.dataset.source + "/" + btn.dataset.file;
    if (btn.sourceHTML !== undefined) {
      openSource(title, btn.sourceHTML);
      return;
    }
    btn.disabled = true;
    api("GET", "/api/sources/" + btn.dataset.source.split("/").map(encodeURIComponent).join("/") + "?file=" + encodeURIComponent(btn.dataset.file))
      .then(function (res) {
        btn.disabled = false;
        if (res.status !== 200) {
          openSource(title, escapeHTML(res.data.error || ("HTTP " + res.status)));
          return;
        }
        btn.sourceHTML = res.data.html;
        openSource(title, btn.sourceHTML);
      });
  });

  // The preview window: a file of the artifact tree, an image scaled to
  // fit, a sound file in a player, an HTML page in a frame, markdown
  // rendered, or text, with a pick of the versions the runs wrote, or a
  // file of a checkout the same way, without versions. The link still
  // opens the file on its own with Ctrl or a middle click.
  var previewDialog = document.getElementById("preview-dialog");
  if (previewDialog) {
    var previewImage = document.getElementById("preview-image");
    var previewDoc = document.getElementById("preview-doc");
    var previewFrame = document.getElementById("preview-frame");
    var previewAudio = document.getElementById("preview-audio");
    var previewVersion = document.getElementById("preview-version");
    var previewEdit = document.getElementById("preview-edit");
    var previewSave = document.getElementById("preview-save");
    var previewCancel = document.getElementById("preview-cancel");
    var previewPush = document.getElementById("preview-push");
    var previewCommit = document.getElementById("preview-commit");
    // Whether this reader may write a file of the tree, which is what the
    // body says and what the API refuses whatever the body says.
    var edits = document.body.hasAttribute("data-artifact-edit");
    var fileEdits = document.body.hasAttribute("data-file-edit");
    var editing = null;
    var editingKind = "";
    var editingHref = "";
    var editingRel = "";
    var editingNew = false;
    var pushTarget = "";
    var previewPath = "";
    document.getElementById("preview-close").addEventListener("click", function () { previewDialog.close(); });
    previewDialog.addEventListener("close", function () {
      closeEditing();
      bare();
      previewPush.hidden = true;
      pushTarget = "";
    });

    var fileURL = function (rel, version) {
      return "/artifacts/files/" + rel.split("/").map(encodeURIComponent).join("/") + (version ? "?version=" + encodeURIComponent(version) : "");
    };
    var artifactWorkspace = document.body.dataset.workspaceId || "";
    var artifactWriteURL = function (rel) {
      return "/api" + fileURL(rel) + (artifactWorkspace ? "?workspace=" + encodeURIComponent(artifactWorkspace) : "");
    };
    // bare empties the window's body: a frame or a player left standing
    // keeps loading the file behind whatever opens next.
    // The image window zooms continuously: a pinch on a touch screen, a
    // wheel with Ctrl held on a trackpad, a tap for its own pixels and a
    // second tap to fit it, and a drag to move the part in the window.
    var zoom = null;
    var pointers = new Map();
    var drag = null;
    var pinch = null;
    var moved = false;

    var zoomBox = function () {
      return previewDialog.querySelector(".preview-body");
    };
    var imageScale = function () {
      var width = previewImage.naturalWidth;
      return width ? previewImage.getBoundingClientRect().width / width : 1;
    };
    // beginZoom measures the fitted size the window gave the image: every
    // gesture is a factor of that fit, and the fit is the smallest it goes.
    var beginZoom = function () {
      if (!previewImage.naturalWidth) {
        return false;
      }
      if (!zoom) {
        var fit = imageScale();
        if (!fit) {
          return false;
        }
        zoom = { scale: fit, min: fit, max: Math.max(1, fit) * 6 };
      }
      return true;
    };
    // zoomApply sizes the image to scale times its pixels and scrolls the
    // body, so the point under the fingers stays under them.
    var zoomApply = function (scale, anchorX, anchorY) {
      var body = zoomBox();
      var naturalW = previewImage.naturalWidth;
      var naturalH = previewImage.naturalHeight;
      if (!naturalW || !naturalH) {
        return;
      }
      var rect = previewImage.getBoundingClientRect();
      var box = body.getBoundingClientRect();
      var x = rect.width ? (anchorX - rect.left) / rect.width : 0.5;
      var y = rect.height ? (anchorY - rect.top) / rect.height : 0.5;
      var width = naturalW * scale;
      var height = naturalH * scale;
      var style = getComputedStyle(body);
      var padLeft = parseFloat(style.paddingLeft) || 0;
      var padRight = parseFloat(style.paddingRight) || 0;
      var padTop = parseFloat(style.paddingTop) || 0;
      var padBottom = parseFloat(style.paddingBottom) || 0;
      var roomW = body.clientWidth - padLeft - padRight;
      var roomH = body.clientHeight - padTop - padBottom;
      var over = width > roomW || height > roomH;
      previewDialog.classList.toggle("zoomed", over);
      previewImage.style.maxWidth = "none";
      previewImage.style.maxHeight = "none";
      previewImage.style.width = width + "px";
      previewImage.style.height = height + "px";
      var left = padLeft + Math.max(0, (roomW - width) / 2);
      var top = padTop + Math.max(0, (roomH - height) / 2);
      body.scrollLeft = left + x * width - (anchorX - box.left);
      body.scrollTop = top + y * height - (anchorY - box.top);
      zoom.scale = scale;
      previewImage.title = "Tap to fit the window";
    };
    var zoomFit = function () {
      var body = zoomBox();
      previewDialog.classList.remove("zoomed");
      previewImage.style.width = "";
      previewImage.style.height = "";
      previewImage.style.maxWidth = "";
      previewImage.style.maxHeight = "";
      previewImage.title = "Tap to zoom in";
      zoom = null;
      body.scrollLeft = 0;
      body.scrollTop = 0;
    };
    var toggleZoom = function (event) {
      if (!beginZoom()) {
        return;
      }
      if (zoom.scale > zoom.min + 0.01) {
        zoomFit();
        return;
      }
      zoomApply(Math.min(zoom.max, zoom.min < 0.95 ? 1 : 2), event.clientX, event.clientY);
    };
    var distance = function (a, b) {
      var dx = a.x - b.x;
      var dy = a.y - b.y;
      return Math.sqrt(dx * dx + dy * dy);
    };
    var midpoint = function (a, b) {
      return { x: (a.x + b.x) / 2, y: (a.y + b.y) / 2 };
    };
    previewImage.addEventListener("pointerdown", function (event) {
      if (previewImage.hidden || !beginZoom()) {
        return;
      }
      if (event.pointerType === "mouse" && event.button !== 0) {
        return;
      }
      pointers.set(event.pointerId, { x: event.clientX, y: event.clientY });
      previewImage.setPointerCapture(event.pointerId);
      if (pointers.size === 1) {
        var body = zoomBox();
        drag = { x: event.clientX, y: event.clientY, left: body.scrollLeft, top: body.scrollTop };
        pinch = null;
        moved = false;
      } else if (pointers.size === 2) {
        var pair = Array.from(pointers.values());
        pinch = { distance: distance(pair[0], pair[1]), scale: zoom.scale };
        drag = null;
        moved = true;
      }
    });
    previewImage.addEventListener("pointermove", function (event) {
      if (!pointers.has(event.pointerId)) {
        return;
      }
      pointers.set(event.pointerId, { x: event.clientX, y: event.clientY });
      if (pinch && pointers.size >= 2) {
        var pair = Array.from(pointers.values());
        var scale = pinch.scale * (distance(pair[0], pair[1]) / (pinch.distance || 1));
        scale = Math.min(zoom.max, Math.max(zoom.min, scale));
        var mid = midpoint(pair[0], pair[1]);
        zoomApply(scale, mid.x, mid.y);
        moved = true;
        return;
      }
      if (drag && pointers.size === 1) {
        var body = zoomBox();
        var dx = event.clientX - drag.x;
        var dy = event.clientY - drag.y;
        if (Math.abs(dx) > 3 || Math.abs(dy) > 3) {
          moved = true;
        }
        body.scrollLeft = drag.left - dx;
        body.scrollTop = drag.top - dy;
      }
    });
    var liftZoom = function (event) {
      if (!pointers.delete(event.pointerId)) {
        return;
      }
      if (pointers.size === 1 && pinch) {
        var only = Array.from(pointers.values())[0];
        var body = zoomBox();
        drag = { x: only.x, y: only.y, left: body.scrollLeft, top: body.scrollTop };
        pinch = null;
      } else if (pointers.size === 0) {
        drag = null;
        pinch = null;
      }
    };
    previewImage.addEventListener("pointerup", liftZoom);
    previewImage.addEventListener("pointercancel", liftZoom);
    previewImage.addEventListener("click", function (event) {
      if (moved) {
        moved = false;
        return;
      }
      toggleZoom(event);
    });
    previewImage.addEventListener("keydown", function (event) {
      if (event.key !== "Enter" && event.key !== " ") {
        return;
      }
      event.preventDefault();
      var rect = previewImage.getBoundingClientRect();
      toggleZoom({ clientX: rect.left + rect.width / 2, clientY: rect.top + rect.height / 2 });
    });
    previewImage.addEventListener("wheel", function (event) {
      if (!event.ctrlKey || !beginZoom()) {
        return;
      }
      event.preventDefault();
      var scale = zoom.scale * Math.exp(-event.deltaY * 0.002);
      zoomApply(Math.min(zoom.max, Math.max(zoom.min, scale)), event.clientX, event.clientY);
    }, { passive: false });
    var bare = function () {
      previewImage.hidden = true;
      previewImage.removeAttribute("src");
      previewImage.style.width = "";
      previewImage.style.height = "";
      previewImage.style.maxWidth = "";
      previewImage.style.maxHeight = "";
      previewDialog.classList.remove("zoomed");
      zoom = null;
      pointers.clear();
      drag = null;
      pinch = null;
      moved = false;
      previewDoc.hidden = true;
      previewDoc.innerHTML = "";
      previewFrame.hidden = true;
      previewFrame.removeAttribute("src");
      if (previewAudio) {
        previewAudio.hidden = true;
        previewAudio.pause();
        previewAudio.removeAttribute("src");
      }
    };
    var showImage = function (src) {
      bare();
      previewImage.hidden = false;
      previewImage.src = src;
      previewImage.title = "Tap to zoom in";
      previewImage.tabIndex = 0;
      previewImage.setAttribute("role", "button");
    };
    var showDoc = function (html, kind) {
      bare();
      previewDoc.hidden = false;
      previewDoc.className = "preview-doc " + kind;
      previewDoc.innerHTML = html;
    };
    // showFrame opens a page a run wrote as a page: the frame reads the
    // file from its own URL, which answers text/html under a sandbox, so
    // the markup renders without the page around it being reachable. The
    // markup is never put into this document - it is not ours.
    var showFrame = function (src) {
      bare();
      previewFrame.hidden = false;
      previewFrame.src = src;
    };
    // showAudio plays a sound file a run left: the player reads it from
    // its own URL, by byte range, and seeks in it without this page.
    var showAudio = function (src) {
      bare();
      previewAudio.hidden = false;
      previewAudio.src = src;
    };
    var previewLabel = document.getElementById("preview-label");
    var showView = function (view, src) {
      if (view.kind === "image") showImage(src);
      else if (view.kind === "audio" && previewAudio) showAudio(src);
      else if (view.kind === "page") showFrame(src);
      else if (view.kind === "markdown") showDoc(view.html, "markdown");
      else if (view.kind === "text") {
        var cut = view.truncated ? '<p class="faint">The first ' + escapeHTML(String(view.text.length)) + " characters of " +
          escapeHTML(String(view.byte_size)) + " bytes.</p>" : "";
        showDoc(cut + "<pre>" + (view.html || escapeHTML(view.text)) + "</pre>", "text");
      }
      else showDoc('<p class="faint">No preview for this file, ' + escapeHTML(view.content_type) + ".</p>", "text");
    };
    // previewActions carries a file's Run or Attach from its button in
    // the Jobs table into the window's foot; the window closes for the
    // run window to open.
    var previewActions = document.getElementById("preview-actions");
    previewActions.addEventListener("click", function (event) {
      if (event.target.closest("[data-run], [data-attach]")) previewDialog.close();
    });
    var showActions = function (href) {
      previewActions.innerHTML = "";
      var link = Array.prototype.find.call(document.querySelectorAll("a[data-file]"), function (a) {
        return a.getAttribute("href") === href;
      });
      var slot = link && Array.prototype.find.call(document.querySelectorAll(".cc-slot[data-path]"), function (el) {
        return el.dataset.path === link.dataset.file;
      });
      if (!slot) return;
      slot.querySelectorAll("[data-run], [data-attach]").forEach(function (btn) {
        var copy = btn.cloneNode(true);
        copy.className = btn.hasAttribute("data-run") ? "btn btn-primary" : "btn";
        copy.querySelectorAll("span").forEach(function (part) { part.remove(); });
        copy.appendChild(document.createTextNode(btn.hasAttribute("data-run") ? "Run" : "Attach"));
        previewActions.appendChild(copy);
      });
    };
    // openCheckout opens a file of a folder's checkout: its link is where
    // it opens on its own, and the API answers the same path.
    var openCheckout = function (href, rel, keepPush, edit) {
      closeEditing();
      if (!keepPush) {
        previewPush.hidden = true;
        pushTarget = "";
      }
      previewEdit.hidden = true;
      previewPath = href;
      previewLabel.textContent = "File";
      previewVersion.hidden = true;
      showActions(href);
      document.getElementById("preview-title").textContent = rel;
      showDoc('<p class="faint">Loading…</p>', "text");
      if (!previewDialog.open) previewDialog.showModal();
      api("GET", "/api" + href).then(function (res) {
        if (href !== previewPath) return;
        if (res.status !== 200) {
          showDoc('<p class="form-error">' + escapeHTML(res.data.error || ("HTTP " + res.status)) + "</p>", "text");
          return;
        }
        showView(res.data, href);
        previewEdit.hidden = !(fileEdits && (res.data.kind === "text" || res.data.kind === "markdown"));
        if (edit && !previewEdit.hidden) editCheckout(href, rel);
      });
    };
    var openFile = function (rel, version) {
      closeEditing();
      previewEdit.hidden = true;
      previewPush.hidden = true;
      previewPath = rel;
      previewLabel.textContent = "Artifact";
      previewActions.innerHTML = "";
      document.getElementById("preview-title").textContent = rel;
      showDoc('<p class="faint">Loading…</p>', "text");
      if (!previewDialog.open) previewDialog.showModal();
      api("GET", "/api" + fileURL(rel, version)).then(function (res) {
        if (rel !== previewPath) return;
        if (res.status !== 200) {
          showDoc('<p class="form-error">' + escapeHTML(res.data.error || ("HTTP " + res.status)) + "</p>", "text");
          return;
        }
        var view = res.data;
        previewVersion.innerHTML = view.versions.map(function (v, i) {
          var when = v.created_at ? new Date(v.created_at).toLocaleString() : v.commit.slice(0, 7);
          return '<option value="' + escapeHTML(v.commit) + '"' + (v.commit === view.version ? " selected" : "") + ">" +
            escapeHTML((i === 0 ? "latest · " : "") + when + " · " + (v.run_id ? v.folder + "/" + v.job : "by " + v.user_name)) + "</option>";
        }).join("");
        previewVersion.hidden = view.versions.length < 2;
        showView(view, fileURL(rel, view.version));
        // An older version opens read only: writing it back would be a
        // restore, which is not what the Edit of a window says.
        var latest = view.versions.length === 0 || view.versions[0].commit === view.version;
        previewEdit.hidden = !(edits && latest && (view.kind === "markdown" || view.kind === "text"));
      });
    };
    previewVersion.addEventListener("change", function () { openFile(previewPath, previewVersion.value); });

    // Editing a file of the tree, or of a checkout: the file opens in the
    // editor over the window's body, and Save puts it back at the same path.
    // A file dropped in lands beside it, in the directory the file is in.
    function closeEditing() {
      destroyEditors(previewDoc);
      previewDialog.classList.remove("editing");
      editing = null;
      editingKind = "";
      editingNew = false;
      previewSave.hidden = true;
      previewCancel.hidden = true;
      previewCommit.hidden = true;
      previewCommit.value = "";
    }

    // beginEditing opens a textarea in the window's body and answers it; a
    // named upload directory is where a dropped file lands.
    function beginEditing(rel, text, options, upload) {
      showDoc("", "editing");
      previewDialog.classList.add("editing");
      var area = document.createElement("textarea");
      area.setAttribute("data-markdown", "");
      area.setAttribute("aria-label", rel);
      if (upload !== undefined) area.dataset.upload = upload;
      area.value = text;
      previewDoc.appendChild(area);
      editing = area;
      editingRel = rel;
      mountEditor(area, options);
      previewEdit.hidden = true;
      previewSave.hidden = false;
      previewCancel.hidden = false;
      previewVersion.hidden = true;
      previewActions.innerHTML = "";
      // A file of a checkout is committed by the Save, so the message it is
      // committed with is written before the button is pressed.
      previewCommit.hidden = editingKind !== "checkout";
      previewCommit.value = "";
    }

    var editArtifact = function (rel) {
      fetch("/api" + fileURL(rel) + "?raw", { credentials: "same-origin" })
        .then(function (res) { return res.ok ? res.text() : Promise.reject(res.status); })
        .then(function (text) {
          if (rel !== previewPath) return;
          editingKind = "artifact";
          editingNew = false;
          editingHref = "";
          var dir = rel.indexOf("/") < 0 ? "" : rel.slice(0, rel.lastIndexOf("/"));
          beginEditing(
            rel,
            text,
            isMarkdownFile(rel)
              ? { toolbar: window.mdedit ? window.mdedit.TOOLBAR_FULL : false }
              : { code: true, language: fileLanguage(rel), toolbar: false, uploads: null },
            isMarkdownFile(rel) ? dir : undefined,
          );
        })
        .catch(function (status) { toast("The file did not open, HTTP " + status, "bad"); });
    };

    var saveArtifact = function (rel) {
      if (!editing) return;
      previewSave.disabled = true;
      fetch(artifactWriteURL(rel), {
        method: "PUT",
        credentials: "same-origin",
        headers: { "Content-Type": "text/markdown; charset=utf-8" },
        body: editing.value,
      }).then(function (res) {
        previewSave.disabled = false;
        if (!res.ok) {
          toast("The file was not written, HTTP " + res.status, "bad");
          return;
        }
        closeEditing();
        toast("Saved " + rel);
        openFile(rel, "");
      });
    };

    var startArtifactNew = function (rel) {
      closeEditing();
      previewPush.hidden = true;
      pushTarget = "";
      previewEdit.hidden = true;
      previewPath = rel;
      previewLabel.textContent = "Artifact";
      previewVersion.hidden = true;
      previewActions.innerHTML = "";
      document.getElementById("preview-title").textContent = rel;
      if (!previewDialog.open) previewDialog.showModal();
      editingKind = "artifact";
      editingHref = "";
      editingNew = true;
      var dir = rel.indexOf("/") < 0 ? "" : rel.slice(0, rel.lastIndexOf("/"));
      beginEditing(
        rel,
        "",
        isMarkdownFile(rel)
          ? { toolbar: window.mdedit ? window.mdedit.TOOLBAR_FULL : false }
          : { code: true, language: fileLanguage(rel), toolbar: false, uploads: null },
        isMarkdownFile(rel) ? dir : undefined,
      );
    };

    var startCheckoutNew = function (href, rel) {
      closeEditing();
      previewPush.hidden = true;
      pushTarget = "";
      previewEdit.hidden = true;
      previewPath = href;
      previewLabel.textContent = "File";
      previewVersion.hidden = true;
      previewActions.innerHTML = "";
      document.getElementById("preview-title").textContent = rel;
      if (!previewDialog.open) previewDialog.showModal();
      editingKind = "checkout";
      editingHref = href;
      editingNew = true;
      beginEditing(
        rel,
        "",
        isMarkdownFile(rel)
          ? { uploads: null, toolbar: window.mdedit ? window.mdedit.TOOLBAR_FULL : false }
          : { code: true, language: fileLanguage(rel), toolbar: false, uploads: null },
      );
    };

    // editCheckout opens a file of a folder's checkout: markdown keeps the
    // rich editor, everything else opens as source of the language its
    // extension names.
    var editCheckout = function (href, rel) {
      fetch("/api" + href + "?raw", { credentials: "same-origin" })
        .then(function (res) { return res.ok ? res.text() : Promise.reject(res.status); })
        .then(function (text) {
          if (href !== previewPath) return;
          editingKind = "checkout";
          editingNew = false;
          editingHref = href;
          beginEditing(
            rel,
            text,
            isMarkdownFile(rel)
              ? { uploads: null, toolbar: window.mdedit ? window.mdedit.TOOLBAR_FULL : false }
              : { code: true, language: fileLanguage(rel), toolbar: false, uploads: null },
          );
        })
        .catch(function (status) { toast("The file did not open, HTTP " + status, "bad"); });
    };

    // saveCheckout writes the file and commits it with the message the
    // reader wrote; Push is the action the saved window offers next. A
    // change is not saved without a message to describe it.
    var saveCheckout = function (href, rel) {
      if (!editing) return;
      var message = previewCommit.value.trim();
      if (!message) {
        toast("Write a commit message to save " + rel, "bad");
        previewCommit.focus();
        return;
      }
      previewSave.disabled = true;
      fetch("/api" + href, {
        method: "PUT",
        credentials: "same-origin",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ content: editing.value, message: message }),
      })
        .then(function (res) {
          return res.text().then(function (text) {
            var data = {};
            try { data = text ? JSON.parse(text) : {}; } catch (e) { data = { error: text }; }
            return { ok: res.ok, status: res.status, data: data };
          });
        })
        .then(function (answer) {
          previewSave.disabled = false;
          if (!answer.ok) {
            toast(answer.data.error || ("The file was not written, HTTP " + answer.status), "bad");
            return;
          }
          pushTarget = answer.data.committed ? (answer.data.folder || "") : "";
          if (answer.data.committed) {
            toast("Saved " + rel + ", committed " + String(answer.data.commit || "").slice(0, 7));
          } else {
            toast("Saved " + rel + ", nothing to commit");
          }
          previewPush.hidden = !pushTarget;
          closeEditing();
          openCheckout(href, rel, true);
        })
        .catch(function () {
          previewSave.disabled = false;
          toast("The file was not written", "bad");
        });
    };

    previewEdit.addEventListener("click", function () {
      var rel = document.getElementById("preview-title").textContent;
      if (previewLabel.textContent === "File") editCheckout(previewPath, rel);
      else editArtifact(previewPath);
    });
    previewSave.addEventListener("click", function () {
      if (editingKind === "checkout") saveCheckout(editingHref, editingRel);
      else saveArtifact(previewPath);
    });
    // Enter in the message field saves, as the button does.
    previewCommit.addEventListener("keydown", function (event) {
      if (event.key !== "Enter" || event.isComposing || editingKind !== "checkout") return;
      event.preventDefault();
      saveCheckout(editingHref, editingRel);
    });
    previewCancel.addEventListener("click", function () {
      var kind = editingKind;
      var href = editingHref;
      var rel = editingRel;
      var fresh = editingNew;
      closeEditing();
      if (fresh) previewDialog.close();
      else if (kind === "checkout" && href) openCheckout(href, rel);
      else if (kind === "artifact" && rel) openFile(rel, "");
    });
    previewPush.addEventListener("click", function () {
      if (!pushTarget) return;
      previewPush.disabled = true;
      api("POST", "/api/files/push", { folder: pushTarget }).then(function (res) {
        previewPush.disabled = false;
        if (res.status !== 200) {
          toast(res.data.error || ("Push failed, HTTP " + res.status), "bad");
          return;
        }
        toast("Pushed " + pushTarget);
        previewPush.hidden = true;
        pushTarget = "";
      });
    });

    document.addEventListener("click", function (event) {
      if (event.ctrlKey || event.metaKey || event.shiftKey || event.button !== 0) return;
      var editFile = event.target.closest("[data-edit-file]");
      if (editFile) {
        event.preventDefault();
        openCheckout(editFile.dataset.editFile, editFile.dataset.file, false, true);
        return;
      }
      var artifact = event.target.closest("a[data-artifact]");
      if (artifact) {
        event.preventDefault();
        openFile(artifact.dataset.artifact, artifact.dataset.version || "");
        return;
      }
      var checkout = event.target.closest("a[data-file]");
      if (!checkout) return;
      event.preventDefault();
      openCheckout(checkout.getAttribute("href"), checkout.dataset.file);
    });

    // File and folder actions: the same controls on the artifact tree and a
    // project checkout, with writes to a checkout committed from the dialog.
    function urlPath(path) {
      return path.split("/").map(encodeURIComponent).join("/");
    }

    function checkoutHref(folder, rel) {
      return "/files/" + urlPath(folder + (rel ? "/" + rel : ""));
    }

    function treePath(dir, name) {
      var left = String(dir || "").replace(/^\/+|\/+$/g, "");
      var right = String(name || "").replace(/^\/+|\/+$/g, "");
      if (left && right) return left + "/" + right;
      return right || left;
    }

    function reloadChange(text) {
      try { sessionStorage.setItem(toastKey, text); } catch (e) { /* no storage: no toast across the reload */ }
      window.location.reload();
    }

    function rejected(res) {
      return Promise.reject(new Error(errorText(res)));
    }

    function artifactUpload(dir, files) {
      var chain = Promise.resolve();
      files.forEach(function (file) {
        chain = chain.then(function () {
          if (file.size > 16 * 1024 * 1024) throw new Error(file.name + " is over 16 MiB");
          var rel = treePath(dir, file.name);
          return fetch(artifactWriteURL(rel), {
            method: "PUT",
            credentials: "same-origin",
            body: file,
          }).then(function (res) {
            if (res.ok) return;
            return res.text().then(function (text) {
              var data = {};
              try { data = text ? JSON.parse(text) : {}; } catch (e) { data = { error: text }; }
              throw new Error(data.error || ("HTTP " + res.status));
            });
          });
        });
      });
      return chain;
    }

    function checkoutUpload(folder, dir, file, message) {
      if (file.size > 16 * 1024 * 1024) return Promise.reject(new Error(file.name + " is over 16 MiB"));
      var rel = treePath(dir, file.name);
      return new Promise(function (resolve, reject) {
        var reader = new FileReader();
        reader.onerror = function () { reject(new Error("The file did not read")); };
        reader.onload = function () {
          var base64 = String(reader.result).split(",")[1] || "";
          api("PUT", "/api" + checkoutHref(folder, rel), { content_base64: base64, message: message }).then(function (res) {
            if (res.status >= 300) rejected(res).catch(reject);
            else resolve(res.data);
          }).catch(reject);
        };
        reader.readAsDataURL(file);
      });
    }

    document.addEventListener("click", function (event) {
      var btn = event.target.closest("[data-file-action]");
      if (!btn) return;
      event.preventDefault();
      var action = btn.dataset.fileAction;
      var tree = btn.dataset.tree;
      var folder = btn.dataset.folder || "";
      var dir = btn.dataset.dir || "";

      if (action === "new-file") {
        filePrompt({ title: "New file", ok: "Create", name: true, placeholder: "name.md" }).then(function (answer) {
          if (!answer) return;
          var rel = treePath(dir, answer.name);
          if (!rel) return;
          if (tree === "artifact") startArtifactNew(rel);
          else startCheckoutNew(checkoutHref(folder, rel), rel);
        });
        return;
      }

      if (action === "new-folder") {
        filePrompt({ title: "New folder", ok: "Create", name: true, placeholder: "folder" }).then(function (answer) {
          if (!answer) return;
          var rel = treePath(dir, answer.name);
          if (!rel) return;
          var path = tree === "artifact"
            ? "/api/artifacts/folders/" + urlPath(rel)
            : "/api/files/folders/" + urlPath(folder + "/" + rel);
          api("POST", path, {}).then(function (res) {
            if (res.status >= 300) {
              fail(btn, res);
              return;
            }
            reloadChange("Created folder " + rel);
          }).catch(function (err) { toast(err.message || "The folder was not created", "bad"); });
        });
        return;
      }

      if (action === "upload") {
        filePrompt({
          title: "Upload file",
          ok: "Upload",
          file: true,
          multiple: tree === "artifact",
          message: tree === "checkout",
          messagePlaceholder: "Describe the upload",
        }).then(function (answer) {
          if (!answer) return;
          var work = tree === "artifact"
            ? artifactUpload(dir, answer.files)
            : checkoutUpload(folder, dir, answer.files[0], answer.message);
          work.then(function () {
            reloadChange(tree === "artifact" ? "Uploaded file" : "Uploaded " + answer.files[0].name);
          }).catch(function (err) { toast(err.message || "The file was not uploaded", "bad"); });
        });
      }
    });

    document.addEventListener("click", function (event) {
      var btn = event.target.closest("[data-file-delete]");
      if (!btn) return;
      event.preventDefault();
      var folder = btn.dataset.folder || "";
      var rel = btn.dataset.path || "";
      var name = btn.dataset.name || rel;
      filePrompt({
        title: "Delete " + name,
        ok: "Delete",
        danger: true,
        message: true,
        messagePlaceholder: "Describe the deletion",
      }).then(function (answer) {
        if (!answer) return;
        api("DELETE", "/api" + checkoutHref(folder, rel), { message: answer.message }).then(function (res) {
          if (res.status >= 300) {
            fail(btn, res);
            return;
          }
          reloadChange("Deleted " + rel + (res.data.committed ? ", committed " + String(res.data.commit || "").slice(0, 7) : ""));
        }).catch(function (err) { toast(err.message || "The file was not deleted", "bad"); });
      });
    });

    // #file=<path> opens a file of the Files panel on load, so a preview
    // can be shared.
    var fileHash = /^#file=(.+)$/.exec(location.hash);
    if (fileHash) {
      var listed = Array.prototype.find.call(document.querySelectorAll("a[data-file]"), function (a) {
        return a.dataset.file === decodeURIComponent(fileHash[1]);
      });
      if (listed) openCheckout(listed.getAttribute("href"), listed.dataset.file);
    }
  }

  // View on a workflow run opens its pipeline in a window: the run's page,
  // fetched, its pipeline part shown. Ctrl or a middle click opens the
  // page itself.
  var pipelineDialog = document.getElementById("pipeline-dialog");
  if (pipelineDialog) {
    var pipelineBody = document.getElementById("pipeline-body");
    document.getElementById("pipeline-close").addEventListener("click", function () { pipelineDialog.close(); });
    pipelineDialog.addEventListener("close", function () { pipelineBody.innerHTML = ""; });
    document.addEventListener("click", function (event) {
      var link = event.target.closest("a[data-workflow-view]");
      if (!link || event.ctrlKey || event.metaKey || event.shiftKey || event.button !== 0) return;
      event.preventDefault();
      var href = link.getAttribute("href");
      var title = document.querySelector(".page-head h2");
      document.getElementById("pipeline-title").textContent = title ? title.textContent : "";
      document.getElementById("pipeline-page").setAttribute("href", href);
      pipelineBody.innerHTML = '<p class="faint">Loading…</p>';
      pipelineDialog.showModal();
      fetch(href, { credentials: "same-origin" }).then(function (res) { return res.text(); }).then(function (text) {
        var view = new DOMParser().parseFromString(text, "text/html").querySelector("[data-pipeline-view]");
        pipelineBody.innerHTML = view ? view.innerHTML : '<p class="form-error">The run is not there.</p>';
        pipelineBody.querySelectorAll("[data-workflow-thread][data-follow]").forEach(followThread);
      }).catch(function () {
        pipelineBody.innerHTML = '<p class="form-error">The run did not load.</p>';
      });
    });
  }

  // Summary on a run or a workflow run asks Claude for a summary of its
  // output, once: data-summary is the API route, which keeps it, and every
  // later ask returns what it kept; data-summary-page is the run's page.
  var summaryDialog = document.getElementById("summary-dialog");
  if (summaryDialog) {
    var summaryText = document.getElementById("summary-text");
    document.getElementById("summary-close").addEventListener("click", function () { summaryDialog.close(); });
    document.addEventListener("click", function (event) {
      var btn = event.target.closest("[data-summary]");
      if (!btn) return;
      event.preventDefault();
      var meta = document.getElementById("summary-meta");
      document.getElementById("summary-title").textContent = btn.dataset.summaryTitle || "";
      document.getElementById("summary-run").setAttribute("href", btn.dataset.summaryPage || "#");
      summaryText.innerHTML = '<p class="faint">Claude is reading the output…</p>';
      meta.textContent = "";
      summaryDialog.showModal();
      btn.disabled = true;
      api("POST", btn.dataset.summary, {}).then(function (res) {
        btn.disabled = false;
        if (res.status !== 200) {
          summaryText.innerHTML = '<p class="form-error">' + escapeHTML(res.data.error || ("HTTP " + res.status)) + "</p>";
          return;
        }
        var when = res.data.created_at ? new Date(res.data.created_at).toLocaleString() : "";
        summaryText.innerHTML = res.data.html;
        meta.textContent = (res.data.kept ? "Kept from " : "Written ") + when + " for " + res.data.user_name + ".";
      });
    });
  }

  // The markdown editor: mdedit over every field marked data-markdown. The
  // textarea stays under it holding what the form posts, so nothing else
  // here reads the field differently for being drawn over.
  //
  // A file pasted, dropped or picked uploads into the artifact tree under
  // the directory the nearest data-upload names - the page's own, off the
  // body, or the artifact window's - and lands in the text as the markdown
  // that draws it.
  var ARTIFACT_FILES = "/artifacts/files/";

  function artifactURL(rel) {
    return ARTIFACT_FILES + rel.split("/").map(encodeURIComponent).join("/");
  }

  // uploadName is a file's name as a step of the tree: the characters a path
  // of it may hold, and no leading dot, which the store refuses.
  function uploadName(file) {
    var name = String(file.name || "").toLowerCase().replace(/[^a-z0-9._-]+/g, "-").replace(/^[-.]+/, "");
    return name === "" ? "file" : name;
  }

  // uploadDir is the directory of the tree a field writes into, or null
  // where nothing says: the top of the tree is "" and uploads there.
  function uploadDir(area) {
    var named = area.closest("[data-upload]");
    return named ? named.dataset.upload : null;
  }

  // uploads is what a field sends a file with: the artifact API, which puts
  // the bytes at the path and answers the record it wrote.
  function uploads(dir) {
    return {
      endpoint: function (file) {
        var name = uploadName(file);
        return "/api" + artifactURL(dir === "" ? name : dir + "/" + name);
      },
      method: "PUT",
      encoding: "raw",
      // The tree takes any file a run may leave, so the field does too; the
      // API refuses one over 16 MiB and the editor refuses it before that.
      accept: [],
      maxBytes: 16 * 1024 * 1024,
      url: function (answer) { return artifactURL(answer.path || ""); },
    };
  }

  // fileExtension answers the extension a path ends in, lower case; a
  // dotfile is its whole name, since `.gitignore` carries none.
  function fileExtension(rel) {
    var base = String(rel).split("/").pop() || "";
    var at = base.lastIndexOf(".");
    return (at > 0 ? base.slice(at + 1) : base).toLowerCase();
  }

  // CODE_LANGUAGES is what code mode colours by; an extension not here
  // leaves the choice to the editor's keyword detection.
  var CODE_LANGUAGES = {
    yml: "yaml", yaml: "yaml", json: "json", toml: "toml",
    ini: "bash", conf: "bash", ".gitignore": "bash", dockerfile: "bash", makefile: "bash",
    sh: "bash", bash: "bash", zsh: "bash",
    js: "js", mjs: "js", cjs: "js", ts: "ts",
    css: "css", scss: "css", html: "html", htm: "html",
    go: "go", php: "php", py: "python", sql: "sql",
  };

  function fileLanguage(rel) {
    return CODE_LANGUAGES[fileExtension(rel)] || "";
  }

  function isMarkdownFile(rel) {
    var ext = fileExtension(rel);
    return ext === "md" || ext === "markdown";
  }

  // mountEditor draws the editor over a field and answers it, or null
  // where the bundle did not load, which leaves the textarea as it was.
  function mountEditor(area, extra) {
    if (area.mdeditor) return area.mdeditor;
    if (!window.mdedit) return null;
    var dir = uploadDir(area);
    var options = extra && typeof extra === "object" ? Object.assign({}, extra) : {};
    // The upload button is drawn where a directory is named: nothing says one
    // for a reader who may not write the tree.
    if (area.dataset.toolbar === "inline" && options.toolbar === undefined) {
      options.toolbar = dir === null ? window.mdedit.TOOLBAR_INLINE : window.mdedit.TOOLBAR_INLINE.concat("upload");
    }
    if (area.closest("form[data-send]") && options.enter === undefined) {
      options.enter = "submit";
    }
    if (dir !== null && options.uploads === undefined) options.uploads = uploads(dir);
    area.mdeditor = new window.mdedit.MarkdownEditor(area, options);
    return area.mdeditor;
  }

  function mountEditors(root) {
    (root || document).querySelectorAll("textarea[data-markdown]").forEach(mountEditor);
  }

  // destroyEditors drops the editors of a part of the page about to be
  // replaced. An editor listens on the document for the caret moving, which
  // outlives the markup it was drawn in; the list of users goes with it.
  function destroyEditors(root) {
    root.querySelectorAll("textarea[data-markdown]").forEach(function (area) {
      if (!area.mdeditor) return;
      if (mention.area === area) closeMentions();
      area.mdeditor.destroy();
      area.mdeditor = null;
    });
  }

  // syncEditors repaints the surfaces of a form whose fields were written
  // from outside - a reset, or a post clearing one - because writing the
  // textarea tells the editor drawn over it nothing.
  function syncEditors(root) {
    (root || document).querySelectorAll("textarea[data-markdown]").forEach(function (area) {
      if (area.mdeditor) area.mdeditor.refresh();
    });
  }

  // editorField answers the element a field's keys and input arrive on,
  // which is the surface where the editor is mounted.
  function editorField(area) {
    return area.mdeditor ? area.mdeditor.surface : area;
  }

  // writtenIn is a field's text and where the caret is in it, off the editor
  // where one is mounted and off the textarea where none is.
  function writtenIn(area) {
    if (!area.mdeditor) return { value: area.value, start: area.selectionStart, end: area.selectionEnd };
    var at = area.mdeditor.selection;
    return { value: area.mdeditor.value, start: at.start, end: at.end };
  }

  // fieldOf answers the field an event landed in: the textarea itself, or
  // the one under the surface the editor drew over it.
  function fieldOf(target) {
    if (!target || !target.closest) return null;
    var surface = target.closest(".mdedit");
    var area = surface ? surface.querySelector("textarea[data-markdown]") : target.closest("textarea");
    return area || null;
  }

  mountEditors(document);

  // Notes: a form posts a note or a reply, and the list follows the notes
  // topic, fetched again when a note arrives or changes. A reply form
  // being written keeps its text.
  var notesList = document.querySelector("[data-notes]");
  // The list's own address, which stays put while a thread opens over it.
  var notesURL = location.pathname + location.search;

  function refreshNotes() {
    if (!notesList) return Promise.resolve();
    return fetch(notesURL, { credentials: "same-origin" })
      .then(function (res) { return res.text(); })
      .then(function (text) {
        var fresh = new DOMParser().parseFromString(text, "text/html").querySelector("[data-notes]");
        if (!fresh) return;
        var drafts = {};
        notesList.querySelectorAll("form[data-parent]").forEach(function (form) {
          var value = form.elements.body.value;
          if (value) drafts[form.dataset.parent] = value;
        });
        destroyEditors(notesList);
        notesList.innerHTML = fresh.innerHTML;
        // A hidden box, a running run's, shows once a thread comes.
        var box = notesList.closest(".promptbox");
        if (box && box.hidden && notesList.children.length) box.hidden = false;
        Object.keys(drafts).forEach(function (parent) {
          var form = notesList.querySelector('form[data-parent="' + parent + '"]');
          if (!form) return;
          form.elements.body.value = drafts[parent];
          form.closest("details").open = true;
        });
        mountEditors(notesList);
        mentionFields(notesList);
        chatRead();
        // The list the fetch drew names no thread of its own: a page that
        // swaps panes marks the row it shows.
        document.dispatchEvent(new CustomEvent("taskui:notes"));
      });
  }
  // --------------------------------------------------------- one send path

  // composerPayload is a composer's fields as the API reads them: the place
  // field, where it offers one, names the folder and the directory in one.
  function composerPayload(form) {
    var out = {};
    ["parent", "channel", "folder", "dir", "run", "area", "origin", "agent", "user", "audio", "spoken"].forEach(function (name) {
      var field = form.elements[name];
      if (field && field.value) out[name] = field.value;
    });
    var place = form.elements.place;
    if (place && !place.closest("[hidden]") && place.value.trim()) {
      var at = place.value.trim().replace(/^\/+|\/+$/g, "").split("/");
      out.folder = at.shift();
      out.dir = at.join("/");
    }
    return out;
  }

  function composerMode(form) {
    return form.dataset.send || "note";
  }

  // Enter sends a message and Shift+Enter writes a new line, as every chat
  // box does; a composing input keeps its Enter for the candidate list.
  document.addEventListener("keydown", function (event) {
    if (event.key !== "Enter" || event.shiftKey || event.isComposing || event.ctrlKey || event.metaKey) return;
    var area = event.target.closest("form[data-send] textarea");
    if (!area) return;
    event.preventDefault();
    area.closest("form").requestSubmit();
  }, true);

  document.addEventListener("submit", function (event) {
    var form = event.target.closest("form[data-send]");
    if (!form) return;
    event.preventDefault();
    var mode = composerMode(form);
    var body = form.elements.body ? form.elements.body.value.trim() : "";
    if (!body) return;
    var button = form.querySelector("button[type=submit]");
    var payload = composerPayload(form);
    var url = "/api/threads";
    if (mode === "ask") {
      payload.prompt = body;
      url = form.dataset.sendUrl || "/api/prompts";
    } else {
      payload.body = body;
      payload.parent_id = payload.parent || "";
      if (mode === "note") payload.kind = "note";
      delete payload.agent;
      delete payload.parent;
    }
    if (button) button.disabled = true;
    formError(form, "");
    api("POST", url, payload).then(function (res) {
      if (button) button.disabled = false;
      if (res.status >= 300) {
        fail(form, res);
        return;
      }
      form.elements.body.value = "";
      syncEditors(form);
      if (form.elements.body.hasAttribute("data-mentions")) paintMentions(form.elements.body);
      var inPane = !!form.closest("[data-thread-pane]");
      var parent = payload.parent_id || payload.parent || "";
      if (inPane && parent) {
        document.dispatchEvent(new CustomEvent("taskui:pane", { detail: { id: parent } }));
      } else if (inPane && res.data && res.data.id) {
        document.dispatchEvent(new CustomEvent("taskui:thread", { detail: { id: res.data.id } }));
      } else if (form.dataset.next) {
        window.location.assign(filled(form.dataset.next, res.data));
        return;
      }
      refreshNotes();
    }).catch(function (err) {
      if (button) button.disabled = false;
      formError(form, err.message);
    });
  });

  // A chat thread is read when its page opens or a message lands on it.
  function chatRead() {
    var chatThread = document.querySelector("[data-chat-thread]");
    if (!chatThread) return;
    api("POST", "/api/threads/" + encodeURIComponent(chatThread.dataset.chatThread) + "/read").then(function () {
      if (window.taskUI.bell) window.taskUI.bell.refresh();
    });
  }
  chatRead();

  // The new-thread microphone drafts a prompt: the words and the clip come
  // back together, and the reader edits either before Send.
  document.addEventListener("click", function (event) {
    var button = event.target.closest("[data-voice-draft]");
    if (!button) return;
    event.preventDefault();
    var form = button.closest("form[data-send]");
    if (!form || !window.taskUI.voice || !window.taskUI.voice.draft) return;
    window.taskUI.voice.draft(function (res) {
      var body = form.elements.body;
      if (body && res.text) {
        body.value = res.text;
        if (body.mdeditor) body.mdeditor.value = res.text;
        body.dispatchEvent(new Event("input", { bubbles: true }));
        syncEditors(form);
      }
      var spoken = form.querySelector("input[name=spoken]");
      if (!spoken) {
        spoken = document.createElement("input");
        spoken.type = "hidden";
        spoken.name = "spoken";
        form.appendChild(spoken);
      }
      spoken.value = res.text || "";
      if (!res.audio) return;
      var audio = form.querySelector("input[name=audio]");
      if (!audio) {
        audio = document.createElement("input");
        audio.type = "hidden";
        audio.name = "audio";
        form.appendChild(audio);
      }
      audio.value = res.audio;
    }, button);
  });
  // ------------------------------------------------------- forms in a note

  // An ```ask fence of a note's body draws a form whose one button starts
  // a run. Each field names its key, its component and its when, so the
  // next choice reveals what it names without a round trip. The run goes
  // to /api/runs for a form that names a job and to /api/prompts for one
  // that names a prompt.

  // runFormFields is the fields of a form in document order, the hidden
  // inputs among them.
  function runFormFields(form) {
    return Array.prototype.slice.call(form.querySelectorAll("[data-key]"));
  }

  // runFormValue is what one field holds: a box as the word form.Bind
  // writes, a multi as its checked values joined with ", ", anything else
  // as its control's value.
  function runFormValue(field) {
    if (field.dataset.component === "hidden") return field.value;
    var boxes = Array.prototype.slice.call(field.querySelectorAll("input[type=checkbox]"));
    if (field.dataset.component === "bool") return boxes.length && boxes[0].checked ? "true" : "false";
    if (field.dataset.component === "multi" || field.dataset.component === "checklist") {
      return boxes.filter(function (box) { return box.checked; }).map(function (box) { return box.value; }).join(", ");
    }
    var radios = Array.prototype.slice.call(field.querySelectorAll("input[type=radio]"));
    if (radios.length) {
      var on = radios.filter(function (radio) { return radio.checked; })[0];
      return on ? on.value : "";
    }
    var control = field.querySelector("input, select, textarea");
    return control ? control.value : "";
  }

  // runFormShow draws the fields the values show, which is
  // (*form.Form).Visible: a field with a when shows where the field it
  // names is shown and holds that value, and one under a hidden field
  // stays hidden.
  function runFormShow(form) {
    var shown = {}, held = {};
    runFormFields(form).forEach(function (field) {
      var when = field.dataset.when || "", at = when.indexOf("=");
      var key = at < 0 ? when : when.slice(0, at), value = at < 0 ? "" : when.slice(at + 1);
      if (when && (!shown[key] || held[key] !== value)) {
        field.hidden = true;
        return;
      }
      field.hidden = false;
      shown[field.dataset.key] = true;
      held[field.dataset.key] = runFormValue(field).trim();
    });
  }

  // runFormValues is the value of every field the form shows, by its key.
  function runFormValues(form) {
    var out = {};
    runFormFields(form).forEach(function (field) {
      if (field.hidden) return;
      out[field.dataset.key] = runFormValue(field).trim();
      var free = field.querySelector("[data-free-text]");
      if (free) out[field.dataset.key + ".text"] = free.value.trim();
    });
    return out;
  }

  // runFormMissing names the first shown field that is required and empty,
  // "" when every one of them holds something. data-required is the field's
  // own, because the browser validates neither a box nor a hidden input.
  function runFormMissing(form) {
    var empty = "";
    runFormFields(form).some(function (field) {
      if (field.hidden || !field.hasAttribute("data-required") || runFormValue(field).trim() !== "") return false;
      empty = (field.dataset.key || "") + " needs a value";
      var control = field.querySelector("input, select, textarea");
      if (control) control.focus();
      return true;
    });
    return empty;
  }

  // runFormPrompt fills a prompt's {{key}} placeholders from the values,
  // "" for a field with none, as (*form.Form).Render fills them.
  function runFormPrompt(text, values) {
    return text.replace(/\{\{([^{}]*)\}\}/g, function (_, name) {
      var value = values[name.trim()];
      return value === undefined ? "" : value;
    });
  }

  // runFormSays writes what the form is doing beside its button.
  function runFormSays(form, text) {
    var line = form.querySelector(".form-state");
    if (line) line.textContent = text;
  }

  // runFormClose replaces the form with the link to what it started.
  function runFormClose(form, href, label) {
    var done = document.createElement("p");
    done.className = "faint form-started";
    done.innerHTML = 'Started <a href="' + escapeHTML(href) + '">' + escapeHTML(label) + "</a>";
    form.replaceWith(done);
    return done;
  }

  // runFormRun starts the job the form names and leaves the link to the run.
  // The values the form shows are the run's arguments, in the order the
  // fields are declared: a job form that collects nothing passes nothing.
  function runFormRun(form, button, values) {
    var args = runFormFields(form).filter(function (field) { return !field.hidden; })
      .map(function (field) { return values[field.dataset.key]; })
      .filter(function (value) { return value !== undefined && value !== ""; });
    var body = { folder: form.dataset.folder || "", dir: form.dataset.dir || "", job: form.dataset.job, args: args, cols: 120, rows: 30 };
    return api("POST", "/api/runs", body).then(function (res) {
      button.disabled = false;
      if (res.status >= 300) {
        runFormSays(form, errorText(res));
        return;
      }
      runFormClose(form, mount() + "/runs/" + encodeURIComponent(res.data.id), "run " + res.data.id.slice(0, 8));
    });
  }

  // runFormAsk puts the form's prompt to Claude and leaves the link to the
  // thread it opened; the run starts behind the note, so the link becomes
  // the run's once the thread names one.
  function runFormAsk(form, button, values) {
    var place = { folder: form.dataset.folder || "", dir: form.dataset.dir || "" };
    var body = { folder: place.folder, dir: place.dir, prompt: runFormPrompt(form.dataset.prompt || "", values) };
    var pick = form.querySelector("[name=agent]");
    if (pick && pick.value) body.agent = pick.value;
    body.origin = form.dataset.origin || (place.folder === "_" ? "workspace" : "folder");
    return api("POST", "/api/prompts", body).then(function (res) {
      button.disabled = false;
      if (res.status >= 300) {
        runFormSays(form, errorText(res));
        return;
      }
      window.location.assign(pageHref("/threads/" + encodeURIComponent(res.data.id)));
    });
  }

  document.addEventListener("change", function (event) {
    var form = event.target.closest("form[data-run-form]");
    if (!form) return;
    runFormShow(form);
    if (form.hasAttribute("data-compose")) runFormFill(form);
  });
  document.addEventListener("input", function (event) {
    var form = event.target.closest("form[data-run-form]");
    if (!form) return;
    runFormShow(form);
    if (form.hasAttribute("data-compose")) runFormFill(form);
  });

  // ------------------------------------------------- ask forms fill replies

  // runFormReply is the reply box of the pane an ask-only form stands in.
  function runFormReply(form) {
    var pane = form.closest("[data-thread-pane]");
    return pane ? pane.querySelector("form[data-send] textarea[name=body]") : null;
  }

  // composeForms marks a pane's ask-only forms so their answers fill its reply.
  function composeForms(root) {
    var scope = root && root.querySelectorAll ? root : document;
    scope.querySelectorAll("form[data-run-form]:not([data-job])").forEach(function (form) {
      if (form.hasAttribute("data-compose") || !runFormReply(form)) return;
      form.setAttribute("data-compose", "");
      var note = form.querySelector(".form-note");
      if (note) note.hidden = true;
      var button = form.querySelector(".form-foot button[type=submit]");
      if (button) button.textContent = "Use answers";
      runFormSays(form, "Your answers fill the reply below.");
    });
  }

  // runFormOption is the label a reader ticked, without its badge or rationale.
  function runFormOption(box) {
    var span = box.parentElement.querySelector("span");
    return span ? span.textContent.trim() : box.value;
  }

  // runFormAnswerText is one field's answer as the reply writes it.
  function runFormAnswerText(field) {
    var text = "", boxes, control;
    if (field.dataset.component === "bool") {
      boxes = field.querySelectorAll("input[type=checkbox]");
      text = boxes.length && boxes[0].checked ? "yes" : "no";
    } else if (field.dataset.component === "multi" || field.dataset.component === "checklist") {
      text = Array.prototype.slice.call(field.querySelectorAll("input[type=checkbox]"))
        .filter(function (box) { return box.checked; }).map(runFormOption).join(", ");
    } else if (field.querySelector("input[type=radio]")) {
      var on = Array.prototype.slice.call(field.querySelectorAll("input[type=radio]"))
        .filter(function (radio) { return radio.checked; })[0];
      text = on ? runFormOption(on) : "";
    } else {
      control = field.querySelector("select, input, textarea");
      if (control && control.tagName === "SELECT" && control.selectedOptions[0]) text = control.selectedOptions[0].textContent;
      else if (control) text = control.value;
    }
    text = text.trim();
    var free = field.querySelector("[data-free-text]");
    if (free && free.value.trim()) text = text ? text + " (" + free.value.trim() + ")" : free.value.trim();
    return text;
  }

  // runFormLabel is the name a field's answer is written under.
  function runFormLabel(field) {
    var label = field.querySelector(".label");
    if (label) return label.textContent.trim();
    var check = field.querySelector("label.check");
    return check ? check.textContent.trim() : field.dataset.key || "";
  }

  // runFormCompose writes the answers of the fields the form shows as markdown.
  function runFormCompose(form) {
    var lines = [];
    runFormFields(form).forEach(function (field) {
      if (field.hidden || field.dataset.component === "hidden") return;
      var answer = runFormAnswerText(field), label = runFormLabel(field);
      if (!answer || !label) return;
      lines.push("- " + label + ": " + answer);
    });
    if (!lines.length) return "";
    var title = form.querySelector(".form-title");
    return "**" + (title ? title.textContent.trim() : "Answers") + "**\n\n" + lines.join("\n") + "\n";
  }

  // runFormFill writes the form's answers into the reply its pane posts.
  function runFormFill(form) {
    var area = runFormReply(form);
    if (!area) return null;
    var text = runFormCompose(form);
    area.value = text;
    if (area.mdeditor) area.mdeditor.value = text;
    area.dispatchEvent(new Event("input", { bubbles: true }));
    return area;
  }
  // runFormAnswer submits an ask to its sink, which writes the record and
  // resumes the agent, and leaves the link to what it started.
  function runFormAnswer(form, button, values) {
    var body = { note: form.dataset.note, block: Number(form.dataset.block || 0), values: values };
    var note = form.querySelector("[name=general_note]");
    if (note && note.value.trim()) body.note_text = note.value.trim();
    return api("POST", "/api/forms/submit", body).then(function (res) {
      button.disabled = false;
      if (res.status >= 300) {
        runFormSays(form, errorText(res));
        return;
      }
      if (res.data.run) {
        runFormClose(form, mount() + "/runs/" + encodeURIComponent(res.data.run.id), "run " + res.data.run.id.slice(0, 8));
        return;
      }
      if (res.data.note && res.data.note.id) {
        runFormClose(form, pageHref("/threads/" + encodeURIComponent(res.data.note.id)), "the agent's answer");
        return;
      }
      runFormSays(form, "Submitted.");
      form.reset();
    });
  }

  document.addEventListener("submit", function (event) {
    var form = event.target.closest("form[data-run-form]");
    if (!form) return;
    event.preventDefault();
    if (form.hasAttribute("data-compose")) {
      var area = runFormFill(form);
      if (area) editorField(area).focus();
      return;
    }
    var missing = runFormMissing(form);
    if (missing) {
      runFormSays(form, missing);
      return;
    }
    var button = form.querySelector("button[type=submit]");
    var values = runFormValues(form);
    button.disabled = true;
    runFormSays(form, "starting");
    if (form.dataset.note) runFormAnswer(form, button, values);
    else if (form.dataset.job) runFormRun(form, button, values);
    else runFormAsk(form, button, values);
  });

  // Ctrl+Enter is read before the editor sees it: Enter in a drawn
  // surface writes a line.
  document.addEventListener("keydown", function (event) {
    var area = fieldOf(event.target);
    if (!area) return;
    var posts = area.closest("form[data-send]");
    if (!posts || event.key !== "Enter" || !(event.ctrlKey || event.metaKey)) return;
    event.preventDefault();
    posts.requestSubmit();
  }, true);
  // A note's field, data-mentions, lists the users whose name follows an
  // @ as model.Mentions reads one, and draws a mention of a user in the
  // colour of a link on a layer behind its clear text. The list opens
  // under the caret: up and down move, Enter or Tab takes a name, Esc
  // closes it.
  var mentionAt = /(?:^|[\s(\[{,;])@([A-Za-z0-9._-]*)$/;
  // A colon and a character other than a space after the name make a
  // job ID, @host:dev1, no mention, as model.Mentions reads it.
  var mentionAll = /(^|[\s(\[{,;])@([A-Za-z0-9][A-Za-z0-9._-]*)(?![A-Za-z0-9._-]|:\S)/g;
  var mentionCopy = ["boxSizing", "width", "fontFamily", "fontSize", "fontWeight", "fontStyle", "lineHeight", "letterSpacing", "wordSpacing", "tabSize", "textIndent", "textTransform",
    "paddingTop", "paddingRight", "paddingBottom", "paddingLeft", "borderTopWidth", "borderRightWidth", "borderBottomWidth", "borderLeftWidth", "borderStyle", "borderRadius"];
  var mention = { list: null, area: null, start: 0, names: [], at: 0 };

  function knownUser(name) {
    return Object.prototype.hasOwnProperty.call(roles, name);
  }

  // mentionField wraps a field once with its layer and draws it. A field
  // the editor drew over has no layer: the surface draws the text, and the
  // list reads the caret off the editor instead.
  function mentionField(area) {
    if (area.mdeditor) return;
    if (!area.parentNode.classList.contains("mention-field")) {
      var wrap = document.createElement("div");
      wrap.className = "mention-field";
      var back = document.createElement("div");
      back.className = "mention-backdrop";
      back.setAttribute("aria-hidden", "true");
      area.before(wrap);
      wrap.append(back, area);
      area.setAttribute("aria-autocomplete", "list");
      area.addEventListener("scroll", function () { back.scrollTop = area.scrollTop; back.scrollLeft = area.scrollLeft; });
      if (window.ResizeObserver) new ResizeObserver(function () { paintMentions(area); }).observe(area);
    }
    paintMentions(area);
  }
  function mentionFields(root) {
    root.querySelectorAll("textarea[data-mentions]").forEach(mentionField);
  }

  // paintMentions draws the text of a field on its layer, a mention of a
  // user marked, in the field's own font, box and scroll.
  function paintMentions(area) {
    var back = area.previousElementSibling;
    if (!back || !back.classList.contains("mention-backdrop")) return;
    var style = getComputedStyle(area);
    mentionCopy.forEach(function (prop) { if (prop !== "width") back.style[prop] = style[prop]; });
    // A scroll bar narrows the field's text; the layer leaves its room.
    var bar = area.offsetWidth - area.clientWidth - parseFloat(style.borderLeftWidth) - parseFloat(style.borderRightWidth);
    back.style.paddingRight = parseFloat(style.paddingRight) + Math.max(0, bar) + "px";
    var text = escapeHTML(area.value).replace(mentionAll, function (m, lead, name) {
      var bare = name.replace(/[.-]+$/, "");
      if (!knownUser(bare)) return m;
      return lead + '<span class="mention-hl">@' + bare + "</span>" + name.slice(bare.length);
    });
    back.innerHTML = text + "\n";
    back.scrollTop = area.scrollTop;
    back.scrollLeft = area.scrollLeft;
  }

  // surfacePoint is where the caret stands on the screen in a drawn
  // surface, which is the selection's own rectangle.
  function surfacePoint(area) {
    var box = area.mdeditor.surface.getBoundingClientRect();
    var selection = window.getSelection();
    if (!selection || !selection.rangeCount) return { left: box.left, top: box.top };
    var rect = selection.getRangeAt(0).getBoundingClientRect();
    if (!rect.height) return { left: box.left, top: box.top };
    return { left: rect.left, top: rect.bottom };
  }

  // caretPoint returns where the caret of a field is on the screen, from
  // a copy of the field's text up to it in a hidden element of its box.
  function caretPoint(area, at) {
    if (area.mdeditor) return surfacePoint(area);
    var style = getComputedStyle(area), copy = document.createElement("div");
    mentionCopy.forEach(function (prop) { copy.style[prop] = style[prop]; });
    copy.style.position = "absolute";
    copy.style.visibility = "hidden";
    copy.style.top = "0";
    copy.style.left = "-9999px";
    copy.style.whiteSpace = "pre-wrap";
    copy.style.overflowWrap = "break-word";
    copy.style.width = area.clientWidth + parseFloat(style.borderLeftWidth) + parseFloat(style.borderRightWidth) + "px";
    copy.textContent = area.value.slice(0, at);
    var mark = document.createElement("span");
    mark.textContent = area.value.slice(at) || ".";
    copy.append(mark);
    document.body.append(copy);
    var box = area.getBoundingClientRect(), line = parseFloat(style.lineHeight) || parseFloat(style.fontSize) * 1.4;
    var point = { left: box.left + mark.offsetLeft - area.scrollLeft, top: box.top + mark.offsetTop - area.scrollTop + line };
    copy.remove();
    return point;
  }

  function closeMentions() {
    if (mention.area) {
      editorField(mention.area).removeAttribute("aria-activedescendant");
      editorField(mention.area).removeAttribute("aria-controls");
    }
    if (mention.list) mention.list.hidden = true;
    mention.area = null;
  }

  // findMentions lists the users a word after an @ names: those whose
  // name starts with it first, then those holding it, eight at most.
  function findMentions(query) {
    var q = query.toLowerCase(), names = Object.keys(roles).sort();
    var starts = names.filter(function (n) { return n.toLowerCase().indexOf(q) === 0; });
    var holds = names.filter(function (n) { return n.toLowerCase().indexOf(q) > 0; });
    return starts.concat(holds).slice(0, 8);
  }

  function showMentions(area) {
    var written = writtenIn(area);
    var at = written.start;
    var found = written.start === written.end && mentionAt.exec(written.value.slice(0, at));
    var names = found ? findMentions(found[1]) : [];
    if (!names.length) {
      closeMentions();
      return;
    }
    if (!mention.list) {
      mention.list = document.createElement("ul");
      mention.list.id = "mention-list";
      mention.list.className = "mention-list";
      mention.list.setAttribute("role", "listbox");
      mention.list.setAttribute("aria-label", "Users");
      mention.list.addEventListener("mousedown", function (event) {
        var item = event.target.closest("li");
        event.preventDefault();
        if (item) takeMention(Number(item.dataset.at));
      });
      document.body.append(mention.list);
    }
    var same = mention.area === area && mention.names.join(" ") === names.join(" ");
    mention.area = area;
    mention.start = at - found[1].length - 1;
    mention.names = names;
    if (!same) mention.at = 0;
    mention.list.innerHTML = names.map(function (name, i) {
      var role = roles[name] || "";
      return '<li role="option" id="mention-opt-' + i + '" data-at="' + i + '" aria-selected="' + (i === mention.at) + '">' +
        avatarHTML(name) + " <span>" + escapeHTML(name) + '</span><span class="role">' + escapeHTML(role) + "</span></li>";
    }).join("");
    mention.list.hidden = false;
    var point = caretPoint(area, mention.start);
    mention.list.style.top = point.top + 4 + "px";
    mention.list.style.left = Math.max(8, Math.min(point.left, window.innerWidth - mention.list.offsetWidth - 8)) + "px";
    editorField(area).setAttribute("aria-controls", "mention-list");
    editorField(area).setAttribute("aria-activedescendant", "mention-opt-" + mention.at);
  }

  function moveMention(by) {
    var n = mention.names.length;
    mention.at = (mention.at + by + n) % n;
    mention.list.querySelectorAll("li").forEach(function (li, i) { li.setAttribute("aria-selected", String(i === mention.at)); });
    editorField(mention.area).setAttribute("aria-activedescendant", "mention-opt-" + mention.at);
  }

  // takeMention replaces the word being typed with @name and a space.
  function takeMention(i) {
    var area = mention.area, name = mention.names[i];
    if (!area || !name) return;
    var written = writtenIn(area), end = written.start;
    var rest = /^[A-Za-z0-9._-]*/.exec(written.value.slice(end))[0];
    var text = "@" + name + " ";
    if (area.mdeditor) {
      area.mdeditor.source.replace(mention.start, end + rest.length, text, mention.start + text.length);
    } else {
      area.setRangeText(text, mention.start, end + rest.length, "end");
    }
    closeMentions();
    paintMentions(area);
    editorField(area).focus();
  }

  mentionFields(document);
  composeForms(document);
  // The events arrive on the field, or on the surface drawn over it, so
  // every one of these reads the field they belong to.
  document.addEventListener("input", function (event) {
    var area = fieldOf(event.target);
    if (!area || !area.hasAttribute("data-mentions")) return;
    paintMentions(area);
    showMentions(area);
  });
  document.addEventListener("click", function (event) {
    var area = fieldOf(event.target);
    if (area && area.hasAttribute("data-mentions")) showMentions(area);
  });
  document.addEventListener("focusout", function (event) {
    if (fieldOf(event.target) === mention.area) closeMentions();
  });
  window.addEventListener("scroll", function (event) { if (mention.area && fieldOf(event.target) !== mention.area) closeMentions(); }, true);
  window.addEventListener("resize", closeMentions);
  // The list takes its keys before the field's own: Enter does not post,
  // Esc does not cancel an edit, while it is open.
  document.addEventListener("keydown", function (event) {
    if (!mention.area || fieldOf(event.target) !== mention.area || mention.list.hidden) return;
    var key = event.key;
    if (key === "ArrowDown" || key === "ArrowUp") {
      moveMention(key === "ArrowDown" ? 1 : -1);
    } else if ((key === "Enter" && !event.ctrlKey && !event.metaKey) || key === "Tab") {
      takeMention(mention.at);
    } else if (key === "Escape") {
      closeMentions();
    } else {
      return;
    }
    event.preventDefault();
    event.stopPropagation();
  }, true);
  document.addEventListener("keyup", function (event) {
    if (event.key !== "ArrowLeft" && event.key !== "ArrowRight" && event.key !== "Home" && event.key !== "End") return;
    var area = fieldOf(event.target);
    if (area && area.hasAttribute("data-mentions")) showMentions(area);
  });

  // The board follows its own notes, a prompt box the notes of its
  // place, data-dir, as the note's dir names it.
  if (notesList && window.EventSource) {
    var pending;
    var pendingPoll;
    var place = notesList.dataset.dir || "";
    var area = notesList.dataset.area || "";
    new EventSource("/api/sse/notes").addEventListener("note", function (event) {
      var changed = {};
      try { changed = JSON.parse(event.data); } catch (e) { /* refresh anyway */ }
      bellNote(changed);
      // A chat is read on its own page; the board leaves its list to the bell.
      if (changed.channel === "chat" && !document.querySelector("[data-chat-thread]")) return;
      // An area's box, the Workflows page's, follows the area's notes.
      if (changed.id && area && (changed.area || "") !== area) return;
      if (changed.id && !area && ((changed.dir || "") !== place || changed.area)) return;
      clearTimeout(pending);
      pending = setTimeout(refreshNotes, 150);
      clearTimeout(pendingPoll);
      pendingPoll = setTimeout(poll, 250);
    });
  }

  // The bell lists the chats with a count of what is unread; a message from
  // a thread the page is not reading raises a toast. The list is redrawn from
  // /api/threads, and a chat item opens its thread page.
  var bell = document.querySelector("[data-notes-bell]");
  var bellCount = document.getElementById("notes-bell-count");
  var bellItems = document.getElementById("notes-bell-items");
  var bellEmpty = bell ? bell.querySelector(".notes-bell-empty") : null;
  function bellRefresh() {
    if (!bell) return Promise.resolve();
    return api("GET", "/api/threads").then(function (res) {
      if (res.status >= 300) return;
      var chats = res.data.chats || [];
      var unread = res.data.unread || 0;
      bellCount.textContent = unread > 99 ? "99+" : String(unread);
      bellCount.hidden = unread === 0;
      bell.classList.toggle("has-unread", unread > 0);
      bellItems.textContent = "";
      chats.forEach(function (chat) {
        var row = document.createElement("div");
        row.className = "notes-bell-item" + (chat.unread ? " unread" : "");
        var link = document.createElement("a");
        link.href = pageHref("/threads/" + encodeURIComponent(chat.id));
        link.dataset.chat = chat.id;
        var who = document.createElement("b");
        who.textContent = chat.peer || "Chat";
        var said = document.createElement("span");
        said.textContent = chat.last_spoken || chat.last_body || "";
        link.append(who, said);
        row.appendChild(link);
        if (chat.last_audio_path) {
          var play = document.createElement("button");
          play.type = "button";
          play.className = "btn-icon";
          play.dataset.play = chat.last_id;
          play.title = "Play";
          play.setAttribute("aria-label", "Play");
          play.innerHTML = '<i class="ic ic-play" aria-hidden="true"></i>';
          row.appendChild(play);
        }
        if (chat.unread) {
          var count = document.createElement("span");
          count.className = "badge unread";
          count.textContent = String(chat.unread);
          row.appendChild(count);
        }
        bellItems.appendChild(row);
      });
      if (bellEmpty) bellEmpty.hidden = chats.length > 0;
    });
  }
  function bellNote(note) {
    if (!bell || !note || note.channel !== "chat" || !note.id) return;
    if (note.user_id === document.body.dataset.me) return;
    var open = document.querySelector("[data-chat-thread]");
    var parent = note.parent_id || note.id;
    if (open && open.dataset.chatThread === parent) return;
    if (window.taskUI.toast) window.taskUI.toast((note.user_name || "Someone") + " sent a message", "ok");
    bellRefresh();
  }
  if (bell) {
    bellRefresh();
    bell.addEventListener("click", function (event) {
      var play = event.target.closest("[data-play]");
      if (play) {
        event.preventDefault();
        var clip = new Audio("/api/threads/messages/" + encodeURIComponent(play.dataset.play) + "/audio");
        clip.play().catch(function () {});
        return;
      }
      var link = event.target.closest("a[data-chat]");
      if (!link || !window.taskUI.voice || !window.taskUI.voice.openThread) return;
      event.preventDefault();
      bell.open = false;
      window.taskUI.voice.openThread(link.dataset.chat);
    });
    if (!notesList && window.EventSource) {
      var pendingPoll;
      new EventSource("/api/sse/notes").addEventListener("note", function (event) {
        var note = {};
        try { note = JSON.parse(event.data); } catch (e) { return; }
        bellNote(note);
        clearTimeout(pendingPoll);
        pendingPoll = setTimeout(poll, 250);
      });
    }
  }
  window.taskUI.bell = { refresh: bellRefresh };

  // The header's place, as data-prompt-* names it, is where the header's
  // prompts go: a folder or a directory in it, a run, or the root, _. taskUI.ask
  // starts the run, and this follows the thread over the notes topic.
  var headerTop = document.querySelector("header.top[data-prompt-folder]");
  if (headerTop) {
    var here = {
      folder: headerTop.dataset.promptFolder, dir: headerTop.dataset.promptDir || "", run: headerTop.dataset.promptRun || "",
      label: headerTop.dataset.promptLabel, href: headerTop.dataset.promptHref
    };
    var follow = null;
    var watchers = [];
    var unfollow = function () {
      if (follow) follow.close();
      follow = null;
    };
    var threadsURL = function (place) {
      if (place.run) return "/api/prompts?limit=20&run=" + encodeURIComponent(place.run);
      return "/api/prompts?limit=20&folder=" + encodeURIComponent(place.folder) + (place.dir ? "&dir=" + encodeURIComponent(place.dir) : "");
    };
    // watchers hear every state the asked thread passes through and the
    // reply that ends it, so the voice window can speak one.
    var tell = function (update) {
      watchers.forEach(function (on) {
        try { on(update); } catch (e) { /* a watcher is not the thread's problem */ }
      });
      if (update.state === "done" || update.state === "failed") watchers = [];
    };
    var answer = function (reply) {
      tell({ state: "answered", body: reply.body });
    };
    // settle reads the thread's last reply once the run has ended.
    var settle = function (place, id) {
      return api("GET", threadsURL(place)).then(function (res) {
        var thread = ((res.data && res.data.threads) || []).filter(function (n) { return n.id === id; })[0];
        if (!thread) return;
        var replies = thread.replies || [];
        if (replies.length) answer(replies[replies.length - 1]);
        else tell({ state: thread.state || "done" });
      });
    };
    // watch follows a thread over the notes topic until it ends.
    var watch = function (place, id) {
      unfollow();
      if (!window.EventSource) return;
      follow = new EventSource("/api/sse/notes");
      follow.addEventListener("note", function (event) {
        var changed = {};
        try { changed = JSON.parse(event.data); } catch (e) { return; }
        if (changed.id !== id) return;
        if (changed.state === "done" || changed.state === "failed") {
          unfollow();
          settle(place, id);
        } else if (changed.state) {
          tell({ state: changed.state });
        }
      });
    };
    // ask posts a prompt, or a reply in parent's thread. A reply runs in the
    // thread's place, with everything said in the thread so far.
    var ask = function (text, parent, user, heard, agent) {
      unfollow();
      var body = { prompt: text };
      // What was dictated rides with the prompt: the thread plays the
      // clip and shows the words, where the prompt itself also carries
      // where the clip is and the brief the session opens on.
      if (heard && heard.audio) body.audio = heard.audio;
      if (heard && heard.spoken) body.spoken = heard.spoken;
      if (parent) body.parent = parent;
      else if (here.run) body.run = here.run;
      else { body.folder = here.folder; body.dir = here.dir; body.origin = "header"; }
      if (!parent && user) body.user = user;
      if (!parent && agent) body.agent = agent;
      api("POST", "/api/prompts", body).then(function (res) {
        if (res.status >= 300) {
          tell({ state: "failed", text: res.data.error || ("HTTP " + res.status) });
          return;
        }
        var id = parent || res.data.id;
        tell({ state: "asked", thread: id });
        watch(here, id);
      });
    };
    // taskUI.ask posts a prompt, or a reply in parent's thread, and reports
    // what the thread does next, so voice.js can follow a question it sent.
    window.taskUI.ask = function (text, on, parent, user, heard, agent) {
      if (!text) return false;
      if (on) watchers.push(on);
      ask(text, parent, user, heard, agent);
      return true;
    };
    // taskUI.place is where a prompt from this page goes. Reading a thread
    // back needs it: /api/prompts lists by place and by nothing else.
    window.taskUI.place = function () {
      return { folder: here.folder, dir: here.dir, run: here.run, label: here.label, href: here.href };
    };
  }

  // The inventory runs a command on the hosts checked, all at once, and
  // shows each host's output and exit code. A quick button fills in a
  // command.
  var inventoryRun = document.querySelector("form[data-inventory-run]");
  if (inventoryRun) {
    var results = document.querySelector("[data-inventory-results]");
    inventoryRun.addEventListener("click", function (event) {
      var quick = event.target.closest("[data-command]");
      if (!quick) return;
      inventoryRun.elements.command.value = quick.dataset.command;
      inventoryRun.elements.command.focus();
    });
    inventoryRun.elements.command.addEventListener("keydown", function (event) {
      if (event.key === "Enter" && (event.ctrlKey || event.metaKey)) {
        event.preventDefault();
        inventoryRun.requestSubmit();
      }
    });
    inventoryRun.addEventListener("submit", function (event) {
      event.preventDefault();
      var hosts = Array.prototype.filter.call(inventoryRun.querySelectorAll("input[name=hosts]"), function (box) { return box.checked; })
        .map(function (box) { return box.value; });
      if (!hosts.length) return;
      var buttons = inventoryRun.querySelectorAll("button[type=submit]");
      buttons.forEach(function (button) { button.disabled = true; });
      api("POST", "/api/inventory/run", { command: inventoryRun.elements.command.value, hosts: hosts }).then(function (res) {
        buttons.forEach(function (button) { button.disabled = false; });
        if (res.status >= 300) {
          results.innerHTML = '<p class="form-error">' + escapeHTML(res.data.error || ("HTTP " + res.status)) + "</p>";
          return;
        }
        renderInventoryResults(results, (res.data && res.data.runs) || []);
      });
    });
  }

  // renderInventoryResults draws one row a host under the form and follows each run until its output can be read.
  function renderInventoryResults(results, runs) {
    if (!runs.length) {
      results.innerHTML = '<p class="faint">No host ran the command.</p>';
      return;
    }
    var rows = runs.map(function (run) {
      var host = run.target || String(run.job || "").replace(/^@host:/, "");
      return '<tr><td class="key nowrap">' + escapeHTML(host) + '</td>' +
        '<td data-label="Result"><span class="badge" data-run-state="' + escapeHTML(run.id) + '">' + escapeHTML(run.state || "queued") + '</span></td>' +
        '<td data-label="Output" class="run-output"><pre class="output" data-output="' + escapeHTML(run.id) + '"><span class="faint">Waiting for output</span></pre></td></tr>';
    }).join("");
    results.innerHTML = '<div class="table-wrap"><table class="table cards run-results">' +
      '<thead><tr><th>Host</th><th>Result</th><th>Output</th></tr></thead><tbody>' + rows + '</tbody></table></div>';
    runs.forEach(function (run) { waitInventoryRun(results, run.id); });
  }

  // waitInventoryRun polls a host run until it ends, then reads its output into the row.
  function waitInventoryRun(results, id) {
    var badge = results.querySelector('[data-run-state="' + id + '"]');
    var pre = results.querySelector('[data-output="' + id + '"]');
    if (!badge || !pre) return;
    api("GET", "/api/runs/" + encodeURIComponent(id)).then(function (res) {
      if (res.status >= 300) return;
      var run = res.data || {};
      var state = run.state || "queued";
      badge.textContent = state;
      badge.className = "badge" + (state === "ok" ? " ok" : state === "failed" || state === "killed" ? " bad" : state === "running" ? " signal" : "");
      if (state === "ok" || state === "failed" || state === "killed" || state === "stopped") {
        readOutput(pre);
        return;
      }
      setTimeout(function () { waitInventoryRun(results, id); }, 500);
    });
  }

  // The inventory's hosts refresh once a minute, the rate task-ui reads
  // Beszel: the page fetches itself and puts its hosts section back,
  // the time it was drawn with it. A hidden tab waits.
  var hostsLive = document.querySelector("[data-hosts-live]");
  if (hostsLive) {
    setInterval(function () {
      if (document.hidden) return;
      fetch(location.pathname, { credentials: "same-origin" })
        .then(function (res) { return res.ok ? res.text() : null; })
        .then(function (text) {
          if (!text) return;
          var fresh = new DOMParser().parseFromString(text, "text/html").querySelector("[data-hosts-live]");
          if (fresh) {
            hostsLive.innerHTML = fresh.innerHTML;
            reopenHosts();
          }
        })
        .catch(function () {});
    }, 60000);
  }

  // A click on a host's line, or Enter or Space on it, opens its
  // expanded row under it: the host's page, fetched, kept 30 seconds.
  // The open hosts outlast a refresh, and #host=<name> opens one.
  var hostDetails = {};
  var openHosts = function () {
    try { return JSON.parse(localStorage.getItem("inventory.open") || "[]"); } catch (e) { return []; }
  };
  var keepOpen = function (name, open) {
    var names = openHosts().filter(function (n) { return n !== name; });
    if (open) names.push(name);
    try { localStorage.setItem("inventory.open", JSON.stringify(names)); } catch (e) {}
  };
  var showHost = function (row, open) {
    var name = row.getAttribute("data-host-row");
    var next = row.nextElementSibling;
    if (next && next.classList.contains("host-detail-row")) next.remove();
    row.setAttribute("aria-expanded", open ? "true" : "false");
    if (!open) return;
    var detail = document.createElement("tr");
    detail.className = "host-detail-row";
    detail.innerHTML = '<td colspan="' + row.children.length + '"><p class="faint">Reading ' + escapeHTML(name) + "…</p></td>";
    row.after(detail);
    var wrap = row.closest(".table-wrap");
    if (wrap) wrap.style.setProperty("--detail-w", (wrap.clientWidth - 32) + "px");
    var fill = function (html) { detail.firstChild.innerHTML = html; };
    var kept = hostDetails[name];
    if (kept && Date.now() - kept.at < 30000) return fill(kept.html);
    fetch(row.getAttribute("data-host-url"), { credentials: "same-origin" })
      .then(function (res) { return res.ok ? res.text() : Promise.reject(res.status); })
      .then(function (text) {
        var found = new DOMParser().parseFromString(text, "text/html").querySelector("[data-host-detail]");
        if (!found) return Promise.reject("no detail");
        hostDetails[name] = { html: found.outerHTML, at: Date.now() };
        fill(found.outerHTML);
      })
      .catch(function (why) {
        fill('<p class="form-error">Reading ' + escapeHTML(name) + " failed: " + escapeHTML(typeof why === "number" ? "HTTP " + why : String(why)) + "</p>");
      });
  };
  var reopenHosts = function () {
    if (!hostsLive) return;
    var wanted = openHosts();
    var hash = /^#host=(.+)$/.exec(location.hash);
    if (hash) wanted.push(decodeURIComponent(hash[1]));
    hostsLive.querySelectorAll("[data-host-row]").forEach(function (row) {
      if (wanted.indexOf(row.getAttribute("data-host-row")) >= 0) showHost(row, true);
    });
  };
  if (hostsLive) {
    var toggleHost = function (row) {
      var open = row.getAttribute("aria-expanded") !== "true";
      showHost(row, open);
      keepOpen(row.getAttribute("data-host-row"), open);
    };
    hostsLive.addEventListener("click", function (e) {
      var row = e.target.closest("[data-host-row]");
      if (!row || e.target.closest("button, a, input, label, code, details")) return;
      toggleHost(row);
    });
    hostsLive.addEventListener("keydown", function (e) {
      if ((e.key !== "Enter" && e.key !== " ") || !e.target.matches("[data-host-row]")) return;
      e.preventDefault();
      toggleHost(e.target);
    });
    reopenHosts();
  }

  // A table with data-sortable sorts by a header with data-sort on a
  // click, by each cell's data-v: numbers busiest first, words A to Z,
  // the next click the other way.
  document.addEventListener("click", function (e) {
    var th = e.target.closest && e.target.closest("table[data-sortable] th[data-sort]");
    if (!th) return;
    var table = th.closest("table");
    var index = Array.prototype.indexOf.call(th.parentNode.children, th);
    var num = th.getAttribute("data-sort") === "num";
    var was = th.getAttribute("aria-sort");
    var down = was ? was !== "descending" : num;
    th.parentNode.querySelectorAll("th").forEach(function (h) { h.removeAttribute("aria-sort"); });
    th.setAttribute("aria-sort", down ? "descending" : "ascending");
    var body = table.tBodies[0];
    var rows = Array.prototype.slice.call(body.rows);
    rows.sort(function (a, b) {
      var x = a.cells[index].getAttribute("data-v") || "", y = b.cells[index].getAttribute("data-v") || "";
      var c = num ? parseFloat(x) - parseFloat(y) : x.localeCompare(y);
      return down ? -c : c;
    });
    rows.forEach(function (row) { body.appendChild(row); });
  });

  // The host picker: All, None and Invert set the boxes, and the count
  // says how many of the hosts a run reaches.
  document.querySelectorAll("[data-host-picker]").forEach(function (picker) {
    var boxes = picker.querySelectorAll("input[name=hosts]");
    var count = picker.querySelector("[data-host-count]");
    var tally = function () {
      var picked = Array.prototype.filter.call(boxes, function (box) { return box.checked; }).length;
      count.textContent = picked + " of " + boxes.length + " host" + (boxes.length === 1 ? "" : "s");
    };
    picker.addEventListener("change", tally);
    picker.addEventListener("click", function (event) {
      var btn = event.target.closest("[data-hosts]");
      if (!btn) return;
      boxes.forEach(function (box) {
        box.checked = btn.dataset.hosts === "all" ? true : btn.dataset.hosts === "none" ? false : !box.checked;
      });
      tally();
    });
    tally();
  });

  // ansiHTML renders text with the colour codes a terminal prints: the
  // 16 colours, the 256, true colour, bold, dim, italic and underline.
  // Every other escape goes, and the text is escaped.
  function ansiHTML(text) {
    var out = "", open = false, state = {};
    function span() {
      if (open) out += "</span>";
      var cls = [], style = [];
      if (state.bold) cls.push("ansi-bold");
      if (state.dim) cls.push("ansi-dim");
      if (state.italic) cls.push("ansi-italic");
      if (state.underline) cls.push("ansi-underline");
      if (typeof state.fg === "number") cls.push("ansi-fg-" + state.fg);
      else if (state.fg) style.push("color:" + state.fg);
      if (typeof state.bg === "number") cls.push("ansi-bg-" + state.bg);
      else if (state.bg) style.push("background:" + state.bg);
      open = cls.length > 0 || style.length > 0;
      if (open) out += '<span class="' + cls.join(" ") + '"' + (style.length ? ' style="' + style.join(";") + '"' : "") + ">";
    }
    function color256(n) {
      if (n < 16) return n;
      if (n >= 232) { var g = 8 + (n - 232) * 10; return "rgb(" + g + "," + g + "," + g + ")"; }
      n -= 16;
      var level = function (v) { return v ? 55 + v * 40 : 0; };
      return "rgb(" + level(Math.floor(n / 36)) + "," + level(Math.floor(n / 6) % 6) + "," + level(n % 6) + ")";
    }
    var parts = text.split(/(\x1b\[[0-9;?]*[A-Za-z]|\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)|\x1b[()][A-Za-z0-9]|\x1b.)/);
    parts.forEach(function (part) {
      if (part.charAt(0) !== "\x1b") {
        out += escapeHTML(part.replace(/\r/g, ""));
        return;
      }
      var m = /^\x1b\[([0-9;]*)m$/.exec(part);
      if (!m) return;
      var codes = m[1] === "" ? [0] : m[1].split(";").map(Number);
      for (var i = 0; i < codes.length; i++) {
        var c = codes[i];
        if (c === 0) state = {};
        else if (c === 1) state.bold = true;
        else if (c === 2) state.dim = true;
        else if (c === 3) state.italic = true;
        else if (c === 4) state.underline = true;
        else if (c === 22) state.bold = state.dim = false;
        else if (c === 23) state.italic = false;
        else if (c === 24) state.underline = false;
        else if (c >= 30 && c <= 37) state.fg = c - 30;
        else if (c >= 90 && c <= 97) state.fg = c - 90 + 8;
        else if (c === 39) delete state.fg;
        else if (c >= 40 && c <= 47) state.bg = c - 40;
        else if (c >= 100 && c <= 107) state.bg = c - 100 + 8;
        else if (c === 49) delete state.bg;
        else if ((c === 38 || c === 48) && codes[i + 1] === 5) {
          state[c === 38 ? "fg" : "bg"] = color256(codes[i + 2]); i += 2;
        } else if ((c === 38 || c === 48) && codes[i + 1] === 2) {
          state[c === 38 ? "fg" : "bg"] = "rgb(" + codes[i + 2] + "," + codes[i + 3] + "," + codes[i + 4] + ")"; i += 4;
        }
      }
      span();
    });
    if (open) out += "</span>";
    return out;
  }

  // runStateHTML is a run's state as every page of the instance draws
  // it, the same markup the `state` template of _layout.tpl renders: the
  // dot, the word, and the exit code of one that ended badly.
  function runStateHTML(run) {
    return '<span class="state"><i class="dot ' + escapeHTML(run.state) + '"></i>' + escapeHTML(run.state) +
      (run.state !== "ok" && ended(run.state) ? ' <span class="faint">(' + (run.exit_code || 0) + ")</span>" : "") + "</span>";
  }

  // onRuns calls fn with each run of the runs topic, as it starts and as
  // it ends, over one event stream for the page.
  var runsHandlers = [];
  function onRuns(fn) {
    if (!runsHandlers.length) {
      var source = new EventSource("/api/sse/runs");
      source.addEventListener("run", function (event) {
        var run;
        try { run = JSON.parse(event.data); } catch (e) { return; }
        runsHandlers.forEach(function (handler) { handler(run); });
      });
    }
    runsHandlers.push(fn);
  }

  // A page whose content a run writes - the refinement thread's report,
  // drawn from the artifact tree as it stood when the page rendered -
  // reads itself again once the note that started the run ends. The run's
  // own ID is no use here: the page is drawn right after the dispatch and
  // the run does not exist yet, where the note already does.
  //
  // data-reload-on-note names the element holding the notes, each row
  // carrying data-note-id. docs/framework.md is the contract.
  var watching = document.querySelector("[data-reload-on-note]");
  if (watching && window.EventSource) {
    var pending = {};
    watching.querySelectorAll("[data-note-id]").forEach(function (row) {
      if (row.dataset.noteId) pending[row.dataset.noteId] = true;
    });
    if (Object.keys(pending).length) {
      var notes = new EventSource("/api/sse/notes");
      notes.addEventListener("note", function (event) {
        var changed;
        try { changed = JSON.parse(event.data); } catch (e) { return; }
        if (!pending[changed.id] || (changed.state !== "done" && changed.state !== "failed")) return;
        notes.close();
        window.location.reload();
      });
    }
  }

  // A run status label: <span class="state" data-run-id="01ABC"></span>,
  // anywhere in the interface, kept current from the runs event stream.
  //
  // It is markup and nothing else, which is the point: a page, a partial
  // or a plugin that dispatched a run prints the span and is done. There
  // is no handler to write, no selector to invent and no second event
  // stream, because every label on the page shares the one onRuns holds.
  //
  // A span that carries data-finished="true" is a run that ended before
  // the page was drawn. It is never hydrated and never subscribed: most
  // runs are over, and a page of fifty of them should ask the server
  // nothing.
  //
  // An empty span is hydrated once over the API, because the stream
  // carries a run when it starts and when it ends and says nothing in
  // between: a page drawn in the middle of a run would otherwise show an
  // empty label until it finished. A span the server already filled is
  // left as it is until the stream has something newer.
  //
  // The class is part of the selector and not decoration. data-run-id
  // already names two kinds of thing elsewhere: the runs table keys its
  // rows by a run and the workflow tables key theirs by a workflow run,
  // whose identifiers never appear on this stream. A label is
  // .state[data-run-id] and a row is neither.
  //
  // The runs table is left to itself: it rewrites its whole Result cell
  // on every event, the title and the watchers with the state, and two
  // writers on one node is one too many.
  //
  // docs/framework.md is the contract.
  var runLabelSelector = ".state[data-run-id]";
  function runLabelsIn(root, id) {
    var selector = runLabelSelector;
    if (id) selector = ".state[data-run-id=\"" + CSS.escape(id) + "\"]";
    return Array.prototype.slice.call(root.querySelectorAll(selector)).filter(function (label) {
      return !label.closest("[data-runs-table]");
    });
  }
  function runLabels() {
    var labels = runLabelsIn(document).filter(function (label) {
      return label.dataset.finished !== "true";
    });
    if (!labels.length) return;

    var draw = function (label, run) {
      label.innerHTML = runStateHTML(run);
      if (ended(run.state)) label.dataset.finished = "true";
    };

    // One request per run and not per label: a page may show the same
    // run in a list and in its heading.
    var hydrating = {};
    labels.forEach(function (label) {
      var id = label.dataset.runId;
      if (!id || label.innerHTML.trim() !== "" || hydrating[id]) return;
      hydrating[id] = true;
      // A run the reader may not see answers 403 or 404, and the label
      // keeps whatever the page drew.
      api("GET", "/api/runs/" + encodeURIComponent(id)).then(function (res) {
        if (res.status !== 200) return;
        runLabelsIn(document, id).forEach(function (each) {
          if (each.dataset.finished !== "true") draw(each, res.data);
        });
      });
    });

    if (!window.EventSource) return;
    onRuns(function (run) {
      runLabelsIn(document, run.id).forEach(function (label) { draw(label, run); });
    });
  }
  runLabels();

  // The runs page follows the runs topic: a run that starts is added on
  // top of the table, one that ends is updated in place. The filters of
  // the page hold for the rows it adds; a page of older runs adds none.
  var runsTable = document.querySelector('[data-sse="runs"] [data-runs-table]');
  if (runsTable && window.EventSource) {
    var params = new URLSearchParams(location.search);
    var matches = function (run) {
      return (!params.get("folder") || params.get("folder") === run.folder) &&
        (!params.get("job") || run.job.indexOf(params.get("job")) >= 0) &&
        (!params.get("state") || params.get("state") === run.state) &&
        (!params.get("user") || params.get("user") === run.user_name);
    };
    // startedAt is a run's start as the cell carries it, milliseconds
    // since the epoch, which is what the ticker counts from. The view
    // function of the same name writes it on the rows the server renders.
    var startedAt = function (run) {
      var at = run.started_at ? Date.parse(run.started_at) : NaN;
      return isNaN(at) ? "" : String(at);
    };
    // took formats a run's time the way view.Duration does, so the value
    // the server rendered and the value the ticker writes a second later
    // read the same: seconds under a minute, m and s under an hour, h and
    // m past it.
    var took = function (run) {
      if (!run.started_at) return "";
      var end = run.finished_at ? Date.parse(run.finished_at) : Date.now();
      var s = Math.max(0, (end - Date.parse(run.started_at)) / 1000);
      var pad = function (n) { return ("0" + Math.floor(n)).slice(-2); };
      if (s < 60) return s.toFixed(1) + "s";
      if (s < 3600) return Math.floor(s / 60) + "m" + pad(s % 60) + "s";
      return Math.floor(s / 3600) + "h" + pad((s % 3600) / 60) + "m";
    };
    var stateHTML = runStateHTML;
    var termTitleHTML = function (run) {
      return run.title ? ' <span class="term-title" title="' + escapeHTML(run.title) + '">' + escapeHTML(run.title) + "</span>" : "";
    };
    // A row's actions, as the runs template draws them: View or Attach,
    // then the [...] menu.
    var actionsHTML = function (run, canRun) {
      var id = run.id, live = !ended(run.state);
      return '<a class="btn btn-sm" href="' + mount() + "/runs/" + escapeHTML(id) + '" data-attach="' + escapeHTML(id) + '">' + (live ? "Attach" : "View") + "</a>" +
        menuHTML("Actions on the run of " + run.job, [["Run", id, true], run.started_at && ["Started", new Date(run.started_at).toLocaleString()]], [
          { icon: "file", label: "Open the run's page", href: mount() + "/runs/" + encodeURIComponent(id) },
          !live && run.cast_path && { icon: "play", label: "Replay the recording", attrs: { "data-replay": id, "data-replay-title": runTitle(run), "data-replay-who": run.user_name || "" } },
          !live && runsTable.hasAttribute("data-summarize") && { icon: "note", label: "Summary", attrs: { "data-summary": "/api/runs/" + id + "/summary", "data-summary-page": mount() + "/runs/" + id, "data-summary-title": runTitle(run), title: "Claude's summary of the output" } },
          live && canRun && { icon: "stop", label: "Stop", attrs: { "data-stop": id } },
          live && canRun && { icon: "trash", label: "Kill", danger: true, attrs: { "data-kill": id } }
        ]);
    };
    var whoHTML = function (run) {
      return '<span class="who-ran">' + userHTML(run.user_name) + (run.scheduled ? ' <span class="badge">scheduled</span>' : "") +
        (run.reason ? ' <span class="badge bad" title="' + escapeHTML(run.reason) + '">out of hours</span>' : run.forced ? ' <span class="badge signal">forced</span>' : "") + "</span>";
    };
    onRuns(function (run) {
      var row = runsTable.querySelector('[data-run-id="' + run.id + '"]');
      if (row) {
        if (!matches(run)) { row.remove(); return; }
        row.querySelector("[data-result]").innerHTML = stateHTML(run) + termTitleHTML(run);
        var cell = row.querySelector("[data-took]");
        // The start comes with the run, so a row the server rendered and
        // a row an update touched count from the same moment.
        cell.dataset.started = startedAt(run);
        cell.textContent = took(run);
        var canRun = !!row.querySelector("[data-stop]");
        row.querySelector("[data-actions]").innerHTML = actionsHTML(run, canRun);
        return;
      }
      if (!matches(run) || pagedBack()) return;
      var empty = runsTable.querySelector(".empty");
      if (empty) empty.remove();
      row = document.createElement("tr");
      row.dataset.runId = run.id;
      var folder = escapeHTML(run.folder), job = escapeHTML(run.job);
      var dir = run.dir ? escapeHTML(run.dir) : "";
      var place = folderHref(folder) + (dir ? "/" + dir : "");
      row.innerHTML =
        '<td class="nowrap" data-label="Started">just now</td>' +
        '<td data-label="Folder"><a href="' + place + '">' + escapeHTML(runPlace(run)) + "</a></td>" +
        '<td class="key"><a href="' + place + "/" + job + '">' + job + "</a></td>" +
        '<td data-label="By">' + whoHTML(run) + "</td>" +
        '<td class="nowrap" data-label="Took" data-took data-started="' + startedAt(run) + '">' + took(run) + "</td>" +
        '<td data-label="Result" data-result>' + stateHTML(run) + termTitleHTML(run) + "</td>" +
        '<td class="actions" data-actions>' + actionsHTML(run, false) + "</td>";
      runsTable.insertBefore(row, runsTable.firstChild);
      // Whether this user may end it comes with the run's own view.
      api("GET", "/api/runs/" + encodeURIComponent(run.id)).then(function (res) {
        if (res.status === 200 && !ended(res.data.state)) row.querySelector("[data-actions]").innerHTML = actionsHTML(res.data, res.data.can_run);
      });
    });
    // The charts over the table follow the runs too: a run that ends
    // fetches the page again, at most once in 15 seconds, and swaps the
    // Activity and Tooling blocks in place, an open commands table
    // left open.
    var chartsAt = 0, chartsTimer = null;
    var refreshCharts = function () {
      if (chartsTimer) return;
      chartsTimer = setTimeout(function () {
        chartsTimer = null;
        chartsAt = Date.now();
        fetch(location.href, { credentials: "same-origin" })
          .then(function (res) { return res.ok ? res.text() : null; })
          .then(function (html) {
            if (!html) return;
            var doc = new DOMParser().parseFromString(html, "text/html");
            ["runs-activity", "runs-tooling"].forEach(function (id) {
              var block = document.getElementById(id), next = doc.getElementById(id);
              if (!block || !next) return;
              var open = Array.prototype.map.call(block.querySelectorAll("details"), function (d) { return d.open; });
              block.innerHTML = next.innerHTML;
              block.querySelectorAll("details").forEach(function (d, i) { if (open[i]) d.open = true; });
            });
          })
          .catch(function () {});
      }, Math.max(1000, chartsAt + 15000 - Date.now()));
    };
    if (document.getElementById("runs-activity") || document.getElementById("runs-tooling")) {
      onRuns(function (run) { if (ended(run.state)) refreshCharts(); });
    }
    // The running rows count their time, from the start the server wrote
    // on the cell.
    //
    // Not from the text beside it: Duration writes "2m05s" past a minute
    // and "1h02m" past an hour, and parseFloat reads those as 2 and 1, so
    // seeding the counter from the rendered value threw away everything
    // the page loaded with and restarted the column near zero.
    setInterval(function () {
      runsTable.querySelectorAll("tr[data-run-id]").forEach(function (row) {
        if (!row.querySelector(".dot.running")) return;
        var cell = row.querySelector("[data-took]");
        var started = Number(cell.dataset.started);
        if (!started) return;
        cell.textContent = took({ started_at: new Date(started).toISOString() });
      });
    }, 1000);
  }

  // A job's control button in a folder's Jobs table follows the runs
  // topic: an eye on the job running, Run again when it ended, in the
  // colour of how it ended. Its slot keeps that colour in data-last, and
  // what the button carries: the directory, the args command, the
  // question before the run.
  function slotHTML(slot, run) {
    var d = slot.dataset;
    var label = d.label ? "<span>" + escapeHTML(d.label) + "</span>" : "";
    var named = d.label ? " named" : "";
    if (run && run.state && run.state !== "running") d.last = run.state === "ok" ? "ok" : "bad";
    var last = " " + escapeHTML(d.last || "never");
    var what = escapeHTML(d.folder + (d.dir ? "/" + d.dir : "") + " / " + d.name);
    var desc = d.desc ? ": " + escapeHTML(d.desc) : "";
    var term = slot.hasAttribute("data-interactive");
    if (run && run.state === "running") {
      return '<a class="cc' + named + ' running" href="' + mount() + "/runs/" + escapeHTML(run.id) + '" data-attach="' + escapeHTML(run.id) +
        '" title="Attach to ' + what + ", running" + (run.title ? ": " + escapeHTML(run.title) : "") + '"><i class="ic ic-eye" aria-hidden="true"></i>' + label + "</a>" +
        (slot.hasAttribute("data-can") ? '<button type="button" class="cc cc-kill" data-kill="' + escapeHTML(run.id) + '" title="Kill ' + what +
          ' and everything it started" aria-label="Kill ' + what + '"><i class="ic ic-trash" aria-hidden="true"></i></button>' : "");
    }
    if (slot.hasAttribute("data-can")) {
      return '<button type="button" class="cc' + named + last + '" data-run data-folder="' + escapeHTML(d.folder) + '"' +
        (d.dir ? ' data-dir="' + escapeHTML(d.dir) + '"' : "") + ' data-job="' + escapeHTML(d.job) + '" data-title="' + what + '"' +
        (d.confirm ? ' data-confirm="' + escapeHTML(d.confirm) + '" data-confirm-ok="Run ' + escapeHTML(d.name) + '"' : "") +
        (d.args ? ' data-args="' + escapeHTML(d.args) + '"' : "") +
        ' title="Run ' + what + desc + (d.args ? ", with arguments after " + escapeHTML(d.args) : "") + (term ? ", in a terminal" : "") +
        '"><i class="ic ic-' + (term ? "terminal" : "play") + '" aria-hidden="true"></i>' + label + "</button>";
    }
    return '<a class="cc' + named + " idle" + last + '" href="' + escapeHTML(folderHref(d.folder)) + "/" + (d.dir ? escapeHTML(d.dir) + "/" : "") + escapeHTML(d.job) + '" title="' + what + desc +
      ': no permission to run it"><i class="shebang" aria-hidden="true">#!</i>' + label + "</a>";
  }
  if (document.querySelector(".cc-slot") && window.EventSource) {
    onRuns(function (run) {
      var key = run.folder + (run.dir ? "/" + run.dir : "") + "/" + run.job;
      document.querySelectorAll(".cc-slot").forEach(function (slot) {
        if (slot.dataset.cc === key) slot.innerHTML = slotHTML(slot, run);
      });
    });
  }
  // The dashboard follows the runs topic as a process table: a run that
  // starts adds a row, one that ends leaves it. ps lists processes, not
  // history, and a row of a thread opens the thread where its work is read.
  var processes = document.querySelector('[data-sse="runs"] [data-processes]');
  if (processes && window.EventSource) {
    var processesBlock = processes.closest("[data-processes-block]");
    // processStarted and processTook read a start and a length the way the
    // cells the page rendered do.
    var processStarted = function (run) {
      var at = run.started_at ? Date.parse(run.started_at) : NaN;
      return isNaN(at) ? "" : String(at);
    };
    var processTook = function (run) {
      var started = processStarted(run);
      if (!started) return "";
      var end = run.finished_at ? Date.parse(run.finished_at) : Date.now();
      var s = Math.max(0, (end - Number(started)) / 1000);
      var pad = function (n) { return ("0" + Math.floor(n)).slice(-2); };
      if (s < 60) return s.toFixed(1) + "s";
      if (s < 3600) return Math.floor(s / 60) + "m" + pad(s % 60) + "s";
      return Math.floor(s / 3600) + "h" + pad((s % 3600) / 60) + "m";
    };
    var processClock = function (run) {
      var at = run.started_at ? new Date(run.started_at) : null;
      if (!at || isNaN(at)) return "";
      return ("0" + at.getHours()).slice(-2) + ":" + ("0" + at.getMinutes()).slice(-2);
    };
    // processHref is where a run's work is read, as the page's own rows
    // link it: a thread for a prompt or a note, a host's page for its
    // command, the page of the job for anything else.
    var processHref = function (run) {
      if (isPromptRun(run) || isNoteRun(run)) return pageHref("/threads");
      if (String(run.job).indexOf("@host:") === 0) {
        var host = run.job.slice(6);
        return pageHref(host === "*" ? "/inventory" : "/inventory/hosts/" + encodeURIComponent(host));
      }
      return folderHref(run.folder) + (run.dir ? "/" + run.dir : "") + "/" + encodeURIComponent(run.job);
    };
    var processRow = function (run) {
      var row = document.createElement("tr");
      row.dataset.runId = run.id;
      row.innerHTML =
        '<td class="mono nowrap" title="' + escapeHTML(run.id) + '">' + escapeHTML(String(run.id).slice(0, 8)) + "</td>" +
        '<td class="nowrap">' + escapeHTML(run.user_name || "") + "</td>" +
        '<td class="nowrap"><span class="state"><i class="dot ' + escapeHTML(run.state) + '"></i>' + escapeHTML(run.state) + "</span></td>" +
        '<td class="mono nowrap">' + escapeHTML(processClock(run)) + "</td>" +
        '<td class="mono nowrap" data-took data-started="' + processStarted(run) + '">' + processTook(run) + "</td>" +
        '<td class="key"><a href="' + escapeHTML(processHref(run)) + '">' + escapeHTML(runTitle(run)) + "</a></td>" +
        '<td class="desc">' + escapeHTML(run.title || "") + "</td>";
      return row;
    };
    // processesDrawn draws the process block while the table holds a run, and hides it empty.
    var processesDrawn = function () {
      if (processesBlock) processesBlock.hidden = processes.children.length === 0;
    };
    processesDrawn();
    onRuns(function (run) {
      var row = processes.querySelector('[data-run-id="' + CSS.escape(run.id) + '"]');
      if (ended(run.state)) {
        if (row) row.remove();
        processesDrawn();
        return;
      }
      if (!row) {
        processes.insertBefore(processRow(run), processes.firstChild);
        processesDrawn();
        return;
      }
      var state = row.querySelector(".state");
      if (state) state.innerHTML = '<i class="dot ' + escapeHTML(run.state) + '"></i>' + escapeHTML(run.state);
    });
    setInterval(function () {
      processes.querySelectorAll("tr[data-run-id] .dot.running").forEach(function (dot) {
        var cell = dot.closest("tr").querySelector("[data-took]");
        var started = Number(cell.dataset.started);
        if (started) cell.textContent = processTook({ started_at: new Date(started).toISOString() });
      });
    }, 1000);
  }

  // A table with col-hover lights the column under the pointer, every
  // cell of it, so a job is easy to follow down the folders.
  document.querySelectorAll("table.col-hover").forEach(function (table) {
    var hot = -1;
    var light = function (index) {
      if (index === hot) return;
      hot = index;
      table.querySelectorAll(".col-hot").forEach(function (cell) { cell.classList.remove("col-hot"); });
      if (index < 0) return;
      Array.prototype.forEach.call(table.rows, function (row) {
        var cell = row.cells[index];
        if (cell && row.cells.length > 1 && !row.hasAttribute("data-span")) cell.classList.add("col-hot");
      });
    };
    table.addEventListener("mouseover", function (event) {
      var cell = event.target.closest("td, th");
      if (cell && table.contains(cell)) light(cell.cellIndex);
    });
    table.addEventListener("mouseleave", function () { light(-1); });
  });

  // A file picker fills the field it names, so a key can be chosen or pasted.
  document.addEventListener("change", function (event) {
    var input = event.target.closest("input[type=file][data-read-into]");
    if (!input || !input.files[0]) return;
    var target = document.getElementById(input.dataset.readInto);
    var reader = new FileReader();
    reader.onload = function () { target.value = reader.result; };
    reader.readAsText(input.files[0]);
  });

  // --------------------------------------------------------------- clicks

  document.addEventListener("click", function (event) {
    var btn = event.target.closest("[data-run], [data-rerun], [data-attach], [data-replay], [data-stop], [data-kill], [data-stop-thread], [data-kill-thread], [data-delete], [data-empty-tree], [data-copy], [data-summarize-run], [data-restart]");
    if (!btn) return;
    // A link inside the element matched is a link: it navigates, it does
    // not run or attach for the element around it.
    var link = event.target.closest("a[href]");
    if (link && link !== btn && btn.contains(link)) return;

    if (btn.hasAttribute("data-copy")) {
      copy(btn.getAttribute("data-copy"), btn);
      return;
    }

    if (btn.hasAttribute("data-delete")) {
      event.preventDefault();
      confirm(btn.dataset.confirm || "Delete?", btn.dataset.confirmOk, btn.dataset.confirmPhrase).then(function (ok) {
        if (!ok) return;
        api("DELETE", btn.dataset.delete).then(function (res) {
          if (res.status >= 300) fail(btn, res);
          else next(btn.dataset.next, btn, "DELETE");
        });
      });
      return;
    }

    // data-empty-tree empties the whole artifact tree. It asks for the phrase
    // the route wants before it posts: the words a reader types are the only
    // thing between a click and every file, its history and the records.
    if (btn.hasAttribute("data-empty-tree")) {
      event.preventDefault();
      var phrase = btn.dataset.confirmPhrase || "delete all artifacts";
      confirm(btn.dataset.confirm || "Empty the artifact tree?", btn.dataset.confirmOk, phrase).then(function (ok) {
        if (!ok) return;
        api("POST", btn.dataset.emptyTree, { confirm: phrase }).then(function (res) {
          if (res.status >= 300) fail(btn, res);
          else next(btn.dataset.next, btn, "POST");
        });
      });
      return;
    }

    if (btn.hasAttribute("data-stop-thread")) {
      event.preventDefault();
      endThread(btn.dataset.stopThread, "stop");
      return;
    }
    if (btn.hasAttribute("data-kill-thread")) {
      event.preventDefault();
      confirm("Kill the Claude session? It stops right away.", "Kill").then(function (ok) { if (ok) endThread(btn.dataset.killThread, "kill"); });
      return;
    }

    if (btn.hasAttribute("data-restart")) {
      event.preventDefault();
      confirm(btn.dataset.confirm || "Restart from this reply?", btn.dataset.confirmOk || "Restart").then(function (ok) {
        if (!ok) return;
        btn.disabled = true;
        api("POST", "/api/threads/" + encodeURIComponent(btn.dataset.restart) + "/restart").then(function (res) {
          btn.disabled = false;
          if (res.status >= 300) {
            fail(btn, res);
            return;
          }
          if (btn.closest("[data-processes-block]")) {
            window.location.reload();
            return;
          }
          document.dispatchEvent(new CustomEvent("taskui:pane", { detail: { id: "" } }));
          refreshNotes();
        });
      });
      return;
    }

    if (btn.hasAttribute("data-stop")) {
      event.preventDefault();
      endRun(btn.dataset.stop, "stop");
      return;
    }
    if (btn.hasAttribute("data-kill")) {
      event.preventDefault();
      confirm("Kill the run? It stops right away and shows as killed.", "Kill").then(function (ok) { if (ok) endRun(btn.dataset.kill, "kill"); });
      return;
    }

    if (!dialog || !window.Terminal) return; // the plain links still work
    event.preventDefault();

    if (btn.hasAttribute("data-attach")) {
      attach(btn.dataset.attach);
      return;
    }
    // Summarize asks Claude about a run that ended, the question of Run
    // and summarize, and opens the window on the run: the chain moves it
    // on to Claude's run, 2/2, once that starts.
    if (btn.hasAttribute("data-summarize-run")) {
      var about = btn.dataset.summarizeRun;
      btn.disabled = true;
      api("POST", "/api/prompts", { run: about, prompt: btn.dataset.question }).then(function (res) {
        btn.disabled = false;
        if (res.status >= 300) { fail(btn, res); return; }
        btn.hidden = true;
        attach(about);
        if (session) session.changed = true;
      });
      return;
    }
    if (btn.hasAttribute("data-replay")) {
      replay(btn.dataset.replay, btn.dataset.replayTitle || "", btn.dataset.replayWho || "");
      return;
    }
    // Run again posts the run's ID and the server reads the inputs off
    // the row. A job answers the new run, which the window opens on; a
    // prompt answers the note it asked again in, whose run the notes
    // stream names, so the window opens on the run that was repeated and
    // the chain moves it on.
    if (btn.hasAttribute("data-rerun")) {
      var repeated = btn.dataset.rerun;
      var inThread = !!btn.closest("[data-thread-pane]");
      btn.disabled = true;
      api("POST", "/api/runs/" + encodeURIComponent(repeated) + "/rerun").then(function (res) {
        if (res.status >= 300) {
          btn.disabled = false;
          fail(btn, res);
          return;
        }
        // A thread follows the new turn on its own stream and draws it.
        if (inThread) return;
        btn.disabled = false;
        var opened = res.data && res.data.run_id
          ? res.data.run_id
          : (res.data && res.data.state !== undefined ? res.data.id : repeated);
        attach(opened);
        if (session) session.changed = true;
      });
      return;
    }
    var spec = {
      folder: btn.dataset.folder,
      dir: btn.dataset.dir || "",
      job: btn.dataset.job,
      title: btn.dataset.title || (btn.dataset.folder + " / " + btn.dataset.job),
      force: btn.hasAttribute("data-force"),
      summarize: btn.hasAttribute("data-summarize"),
      interactive: btn.hasAttribute("data-interactive"),
    };
    // A button may carry the args its run starts with.
    if (btn.dataset.runArgs) {
      try { spec.args = JSON.parse(btn.dataset.runArgs); } catch (e) { spec.args = []; }
    }
    // A job that takes args opens a field for them first, under its
    // row or the page head.
    if (btn.hasAttribute("data-args") && !spec.force) {
      argsLine(btn, spec);
      return;
    }
    // A Run that stops task-ui itself, compose up or down of its own
    // project, asks first.
    if (btn.dataset.confirm) {
      confirm(btn.dataset.confirm, btn.dataset.confirmOk || "Run").then(function (ok) { if (ok) start(spec); });
      return;
    }
    start(spec);
  });

  // ------------------------------------------------------------ args line

  // splitArgs reads a line as the server's argv.Split does, to show what
  // runs: blanks separate, quotes and backslashes group, nothing expands.
  // It returns the words, or null for a quote that does not close. The
  // server splits the line again and is the one that counts.
  function splitArgs(line) {
    var args = [], cur = "", started = false, quote = "", escaped = false;
    for (var i = 0; i < line.length; i++) {
      var c = line.charAt(i);
      if (escaped) {
        if (quote === '"' && c !== '"' && c !== "\\") cur += "\\";
        cur += c;
        escaped = false;
      } else if (quote === "'") {
        if (c === "'") quote = ""; else cur += c;
      } else if (c === "\\") {
        escaped = started = true;
      } else if (quote === '"') {
        if (c === '"') quote = ""; else cur += c;
      } else if (c === "'" || c === '"') {
        quote = c;
        started = true;
      } else if (c === " " || c === "\t") {
        if (started) { args.push(cur); cur = ""; started = false; }
      } else {
        cur += c;
        started = true;
      }
    }
    if (quote || escaped) return null;
    if (started) args.push(cur);
    return args;
  }

  // shownArg quotes a word that a shell would read otherwise, so the
  // preview reads as the argv it is.
  function shownArg(word) {
    if (/^[A-Za-z0-9_@%+=:,.\/-]+$/.test(word)) return word;
    return "'" + word.replace(/'/g, "'\\''") + "'";
  }

  // argsLine opens the field for the arguments of a job under the page's
  // head: what the job runs, the words typed after it as they reach it,
  // and Run.
  function argsLine(btn, spec) {
    var anchor = btn.closest(".page-head") || btn.parentNode;
    var dismiss = function (f) { (f.closest("tr.argsrow") || f).remove(); };
    var open = document.querySelector("form.argsline");
    if (open) {
      var same = open.dataset.job === spec.job && open.dataset.dir === spec.dir && open.dataset.folder === spec.folder;
      dismiss(open);
      if (same) return;
    }
    var cmd = btn.dataset.args;
    var form = document.createElement("form");
    form.className = "argsline";
    form.dataset.folder = spec.folder;
    form.dataset.dir = spec.dir;
    form.dataset.job = spec.job;
    form.innerHTML =
      '<div class="argsline-field"><code class="argsline-cmd"></code>' +
      '<input type="text" name="args" spellcheck="false" autocomplete="off" placeholder="arguments"></div>' +
      '<div class="argsline-foot"><span class="argsline-preview"></span>' +
      '<button type="button" class="btn btn-sm" data-args-cancel>Cancel</button>' +
      '<button type="submit" class="btn btn-primary btn-sm"><i class="ic ic-play" aria-hidden="true"></i>Run</button></div>';
    form.querySelector(".argsline-cmd").textContent = cmd;
    var input = form.querySelector("input");
    input.setAttribute("aria-label", "Arguments for " + spec.title);
    var preview = form.querySelector(".argsline-preview");
    var show = function () {
      var words = splitArgs(input.value);
      preview.classList.toggle("bad", words === null);
      if (words === null) {
        preview.textContent = "A quote isn't closed.";
        return;
      }
      preview.innerHTML = "Runs <code></code>. Each word is one argument; variables, globs and pipes don't expand.";
      preview.querySelector("code").textContent = [cmd].concat(words.map(shownArg)).join(" ");
    };
    input.addEventListener("input", show);
    input.addEventListener("keydown", function (event) {
      if (event.key === "Escape") dismiss(form);
    });
    form.querySelector("[data-args-cancel]").addEventListener("click", function () { dismiss(form); });
    form.addEventListener("submit", function (event) {
      event.preventDefault();
      if (splitArgs(input.value) === null) return;
      var run = Object.assign({}, spec, { args: input.value.trim() });
      dismiss(form);
      if (btn.dataset.confirm) {
        confirm(btn.dataset.confirm, btn.dataset.confirmOk || "Run").then(function (ok) { if (ok) start(run); });
        return;
      }
      start(run);
    });
    if (anchor.matches("tr")) {
      var row = document.createElement("tr");
      row.className = "argsrow";
      var cell = row.insertCell();
      cell.colSpan = anchor.cells.length;
      cell.appendChild(form);
      anchor.insertAdjacentElement("afterend", row);
    } else {
      anchor.insertAdjacentElement("afterend", form);
    }
    show();
    input.focus();
  }

  // ------------------------------------------------------------- output

  // The whole output of a finished run, flat: the recording replayed into
  // a terminal no one sees, with scrollback enough for every line, so what
  // redraws itself (a progress line, a pipeline tree) ends as it was last
  // drawn, and read back line by line with its colours into the page.
  function palette256(t) {
    var names = ["black", "red", "green", "yellow", "blue", "magenta", "cyan", "white"];
    var p = names.map(function (n) { return t[n]; }).concat(names.map(function (n) {
      return t["bright" + n.charAt(0).toUpperCase() + n.slice(1)];
    }));
    var steps = [0, 95, 135, 175, 215, 255];
    for (var i = 0; i < 216; i++) {
      p.push("rgb(" + steps[Math.floor(i / 36)] + "," + steps[Math.floor(i / 6) % 6] + "," + steps[i % 6] + ")");
    }
    for (var g = 0; g < 24; g++) {
      var v = 8 + g * 10;
      p.push("rgb(" + v + "," + v + "," + v + ")");
    }
    return p;
  }

  function cellColor(cell, fg, pal) {
    if (fg ? cell.isFgDefault() : cell.isBgDefault()) return "";
    var c = fg ? cell.getFgColor() : cell.getBgColor();
    if (fg ? cell.isFgRGB() : cell.isBgRGB()) {
      return "#" + ("000000" + c.toString(16)).slice(-6);
    }
    return pal[c] || "";
  }

  function outputHTML(term, pal) {
    var buf = term.buffer.active;
    var cell = buf.getNullCell();
    var lines = [];
    for (var y = 0; y < buf.length; y++) {
      var line = buf.getLine(y);
      var html = "", run = "", style = null;
      var flush = function () {
        if (!run) return;
        html += style ? '<span style="' + style + '">' + escapeHTML(run) + "</span>" : escapeHTML(run);
        run = "";
      };
      for (var x = 0; x < line.length; x++) {
        line.getCell(x, cell);
        if (cell.getWidth() === 0) continue;
        var fg = cellColor(cell, true, pal), bg = cellColor(cell, false, pal);
        if (cell.isInverse()) { var tmp = fg; fg = bg || "var(--term-bg)"; bg = tmp || "var(--term-fg)"; }
        var st = (fg ? "color:" + fg + ";" : "") + (bg ? "background:" + bg + ";" : "") +
          (cell.isBold() ? "font-weight:700;" : "") + (cell.isDim() ? "opacity:.6;" : "") +
          (cell.isItalic() ? "font-style:italic;" : "") + (cell.isUnderline() ? "text-decoration:underline;" : "");
        st = st || null;
        if (st !== style) { flush(); style = st; }
        run += cell.getChars() || " ";
      }
      flush();
      lines.push(html.replace(/(\s|&nbsp;)+$/, ""));
    }
    while (lines.length && lines[lines.length - 1] === "") lines.pop();
    return lines.join("\n");
  }

  // readOutputs fills each data-output block under root with the output
  // of its run, read from the recording.
  function readOutputs(root) {
    Array.prototype.forEach.call(root.querySelectorAll("[data-output]"), readOutput);
  }
  readOutputs(document);

  function readOutput(pre) {
    if (!window.Terminal) return;
    var id = pre.dataset.output;
    fetch("/api/runs/" + encodeURIComponent(id) + "/cast", { credentials: "same-origin" })
      .then(function (res) {
        if (!res.ok) throw new Error(res.status === 404 ? "no recording" : res.status === 410 ? "the recording expired under the Data retention settings" : "HTTP " + res.status);
        return res.text();
      })
      .then(function (text) {
        var out = [];
        text.split("\n").filter(Boolean).slice(1).forEach(function (line) {
          try {
            var ev = JSON.parse(line);
            if (ev[1] === "o") out.push(ev[2]);
          } catch (e) { /* torn last line */ }
        });
        var t = theme();
        var term = new window.Terminal({
          cols: parseInt(pre.dataset.cols, 10) || 120,
          rows: parseInt(pre.dataset.rows, 10) || 30,
          scrollback: 1000000,
          theme: t,
        });
        var host = document.createElement("div");
        host.style.cssText = "position:absolute;left:-10000px;top:0;width:10px;height:10px;overflow:hidden";
        document.body.appendChild(host);
        term.open(host);
        term.write(out.join(""), function () {
          pre.innerHTML = outputHTML(term, palette256(t)) || '<span class="faint">The run printed nothing.</span>';
          term.dispose();
          host.remove();
        });
      })
      .catch(function (err) {
        pre.innerHTML = '<span class="faint">Could not load the recording: ' + escapeHTML(err.message) + "</span>";
      });
  }

  // #run=<id> opens a run on load, so a window can be shared;
  // #start=<folder>/<job> starts one.
  (function openFromHash() {
    var match = /^#run=([0-9a-z]+)$/.exec(location.hash);
    if (match && dialog && window.Terminal) attach(match[1]);
    var start_ = /^#start=(.+)\/([^/]+)$/.exec(location.hash);
    if (start_ && dialog && window.Terminal) {
      history.replaceState(null, "", location.pathname + location.search);
      start({ folder: start_[1], job: start_[2], title: start_[1] + " / " + start_[2] });
    }
  })();

  // #args=<job>[;<line>] opens the arguments field of a job on the page,
  // the line typed in, so the field and what it runs can be shared.
  (function openArgsFromHash() {
    var match = /^#args=([^;]+)(?:;(.*))?$/.exec(location.hash);
    if (!match) return;
    var job = decodeURIComponent(match[1]);
    var btn = Array.prototype.find.call(document.querySelectorAll("[data-run][data-args]"), function (b) {
      return b.dataset.job === job;
    });
    if (!btn) return;
    btn.click();
    var input = document.querySelector("form.argsline input");
    if (input && match[2]) {
      input.value = decodeURIComponent(match[2]);
      input.dispatchEvent(new Event("input"));
    }
  })();

  // The sidebar is a drawer under the breakpoint. #menu opens it on load.
  var menuToggle = document.getElementById("menu-toggle");
  if (menuToggle) {
    var setMenu = function (open) {
      document.body.classList.toggle("menu-open", open);
      menuToggle.setAttribute("aria-expanded", open ? "true" : "false");
    };
    menuToggle.addEventListener("click", function () { setMenu(!document.body.classList.contains("menu-open")); });
    document.getElementById("menu-backdrop").addEventListener("click", function () { setMenu(false); });
    // Opened by the link it is simply open, without the slide: the page
    // is new, there is nothing to slide in from.
    if (location.hash === "#menu") {
      var side = document.getElementById("side");
      side.style.transition = "none";
      setMenu(true);
      requestAnimationFrame(function () { requestAnimationFrame(function () { side.style.transition = ""; }); });
    }
  }

  // The workspaces and projects in the sidebar fold on their chevron,
  // and the folded ones are remembered in this browser by their full
  // ID, so a workspace and a project in it fold apart. The open page's
  // project stays open.
  var FOLDED = "task-ui.folded";
  var folded = [];
  try { folded = JSON.parse(localStorage.getItem(FOLDED) || "[]"); } catch (e) { folded = []; }
  function bindFolds(root) {
    root.querySelectorAll("details[data-project]").forEach(function (project) {
      var id = project.dataset.project;
      if (folded.indexOf(id) >= 0 && !project.classList.contains("active")) project.open = false;
      project.addEventListener("toggle", function () {
        var i = folded.indexOf(id);
        if (project.open && i >= 0) folded.splice(i, 1);
        else if (!project.open && i < 0) folded.push(id);
        try { localStorage.setItem(FOLDED, JSON.stringify(folded)); } catch (e) { /* no storage */ }
      });
    });
  }
  var sideTree = document.querySelector("nav.folders");
  if (sideTree) bindFolds(sideTree);

  // A block with data-fold shows and hides its body on the toggle in
  // its heading. The folded blocks are remembered in this browser per
  // user; every block starts open.
  var FOLDS = "task-ui.folds." + (document.body.dataset.me || "");
  var folds = [];
  try { folds = JSON.parse(localStorage.getItem(FOLDS) || "[]"); } catch (e) { folds = []; }
  function setFold(block, open) {
    var button = block.querySelector(".fold-toggle");
    var body = document.getElementById(block.dataset.fold);
    if (!button || !body) return;
    button.setAttribute("aria-expanded", open ? "true" : "false");
    body.hidden = !open;
  }
  document.querySelectorAll("[data-fold]").forEach(function (block) {
    if (folds.indexOf(block.dataset.fold) >= 0) setFold(block, false);
  });
  document.addEventListener("click", function (event) {
    var button = event.target.closest(".fold-toggle");
    if (!button) return;
    var block = button.closest("[data-fold]");
    if (!block) return;
    var open = button.getAttribute("aria-expanded") !== "true";
    setFold(block, open);
    var i = folds.indexOf(block.dataset.fold);
    if (open && i >= 0) folds.splice(i, 1);
    else if (!open && i < 0) folds.push(block.dataset.fold);
    try { localStorage.setItem(FOLDS, JSON.stringify(folds)); } catch (e) { /* not remembered */ }
  });

  // The user menu closes when the page is clicked elsewhere.
  var userMenu = document.getElementById("user-menu");
  if (userMenu) {
    document.addEventListener("click", function (event) {
      if (userMenu.open && !userMenu.contains(event.target)) userMenu.removeAttribute("open");
    });
  }

  // ------------------------------------------------------------------ live

  // The sidebar follows the runs started anywhere on the instance: the
  // recents, the dots on the folders, and the frames on the dashboard.
  var recents = document.getElementById("recents");
  var known = null;
  // recentsMore is the rail's last slot, as the layout draws it: shown in
  // place of the last entry that fits when some don't.
  var recentsMore = '<a href="' + mount() + '/runs" class="recent more" data-recents-more hidden><i class="ic ic-list" aria-hidden="true"></i><span class="what"><b>All runs</b><small></small></span></a>';

  // renderRecents draws the threads, the runs nothing dispatched and the runs
  // of workflows, newest first, each run with the ones it dispatched counted.
  function renderRecents(runs, flows, threads) {
    if (!recents) return;
    var children = {};
    var owned = {};
    runs.forEach(function (r) {
      if (r.parent_id) children[r.parent_id] = (children[r.parent_id] || 0) + 1;
    });
    (threads || []).forEach(function (t) {
      if (t.run_id) owned[t.run_id] = true;
    });
    var entries = runs.filter(function (r) { return !r.parent_id && !owned[r.id] && !isPromptRun(r) && !isNoteRun(r); })
      .map(function (r) { return { run: r, at: r.updated_at || r.started_at || "", live: r.state === "running", children: children[r.id] || 0 }; })
      .concat((threads || []).map(function (t) { return { thread: t, at: t.updated_at || t.last_at || t.created_at || "", live: t.state === "working" }; }))
      .concat((flows || []).map(function (f) { return { flow: f, at: f.updated_at || f.started_at || "", live: f.state === "running" }; }));
    // What is working now goes first; the rest by the last time any of it moved.
    entries.sort(function (a, b) {
      if (!!a.live !== !!b.live) return a.live ? -1 : 1;
      return a.at < b.at ? 1 : a.at > b.at ? -1 : 0;
    });
    entries = entries.slice(0, 50);
    if (!entries.length) {
      recents.innerHTML = '<div class="empty">Runs started by anyone show up here.</div>';
      return;
    }
    var now = Date.now(), heading = "";
    recents.innerHTML = entries.map(function (e) {
      var label = hoursAgo(now - Date.parse(e.at));
      var head = label !== heading ? '<div class="recent-group">' + label + "</div>" : "";
      heading = label;
      return head + recentHTML(e);
    }).join("") + recentsMore;
    fitRecents();
  }

  // fitRecents hides the recents that run past the rail's column or the
  // bottom of the screen, at the first of the two it reaches, and a heading
  // left with no entry under it: the list is trimmed to fit. When it hides
  // any, the last slot that fits links to Runs and says how many more
  // there are, so the rail never ends silently.
  function fitRecents() {
    if (!recents) return;
    var rail = recents.closest(".rail-inner");
    if (!rail || !rail.offsetParent) return;
    // Where the rail starts on the page, measured from the page's top, so
    // the trim holds at any scroll position.
    var top = rail.getBoundingClientRect().top + window.scrollY;
    var limit = Math.min(rail.clientHeight, window.innerHeight - top);
    var more = recents.querySelector("[data-recents-more]");
    var items = Array.prototype.slice.call(recents.children).filter(function (item) { return item !== more; });
    var overflows = function (item) { return item.offsetTop + item.offsetHeight > limit; };
    if (more) more.hidden = true;
    items.forEach(function (item) { item.hidden = false; });
    items.forEach(function (item) {
      if (overflows(item)) item.hidden = true;
    });
    var hidden = items.filter(function (item) { return item.hidden && item.classList.contains("recent"); });
    if (more && hidden.length) {
      more.hidden = false;
      // The link takes the place of the last entries that fit until it
      // fits itself.
      var shown = items.filter(function (item) { return !item.hidden; });
      while (shown.length && overflows(more)) shown.pop().hidden = true;
      var count = items.filter(function (item) { return item.hidden && item.classList.contains("recent"); }).length;
      more.querySelector("small").textContent = count + " more";
    }
    for (var i = items.length - 1; i >= 0; i--) {
      var item = items[i];
      if (!item.classList.contains("recent-group") || item.hidden) continue;
      var next = item.nextElementSibling;
      if (!next || next.hidden || next === more || next.classList.contains("recent-group")) item.hidden = true;
    }
  }
  fitRecents();
  window.addEventListener("resize", fitRecents);

  // hoursAgo is the heading of a recent that started a while ago, in
  // milliseconds: whole hours, then whole days, as the page draws them.
  function hoursAgo(ms) {
    var hours = Math.floor((ms || 0) / 3600000);
    if (hours < 1) return "In the last hour";
    if (hours < 24) return (hours === 1 ? "1 hour" : hours + " hours") + " ago";
    var days = Math.floor(hours / 24);
    return (days === 1 ? "1 day" : days + " days") + " ago";
  }

  // userHTML is who ran it, as the template draws it: a mention after the place.
  function userHTML(name) {
    return name ? ' · <span class="mention">@' + escapeHTML(name) + "</span>" : "";
  }

  // stateClass is the class that colours a run's avatar by how it went.
  function stateClass(state) {
    return state ? " state-" + escapeHTML(state) : "";
  }

  // recentHTML draws one entry of the recents: a workflow run, a thread, or a run.
  function recentHTML(e) {
    if (e.thread) {
      var t = e.thread;
      return '<a href="' + pageHref("/threads/" + encodeURIComponent(t.id)) + '" class="recent' + stateClass(threadDot(t.state)) + '" title="' +
        escapeHTML("Open the thread: " + threadLabel(t) + ", " + t.user_name + ", " + (t.state || "a message")) + '">' +
        avatarHTML(t.user_name) +
        '<span class="what"><b>' + escapeHTML(threadLabel(t)) + '</b><small>' +
        iconHTML(t.workspace_id ? "prompt" : "note") + escapeHTML(t.dir || "board") + userHTML(t.user_name) + '</small></span>' +
        '<span class="recent-side">' +
        (t.messages ? '<span class="badge" title="' + t.messages + ' replies">' + t.messages + "</span>" : "") +
        (t.tokens ? '<span class="recent-ctx" title="Context: ' + t.tokens + ' tokens">' + tokenLabel(t.tokens) + " ctx</span>" : "") +
        "</span>" +
        (t.state === "working" ? '<i class="ic ic-pulse act live" title="Claude is working" aria-label="Working"></i>' : (t.state === "open" ? '<i class="ic ic-eye act" aria-hidden="true"></i>' : "")) +
        "</a>";
    }
    if (e.flow) {
      var f = e.flow;
      return '<a href="' + pageHref("/workflows/" + encodeURIComponent(f.workflow_id)) + '" class="recent flow' + stateClass(f.state) + '" title="' +
        escapeHTML("Workflow " + f.name + ", " + f.user_name + ", " + f.state) + '">' +
        avatarHTML(f.user_name) +
        '<span class="what"><b>' + escapeHTML(f.name) + '</b><small>' + iconHTML("flow") + 'workflow' + userHTML(f.user_name) + '</small></span>' +
        '<span class="recent-side"></span>' +
        (f.state === "running" ? '<i class="ic ic-eye act" aria-hidden="true"></i>' : "") +
        "</a>";
    }
    var r = e.run;
    var running = r.state === "running";
    return '<a href="' + mount() + "/runs/" + encodeURIComponent(r.id) + '" class="recent' + stateClass(r.state) + '" title="' +
      escapeHTML("Open " + runTitle(r) + ", " + r.user_name + ", " + r.state) + '">' +
      avatarHTML(r.user_name) +
      '<span class="what"><b>' + escapeHTML(runLead(r)) + '</b><small>' + iconHTML(runIcon(r)) + escapeHTML(runTrail(r)) + userHTML(r.user_name) + '</small></span>' +
      '<span class="recent-side">' +
      (e.children ? '<span class="badge" title="Runs it started">' + e.children + "</span>" : "") +
      "</span>" +
      (running ? '<i class="ic ic-' + (r.can_run ? "play" : "eye") + ' act" aria-hidden="true"></i>' : "") +
      "</a>";
  }

  // tokenLabel is a token count as the rail scans it: 950, 1.2k, 3.4M.
  function tokenLabel(n) {
    if (n >= 1000000) return (n / 1000000).toFixed(1) + "M";
    if (n >= 1000) return (n / 1000).toFixed(1) + "k";
    return String(n);
  }

  // threadLabel is what the rail calls a thread: the first line of what was asked.
  function threadLabel(t) {
    var line = String(t.body || "").split("\n")[0].replace(/^[#>*\s-]+/, "").trim();
    return line.length > 80 ? line.slice(0, 80) + "..." : line || "(no text)";
  }

  // threadDot is the state a thread's dot draws, as a run's state does.
  function threadDot(state) {
    if (state === "working") return "running";
    if (state === "open") return "queued";
    if (state === "done") return "ok";
    if (state === "failed") return "failed";
    return "";
  }

  // isPromptRun reports whether a run is a prompt's: @claude-prompt, or
  // internal/claude-prompt of an older thread.
  function isPromptRun(r) {
    return r.job === "@claude-prompt" || (r.folder === "internal" && r.job === "claude-prompt");
  }

  // isNoteRun reports whether a run is the Notes agent's: @claude-note, or
  // internal/claude-note of an older note.
  function isNoteRun(r) {
    return r.job === "@claude-note" || (r.folder === "internal" && r.job === "claude-note");
  }

  // runLead is what the rail calls a run: the user a thread answers as,
  // which tells two threads apart, else the job. model.Run.Lead draws the
  // first paint of the same row, and a host run names its host in the job.
  function runLead(r) {
    if ((isPromptRun(r) || isNoteRun(r)) && r.user_name) return "@" + r.user_name;
    return r.job;
  }

  // runTrail is what the rail says under runLead: the job of a thread's run
  // without the @, else the place.
  function runTrail(r) {
    if (isPromptRun(r) || isNoteRun(r)) return r.job.replace(/^@/, "");
    return runPlace(r);
  }

  // runIcon names the sprite the rail draws before runTrail, "" for a run
  // that is not a thread's.
  function runIcon(r) {
    if (isPromptRun(r)) return "prompt";
    if (isNoteRun(r)) return "note";
    return "";
  }

  // iconHTML is an icon as a line of the rail draws it, nothing for "".
  function iconHTML(name) {
    return name ? '<i class="ic ic-' + name + ' lead" aria-hidden="true"></i>' : "";
  }

  function poll() {
    if (document.hidden) return;
    Promise.all([api("GET", "/api/runs?limit=50"), api("GET", "/api/workflow-runs?limit=50"), api("GET", "/api/threads?live=1&limit=50")]).then(function (both) {
      var res = both[0], flows = both[1], threads = both[2];
      if (res.status !== 200 || !res.data.runs) return;
      var runs = res.data.runs;
      renderRecents(runs, flows.status === 200 ? flows.data.runs : [], threads.status === 200 ? (threads.data.threads || []) : []);
      var running = {}, runningJobs = {};
      runs.forEach(function (r) {
        if (r.state !== "running") return;
        running[r.folder] = true;
        runningJobs[r.folder + (r.dir ? "/" + r.dir : "") + "/" + r.job] = true;
      });
      document.querySelectorAll(".side [data-folder] > summary .dot").forEach(function (dot) {
        dot.classList.toggle("running", !!running[dot.closest("[data-folder]").dataset.folder]);
      });
      document.querySelectorAll(".side [data-job-key] .shebang").forEach(function (dot) {
        dot.classList.toggle("running", !!runningJobs[dot.parentElement.dataset.jobKey]);
      });
      var any = document.querySelector("[data-any-running]");
      if (any) any.classList.toggle("running", Object.keys(running).length > 0);
      // A prompt's run changes no page: its thread follows it, in the
      // header's panel or under a prompt box.
      var signature = runs.filter(function (r) { return !isPromptRun(r); }).map(function (r) { return r.id + ":" + r.state + ":" + r.attached; }).join(",");
      // Pages that list runs refresh when the set changes, unless a window
      // or the header's panel is open: a window refreshes the page when it
      // closes.
      if (known !== null && signature !== known && !session && !headerOpen() && !document.querySelector("dialog[open]") && document.querySelector("[data-live]")) {
        window.location.reload();
      }
      known = signature;
    }).catch(function () {});
  }

  // frameURL is where a run's frame is drawn: its last screen, or with
  // all its whole output so far.
  function frameURL(runId, all) {
    return "/api/runs/" + encodeURIComponent(runId) + "/frame.svg" + (all ? "?all=1" : "");
  }

  // Expand on a step's row asks the API for the run's whole output and
  // replaces the last screen with it; Collapse puts back the screen
  // it kept, with no request.
  document.addEventListener("click", function (event) {
    var btn = event.target.closest("[data-expand]");
    if (!btn) return;
    event.preventDefault();
    var frame = btn.closest(".what").querySelector(":scope > .frame");
    if (!frame) return;
    var open = btn.getAttribute("aria-expanded") !== "true";
    frame.classList.toggle("expanded", open);
    btn.setAttribute("aria-expanded", open ? "true" : "false");
    // The label keeps the line count it was drawn with: "Expand 120 lines".
    var label = btn.querySelector("span");
    if (!btn.dataset.label) btn.dataset.label = label ? label.textContent : "Expand";
    btn.innerHTML = "";
    btn.appendChild(icon(open ? "i-collapse" : "i-expand"));
    btn.appendChild(el("span", "", open ? "Collapse" : btn.dataset.label));
    if (!open) {
      delete frame.dataset.all;
      if (frame.screen !== undefined) frame.innerHTML = frame.screen;
      return;
    }
    frame.screen = frame.innerHTML;
    frame.dataset.all = "1";
    fetch(frameURL(btn.dataset.expand, true), { credentials: "same-origin" })
      .then(function (res) { return res.ok ? res.text() : null; })
      .then(function (svg) { if (svg && frame.dataset.all) frame.innerHTML = svg; })
      .catch(function () {});
  });

  // The frames are inline SVG, so they use the page's own faces; each
  // one is fetched again and swapped in place.
  function refreshFrames() {
    if (document.hidden) return;
    document.querySelectorAll(".frame[data-frame]").forEach(function (frame) {
      fetch(frameURL(frame.dataset.frame, frame.dataset.all), { credentials: "same-origin" })
        .then(function (res) { return res.ok ? res.text() : null; })
        .then(function (svg) { if (svg) frame.innerHTML = svg; })
        .catch(function () {});
    });
  }

  // watchFrames starts polling the frames once there is one to poll.
  var framesTimer = null;
  function watchFrames() {
    if (!framesTimer && document.querySelector(".frame[data-frame]")) framesTimer = setInterval(refreshFrames, 2000);
  }

  if (document.querySelector(".side")) {
    poll();
    setInterval(poll, 4000);
    watchFrames();
  }
})();
