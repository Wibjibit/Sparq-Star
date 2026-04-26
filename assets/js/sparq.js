// Sparq glue script.
//
// Runs after HTMX/Alpine load. Keeps the globals tiny on purpose: anything
// more than theme toggling, CSRF header wiring, and a live-region helper
// belongs in an Alpine component, not here.
//
// No frameworks, no build step. This file is served as-is from the embed FS.

(function () {
  "use strict";

  var THEME_KEY = "sparq-theme";
  var DEFAULT_THEME = "sparq-dark";
  var ALT_THEME = "sparq-light";

  function currentTheme() {
    try {
      var t = localStorage.getItem(THEME_KEY);
      if (t === "sparq-dark" || t === "sparq-light") {
        return t;
      }
    } catch (_) {
      // storage may be disabled; fall through to default.
    }
    return DEFAULT_THEME;
  }

  function applyTheme(theme) {
    var root = document.documentElement;
    root.setAttribute("data-theme", theme);
    var btns = document.querySelectorAll("[data-theme-toggle]");
    for (var i = 0; i < btns.length; i++) {
      btns[i].setAttribute("aria-pressed", theme === ALT_THEME ? "true" : "false");
    }
  }

  function toggleTheme() {
    var next = currentTheme() === DEFAULT_THEME ? ALT_THEME : DEFAULT_THEME;
    try {
      localStorage.setItem(THEME_KEY, next);
    } catch (_) {}
    applyTheme(next);
    announce("Theme set to " + (next === DEFAULT_THEME ? "dark" : "light"));
  }

  // ARIA live region helper. The region itself is in base.html; this function
  // writes to it and clears after a short delay so identical messages in a row
  // still get announced.
  function announce(msg) {
    var el = document.getElementById("sparq-live");
    if (!el) return;
    el.textContent = "";
    // Next tick so AT picks up the change.
    window.setTimeout(function () {
      el.textContent = msg;
    }, 20);
  }

  // Read a meta[name=csrf-token] once and attach it to every HTMX request.
  function wireCSRF() {
    if (!window.htmx) return;
    var meta = document.querySelector('meta[name="csrf-token"]');
    var token = meta ? meta.getAttribute("content") : "";
    if (!token) return;
    document.body.addEventListener("htmx:configRequest", function (evt) {
      evt.detail.headers["X-CSRF-Token"] = token;
    });
  }

  function onReady(fn) {
    if (document.readyState === "loading") {
      document.addEventListener("DOMContentLoaded", fn);
    } else {
      fn();
    }
  }

  onReady(function () {
    // Re-apply in case the pre-paint inline script raced with storage events.
    applyTheme(currentTheme());

    var toggles = document.querySelectorAll("[data-theme-toggle]");
    for (var i = 0; i < toggles.length; i++) {
      toggles[i].addEventListener("click", toggleTheme);
    }

    wireCSRF();
  });

  window.sparq = {
    announce: announce,
    toggleTheme: toggleTheme,
    currentTheme: currentTheme,
  };
})();
