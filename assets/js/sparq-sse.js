// Tiny SSE client for Sparq. Opens an EventSource to /events/calls, routes
// named events to DOM-updating handlers, and shows a disconnected banner
// after consecutive failures. No framework, no bundler. Served as-is from
// the embed FS.

(function () {
  "use strict";

  var DISCONNECT_THRESHOLD = 3;
  var BANNER_ID = "sparq-sse-banner";

  function fmtMs(ms) {
    if (ms == null) return "";
    var d = new Date(ms);
    var h = String(d.getHours()).padStart(2, "0");
    var m = String(d.getMinutes()).padStart(2, "0");
    var s = String(d.getSeconds()).padStart(2, "0");
    return h + ":" + m + ":" + s;
  }

  function fmtDuration(ms) {
    if (ms == null) return "";
    var s = Math.round(ms / 1000);
    if (s < 60) return s + "s";
    var m = Math.floor(s / 60);
    var r = s % 60;
    return m + "m" + String(r).padStart(2, "0") + "s";
  }

  function escapeHTML(s) {
    if (s == null) return "";
    return String(s)
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;")
      .replace(/'/g, "&#39;");
  }

  function setActiveCall(data) {
    var card = document.getElementById("sparq-active-call");
    if (!card) return;
    card.setAttribute("data-active", "true");
    card.setAttribute("data-mode", (data.mode || "").toLowerCase());
    var mode = escapeHTML(data.mode || "");
    var src = escapeHTML(data.src || "");
    var dst = escapeHTML(data.dst || "");
    var source = escapeHTML(data.source || "");
    card.innerHTML =
      '<div class="card-body p-6">' +
        '<header class="flex items-center justify-between mb-4">' +
          '<div class="flex items-center gap-2">' +
            '<span class="text-xs uppercase tracking-wide text-text-muted">Active call</span>' +
          '</div>' +
          '<span class="mode-pill mode-' + mode.toLowerCase() + '" data-state="linked">' +
            '<span class="font-mono">' + mode + '</span>' +
          '</span>' +
        '</header>' +
        '<div class="grid grid-cols-[1fr_auto_1fr] items-center gap-4">' +
          '<div class="flex flex-col items-start">' +
            '<span class="text-[0.65rem] uppercase tracking-wide text-text-subtle">From (' + source + ')</span>' +
            '<span class="font-mono text-2xl font-semibold text-text">' + src + '</span>' +
          '</div>' +
          '<div class="text-text-muted">&rarr;</div>' +
          '<div class="flex flex-col items-end">' +
            '<span class="text-[0.65rem] uppercase tracking-wide text-text-subtle">To</span>' +
            '<span class="font-mono text-2xl font-semibold text-text">' + dst + '</span>' +
          '</div>' +
        '</div>' +
      '</div>';
  }

  function clearActiveCall() {
    var card = document.getElementById("sparq-active-call");
    if (!card) return;
    card.setAttribute("data-active", "false");
    card.innerHTML =
      '<div class="card-body p-6">' +
        '<div class="flex flex-col items-center justify-center gap-3 py-10 text-center">' +
          '<div class="text-sm font-medium text-text">No active call</div>' +
          '<div class="text-xs text-text-muted">Waiting for RF or network traffic.</div>' +
        '</div>' +
      '</div>';
  }

  function renderCallRow(c) {
    var mode = escapeHTML(c.mode || "");
    var src = escapeHTML(c.src || "");
    var dst = escapeHTML(c.dst || "");
    var started = fmtMs(c.started_at);
    var duration = fmtDuration(c.duration_ms);
    return (
      '<li class="flex items-center justify-between gap-2 border-b border-border py-2 text-xs last:border-0" data-call-id="' +
      escapeHTML(c.id || "") +
      '" data-uuid="' +
      escapeHTML(c.uuid || "") +
      '">' +
      '<span class="font-mono text-text">' + src + '</span>' +
      '<span class="text-text-muted">&rarr; ' + dst + '</span>' +
      '<span class="font-mono text-text-subtle">' + mode + '</span>' +
      '<span class="font-mono text-text-subtle">' + started + '</span>' +
      '<span class="font-mono text-text-subtle">' + duration + '</span>' +
      '</li>'
    );
  }

  function renderRecent(calls) {
    var list = document.getElementById("sparq-last-heard");
    if (!list) return;
    if (!calls || calls.length === 0) {
      list.innerHTML = '<li class="py-6 text-center text-xs text-text-muted">No recent activity.</li>';
      return;
    }
    list.innerHTML = calls.map(renderCallRow).join("");
  }

  function prependCall(data) {
    var list = document.getElementById("sparq-last-heard");
    if (!list) return;
    var placeholder = list.querySelector("li.text-center");
    if (placeholder) list.innerHTML = "";
    var row = renderCallRow({
      uuid: data.uuid,
      mode: data.mode,
      src: data.src,
      dst: data.dst,
      source: data.source,
      started_at: data.started_at,
    });
    list.insertAdjacentHTML("afterbegin", row);
    while (list.children.length > 50) {
      list.removeChild(list.lastElementChild);
    }
  }

  function updateEndedRow(data) {
    if (!data || !data.uuid) return;
    var list = document.getElementById("sparq-last-heard");
    if (!list) return;
    var row = list.querySelector('li[data-uuid="' + data.uuid + '"]');
    if (!row) return;
    var cells = row.querySelectorAll("span");
    if (cells.length >= 5 && data.duration_ms != null) {
      cells[cells.length - 1].textContent = fmtDuration(data.duration_ms);
    }
  }

  function ensureBanner() {
    var b = document.getElementById(BANNER_ID);
    if (b) return b;
    b = document.createElement("div");
    b.id = BANNER_ID;
    b.setAttribute("role", "status");
    b.className =
      "fixed inset-x-0 top-0 z-50 hidden bg-amber-500/90 px-4 py-2 text-center text-sm text-black shadow";
    b.textContent = "Live updates disconnected — retrying…";
    document.body.appendChild(b);
    return b;
  }

  function showBanner() {
    ensureBanner().classList.remove("hidden");
  }
  function hideBanner() {
    ensureBanner().classList.add("hidden");
  }

  function connect() {
    if (!("EventSource" in window)) return null;
    var es = new EventSource("/events/calls");
    var consecutiveErrors = 0;

    es.addEventListener("open", function () {
      consecutiveErrors = 0;
      hideBanner();
    });

    es.addEventListener("calls.recent", function (e) {
      try {
        var p = JSON.parse(e.data);
        renderRecent(p.calls || []);
      } catch (err) {
        console.warn("sparq-sse: bad calls.recent payload", err);
      }
    });

    es.addEventListener("call.started", function (e) {
      try {
        var p = JSON.parse(e.data);
        setActiveCall(p);
        prependCall(p);
        if (window.sparq && window.sparq.announce) {
          window.sparq.announce((p.mode || "") + " call from " + (p.src || ""));
        }
      } catch (err) {
        console.warn("sparq-sse: bad call.started payload", err);
      }
    });

    es.addEventListener("call.ended", function (e) {
      try {
        var p = JSON.parse(e.data);
        clearActiveCall();
        updateEndedRow(p);
      } catch (err) {
        console.warn("sparq-sse: bad call.ended payload", err);
      }
    });

    es.addEventListener("overflow", function (e) {
      console.warn("sparq-sse: overflow", e.data);
    });

    es.addEventListener("error", function () {
      consecutiveErrors++;
      if (consecutiveErrors >= DISCONNECT_THRESHOLD) {
        showBanner();
      }
    });

    return es;
  }

  function onReady(fn) {
    if (document.readyState === "loading") {
      document.addEventListener("DOMContentLoaded", fn);
    } else {
      fn();
    }
  }

  onReady(function () {
    if (!document.getElementById("sparq-active-call") && !document.getElementById("sparq-last-heard")) {
      return;
    }
    connect();
  });
})();
