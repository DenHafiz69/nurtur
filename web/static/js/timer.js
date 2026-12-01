/* Nurtur client behaviour.
 *
 * The server is authoritative. This file only:
 *   - ticks the running clock from server timestamps,
 *   - mirrors the active timer in localStorage for fast recovery,
 *   - reconciles with /partials/feed/timer on resume,
 *   - handles the theme toggle, the quick-log sheet, <dialog>, toasts, and
 *     relative labels.
 *
 * No inline handlers: the CSP allows only this file plus the tiny theme
 * bootstrap nonce in <head>.
 */
(function () {
  "use strict";

  var CACHE_KEY = "nurtur.timer.v1";
  var THEME_KEY = "nurtur.theme";
  var FEED_ALERT_KEY = "nurtur.feedAlert.v1";

  /* ---------- HTMX configuration ---------- */

  if (window.htmx) {
    // htmx injects a <style> block for indicators by default, which a strict
    // style-src 'self' CSP correctly blocks. The rules live in app.css instead.
    htmx.config.includeIndicatorStyles = false;
    // Do not persist page HTML in localStorage. The pages hold baby data and
    // must not outlive the passcode gate; a history miss refetches instead.
    htmx.config.historyCacheSize = 0;
    // Swap validation errors (422) into the dialog instead of treating them as
    // transport failures. The server supplies HX-Retarget for those responses.
    htmx.config.responseHandling = [
      { code: "204", swap: false },
      { code: "[23]..", swap: true },
      { code: "422", swap: true, error: false },
      { code: "[45]..", swap: false, error: true }
    ];
  }

  /* ---------- Theme ---------- */

  var THEME_MODES = ["auto", "day", "night"];

  function resolveTheme(mode) {
    if (mode === "day" || mode === "night") return mode;
    var hour = new Date().getHours();
    if (hour >= 21 || hour < 7) return "night";
    var stored = null;
    try { stored = localStorage.getItem(THEME_KEY); } catch (e) {}
    var prefersDark = window.matchMedia && window.matchMedia("(prefers-color-scheme: dark)").matches;
    if (!stored && prefersDark) return "night";
    return "day";
  }

  // nextThemeMode skips modes that would render the same theme. Without this,
  // clicking from night to auto at night appears to do nothing, so going back
  // to day needs a second click.
  function nextThemeMode(mode) {
    var theme = resolveTheme(mode);
    var index = THEME_MODES.indexOf(mode);
    for (var step = 1; step <= THEME_MODES.length; step++) {
      var candidate = THEME_MODES[(index + step) % THEME_MODES.length];
      if (resolveTheme(candidate) !== theme) return candidate;
    }
    return THEME_MODES[(index + 1) % THEME_MODES.length];
  }

  function syncThemeToggles(mode) {
    var next = nextThemeMode(mode);
    document.querySelectorAll("[data-theme-toggle]").forEach(function (button) {
      button.setAttribute("aria-label", "Theme: " + mode + ". Activate for " + next + ".");
      button.setAttribute("title", "Theme: " + mode);
    });
  }

  function applyTheme(mode, persist) {
    var theme = resolveTheme(mode);
    var root = document.documentElement;
    root.dataset.theme = theme;
    root.dataset.themeMode = mode;

    var meta = document.querySelector('meta[name="theme-color"]');
    if (meta) meta.setAttribute("content", theme === "night" ? "#1a1621" : "#fff8f0");

    syncThemeToggles(mode);

    if (persist) {
      try { localStorage.setItem(THEME_KEY, mode); } catch (e) {}
    }
  }

  function currentThemeMode() {
    var mode = document.documentElement.dataset.themeMode;
    return THEME_MODES.indexOf(mode) >= 0 ? mode : "auto";
  }

  // The Theme card lives inside the settings panel, which htmx replaces after
  // every settings save. Delegating the click keeps the freshly swapped button
  // working instead of leaving it without a listener.
  document.addEventListener("click", function (event) {
    var button = event.target.closest ? event.target.closest("[data-theme-toggle]") : null;
    if (!button) return;
    applyTheme(nextThemeMode(currentThemeMode()), true);
  });
  applyTheme(currentThemeMode(), false);
  window.setInterval(function () {
    if (currentThemeMode() === "auto") applyTheme("auto", false);
  }, 60 * 1000);

  /* ---------- Quick-log dock ---------- */

  // The quick log is a sheet above the tab bar. It starts closed and closing
  // is never persisted: a reload or tab change always returns to the button.
  var dockDrawer = document.querySelector(".dock-drawer");
  var dockScrim = document.querySelector(".dock-scrim");

  function focusQuickLog() {
    var quick = document.querySelector("[data-quick-log-toggle]");
    if (quick) quick.focus({ preventScroll: true });
  }

  // Keep the running activity row and the quick-log button in step with the
  // sheet, even after an OOB swap replaces the row or a boosted tab swaps the
  // page body.
  function syncDockExpanded() {
    var expanded = !!(dockDrawer && dockDrawer.open);
    document.querySelectorAll("[data-open-dock]").forEach(function (row) {
      row.setAttribute("aria-expanded", expanded ? "true" : "false");
    });
    var quick = document.querySelector("[data-quick-log-toggle]");
    if (quick) {
      quick.classList.toggle("is-open", expanded);
      quick.setAttribute("aria-expanded", expanded ? "true" : "false");
      quick.setAttribute("aria-label", expanded ? "Close quick log" : "Open quick log");
    }
    if (dockScrim) dockScrim.hidden = !expanded;
    document.body.classList.toggle("dock-open", expanded);
  }

  function setDockOpen(open) {
    if (!dockDrawer || dockDrawer.open === open) return;
    dockDrawer.open = open;
  }

  if (dockDrawer) {
    dockDrawer.addEventListener("toggle", syncDockExpanded);
    syncDockExpanded();
  }

  // Tabs and reloads always return quick logging to its closed button.
  function syncDockView() {
    setDockOpen(false);
  }

  // Tapping the running activity's row opens the same quick-log sheet as the
  // floating button, so the actions for that activity stay one tap away.
  document.addEventListener("click", function (event) {
    var row = event.target.closest ? event.target.closest("[data-open-dock]") : null;
    if (!row || !dockDrawer) return;
    event.preventDefault();
    dockDrawer.open = true;
    var close = dockDrawer.querySelector("[data-dock-close]") || dockDrawer.querySelector(".dock-toggle");
    if (close) close.focus({ preventScroll: true });
  });

  // The + stays put above the tab bar. When the sheet is open it reads as an
  // X and the same tap collapses quick logging.
  document.addEventListener("click", function (event) {
    var button = event.target.closest ? event.target.closest("[data-quick-log-toggle]") : null;
    if (!button || !dockDrawer) return;
    event.preventDefault();
    var opening = !dockDrawer.open;
    dockDrawer.open = opening;
    if (opening) {
      var close = dockDrawer.querySelector("[data-dock-close]");
      if (close) close.focus({ preventScroll: true });
    }
  });

  // The sheet's close button and the dimmed background both collapse it.
  document.addEventListener("click", function (event) {
    var closer = event.target.closest ? event.target.closest("[data-dock-close]") : null;
    if (!closer || !dockDrawer || !dockDrawer.open) return;
    event.preventDefault();
    dockDrawer.open = false;
    focusQuickLog();
  });

  document.addEventListener("keydown", function (event) {
    if (event.key !== "Escape" || !dockDrawer || !dockDrawer.open) return;
    if (document.querySelector("dialog.sheet[open]")) return;
    event.preventDefault();
    dockDrawer.open = false;
    focusQuickLog();
  });

  /* ---------- Tab navigation ---------- */

  // Tabs swap only <main> through htmx so the dock, timer, and header stay put
  // instead of reloading the whole document on every tap.
  var tabNavigationPending = false;
  var tabNavigationTarget = "";
  var tabNavigationPath = "";

  function pathOf(link) {
    try {
      var path = new URL(link.href, location.origin).pathname;
      return path.length > 1 ? path.replace(/\/+$/, "") : path;
    } catch (e) {
      return "";
    }
  }

  function currentPath(path) {
    var here = path || location.pathname;
    return here.length > 1 ? here.replace(/\/+$/, "") : here;
  }

  // Paint the selected tab immediately on tap. The dock is deliberately left
  // alone here: revealing it before the new page arrives flashes the floating
  // + button over the page being left behind.
  function syncTabHighlight(path) {
    var here = currentPath(path);
    document.querySelectorAll(".tabbar-link").forEach(function (link) {
      var active = pathOf(link) === here;
      link.classList.toggle("is-active", active);
      if (active) link.setAttribute("aria-current", "page");
      else link.removeAttribute("aria-current");
    });
  }

  // Keep the body's view in step with the URL. The page body arrives from the
  // server with the same value, but a boosted tab swap only replaces <main>,
  // so the old value would otherwise keep the Home-only quick-log button
  // visible on History and Settings.
  function viewForPath(path) {
    switch (currentPath(path)) {
      case "/album":
        return "album";
      case "/timeline":
        return "timeline";
      case "/insights":
        return "insights";
      case "/settings":
        return "settings";
      case "/changelog":
        return "changelog";
      case "/":
        return "";
      default:
        return "";
    }
  }

  // After the body has swapped, bring the rest of the shell in step.
  function syncPageChrome(path) {
    var here = currentPath(path);
    document.body.dataset.view = viewForPath(here);
    syncTabHighlight(path);
    syncDockView(here);
  }

  document.addEventListener("click", function (event) {
    var link = event.target.closest ? event.target.closest(".tabbar-link") : null;
    if (!link || event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
    tabNavigationPending = true;
    tabNavigationTarget = link.href;
    tabNavigationPath = pathOf(link);
    // Paint the destination tab immediately and drop a toast from the page
    // being left behind; the page and the dock follow a moment later.
    clearToast();
    syncTabHighlight(tabNavigationPath);
  });

  // Back and forward move between tabs without a full reload, so put the tab
  // bar back in step with the URL. The dock waits for the restored body.
  window.addEventListener("popstate", function () {
    window.requestAnimationFrame(function () {
      syncTabHighlight();
    });
  });

  /* ---------- Time formatting (mirrors internal/view) ---------- */

  function pad2(n) {
    return n < 10 ? "0" + n : "" + n;
  }

  function formatTimer(elapsedMs) {
    var total = Math.floor(Math.max(0, elapsedMs) / 1000);
    var hours = Math.floor(total / 3600);
    var mins = Math.floor((total % 3600) / 60);
    var secs = total % 60;
    if (hours > 0) return hours + ":" + pad2(mins) + ":" + pad2(secs);
    return pad2(mins) + ":" + pad2(secs);
  }

  function formatDurationShort(elapsedMs) {
    var minutes = Math.floor(Math.max(0, elapsedMs) / 60000);
    var hours = Math.floor(minutes / 60);
    var mins = minutes % 60;
    if (hours > 0) return hours + "h " + pad2(mins) + "m";
    return mins + "m";
  }

  function formatAgo(elapsedMs) {
    var ms = Math.max(0, elapsedMs);
    if (ms < 60000) return "just now";
    var minutes = Math.floor(ms / 60000);
    if (minutes < 60) return minutes + "m ago";
    var hours = Math.floor(minutes / 60);
    var rem = minutes % 60;
    if (hours < 24) return rem === 0 ? hours + "h ago" : hours + "h " + pad2(rem) + "m ago";
    var days = Math.floor(hours / 24);
    var remHours = hours % 24;
    return remHours === 0 ? days + "d ago" : days + "d " + remHours + "h ago";
  }

  /* ---------- Cached timer ---------- */

  var timerState = {
    key: null,
    feedId: null,
    side: null,
    startedAt: 0,
    offset: 0
  };
  var cachedTimer = loadCache();
  var isOffline = false;
  var labelOffset = serverOffsetFromBody();

  function serverOffsetFromBody() {
    var rendered = Date.parse(document.body.dataset.serverNow || "");
    return isFinite(rendered) ? Date.now() - rendered : 0;
  }

  function loadCache() {
    try {
      var raw = localStorage.getItem(CACHE_KEY);
      if (!raw) return null;
      var value = JSON.parse(raw);
      if (!value || !value.feedId || !value.startedAt) return null;
      if (!isFinite(Date.parse(value.startedAt))) return null;
      if (!isFinite(Number(value.serverOffset))) return null;
      return {
        feedId: String(value.feedId),
        side: value.side === "right" ? "right" : "left",
        startedAt: value.startedAt,
        serverOffset: Number(value.serverOffset)
      };
    } catch (e) {
      return null;
    }
  }

  function saveCache(state) {
    cachedTimer = {
      feedId: String(state.feedId),
      side: state.side === "right" ? "right" : "left",
      startedAt: new Date(state.startedAt).toISOString(),
      serverOffset: state.offset
    };
    try { localStorage.setItem(CACHE_KEY, JSON.stringify(cachedTimer)); } catch (e) {}
  }

  function clearCache() {
    cachedTimer = null;
    try { localStorage.removeItem(CACHE_KEY); } catch (e) {}
  }

  /* ---------- Server-authoritative ticking ---------- */

  var lastAnnounceAt = 0;
  var lastAnnouncedMinute = -1;
  var lastOffsetKey = null;

  function timerCard() {
    return document.getElementById("timer-card");
  }

  function timerPaused(card) {
    return !!card && card.dataset.paused === "true";
  }

  function syncFromCard(card) {
    var feedId = card.dataset.feedId;
    if (!feedId) return null;

    var startedAt = Date.parse(card.dataset.startedAt || "");
    if (!isFinite(startedAt)) return null;

    var serverNow = Date.parse(card.dataset.serverNow || "");
    var key = [feedId, card.dataset.side, card.dataset.startedAt, card.dataset.serverNow].join("|");

    if (key !== timerState.key) {
      timerState.key = key;
      timerState.feedId = feedId;
      timerState.side = card.dataset.side === "right" ? "right" : "left";
      timerState.startedAt = startedAt;
      timerState.offset = Date.now() - (isFinite(serverNow) ? serverNow : Date.now());
      saveCache(timerState);
      if (lastOffsetKey !== key) {
        lastAnnouncedMinute = -1;
        lastOffsetKey = key;
      }
    }
    return timerState;
  }

  function announce(elapsedMs) {
    var now = Date.now();
    if (now - lastAnnounceAt < 30000) return;

    var minutes = Math.floor(elapsedMs / 60000);
    if (minutes === lastAnnouncedMinute) return;

    var live = document.getElementById("timer-announcer");
    if (!live) return;

    lastAnnounceAt = now;
    lastAnnouncedMinute = minutes;
    var side = timerState.side === "right" ? "right" : "left";
    var spoken = minutes < 1 ? "less than a minute" : minutes + (minutes === 1 ? " minute" : " minutes");
    live.textContent = "Nursing " + side + ", " + spoken + ".";
  }

  function activeTimerElapsed() {
    return Math.max(0, Date.now() - timerState.offset - timerState.startedAt);
  }

  // Any element with data-live-since ticks using the server's clock offset.
  // The sleep pill and the sheets use this; the feed card has its own cache.
  function tickLiveClocks() {
    document.querySelectorAll("[data-live-since]").forEach(function (el) {
      var since = Date.parse(el.dataset.liveSince || "");
      if (!isFinite(since)) return;
      var digits = el.querySelector("[data-live-digits]");
      if (!digits) return;
      if (!isFinite(el.__nurturServerOffset)) {
        var serverNow = Date.parse(el.dataset.liveServerNow || "");
        el.__nurturServerOffset = isFinite(serverNow) ? Date.now() - serverNow : labelOffset;
      }
      var text = formatTimer(Date.now() - el.__nurturServerOffset - since);
      if (digits.textContent !== text) digits.textContent = text;
    });
  }

  function tick() {
    tickLiveClocks();
    var card = timerCard();
    if (card) syncBodyFeedState(card);

    if (card) {
      if (card.dataset.feedId && !timerPaused(card)) {
        var state = syncFromCard(card);
        if (state) {
          var digits = card.querySelector("[data-timer-digits]");
          if (digits) {
            var elapsed = activeTimerElapsed();
            var text = formatTimer(elapsed);
            if (digits.textContent !== text) digits.textContent = text;
            announce(elapsed);
          }
          hideCachedHint(card);
          var liveSource = feedAlertFromCard(card);
          if (liveSource) feedAlertTick(liveSource);
          else clearFeedAlertIfIdle();
        }
      } else if (timerPaused(card)) {
        // Keep the cached timer and the alert marker out of the way while
        // paused, but do not forget when the last ping happened. Resuming
        // should not replay milestones that were already announced.
        hideCachedHint(card);
      } else {
        showCachedHint(card);
        clearFeedAlertIfIdle();
      }
      updateOfflineHint();
      return;
    }

    // Settings has no timer card; the body carries the active feed so the ping
    // still fires while the user changes a setting mid-feed.
    var bodySource = feedAlertFromBody();
    if (bodySource) {
      feedAlertTick(bodySource);
    } else if (!document.body || document.body.dataset.feedPaused !== "true") {
      clearFeedAlertIfIdle();
    }
  }

  function showCachedHint(card) {
    var hint = card.querySelector("[data-cached-timer]");
    if (!hint) return;
    if (!cachedTimer) {
      hint.hidden = true;
      return;
    }
    var elapsed = Date.now() - cachedTimer.serverOffset - Date.parse(cachedTimer.startedAt);
    hint.textContent = "Nursing " + cachedTimer.side + " · " + formatTimer(elapsed) + " · checking…";
    hint.hidden = false;
  }

  function hideCachedHint(card) {
    var hint = card.querySelector("[data-cached-timer]");
    if (hint) hint.hidden = true;
  }

  function updateOfflineHint() {
    var card = timerCard();
    if (!card) return;
    var hint = card.querySelector("[data-offline-hint]");
    if (!hint) return;
    var show = isOffline && !timerPaused(card) && (!!card.dataset.feedId || !!cachedTimer);
    hint.hidden = !show;
  }

  /* ---------- Nursing alert ---------- */

  // A feed pings at every multiple of the configured threshold. The marker is
  // keyed by feed ID so a new feeding re-arms the alert, while a reload or a
  // backgrounded tab resumes at the next milestone without a burst.
  function feedAlertFromCard(card) {
    if (timerPaused(card)) return null;
    var total = parseInt(card.dataset.feedTotalMs || "", 10);
    var serverNow = Date.parse(card.dataset.serverNow || "");
    var minutes = parseAlertMinutes(card.dataset.alertMinutes);
    if (!isFinite(total) || !isFinite(serverNow) || !minutes) return null;
    return {
      feedId: String(card.dataset.feedId),
      minutes: minutes,
      elapsed: function () {
        return Math.max(0, total + (Date.now() - timerState.offset - serverNow));
      }
    };
  }

  function feedAlertFromBody() {
    var body = document.body;
    if (!body || !body.dataset.activeFeedId) return null;
    if (body.dataset.feedPaused === "true") return null;
    var total = parseInt(body.dataset.feedTotalMs || "", 10);
    var serverNow = Date.parse(body.dataset.serverNow || "");
    // The settings panel is swapped in place, so read its fresh value first.
    var panel = document.getElementById("settings-panel");
    var raw = panel && panel.dataset.alertMinutes ? panel.dataset.alertMinutes : body.dataset.alertMinutes;
    var minutes = parseAlertMinutes(raw);
    if (!isFinite(total) || !isFinite(serverNow) || !minutes) return null;
    return {
      feedId: String(body.dataset.activeFeedId),
      minutes: minutes,
      elapsed: function () {
        return Math.max(0, total + (Date.now() - labelOffset - serverNow));
      }
    };
  }

  // Boosted tab navigation keeps <body> alive, so mirror the timer card's feed
  // state onto it for fallbacks that only have the body to read.
  function syncBodyFeedState(card) {
    var body = document.body;
    if (!card || !body) return;
    if (card.dataset.feedId) {
      body.dataset.activeFeedId = card.dataset.feedId;
      body.dataset.feedTotalMs = card.dataset.feedTotalMs || "";
      if (card.dataset.serverNow) body.dataset.serverNow = card.dataset.serverNow;
      if (card.dataset.alertMinutes) body.dataset.alertMinutes = card.dataset.alertMinutes;
      if (card.dataset.paused === "true") body.dataset.feedPaused = "true";
      else delete body.dataset.feedPaused;
      return;
    }
    delete body.dataset.activeFeedId;
    delete body.dataset.feedTotalMs;
    delete body.dataset.feedPaused;
  }

  function parseAlertMinutes(raw) {
    var minutes = parseInt(raw || "", 10);
    if (!isFinite(minutes) || minutes < 0) return 0;
    return minutes;
  }

  // Keep the marker in memory between ticks; localStorage is only touched on
  // load and on a milestone change.
  var feedAlertState = null;
  var feedAlertLoaded = false;

  function loadFeedAlert() {
    if (feedAlertLoaded) return feedAlertState;
    feedAlertLoaded = true;
    try {
      var raw = localStorage.getItem(FEED_ALERT_KEY);
      if (!raw) return null;
      var value = JSON.parse(raw);
      if (!value || !value.feedId) return null;
      var minutes = parseAlertMinutes(value.minutes);
      var index = parseInt(value.lastIndex, 10);
      if (!minutes || !isFinite(index) || index < 0) return null;
      feedAlertState = { feedId: String(value.feedId), minutes: minutes, lastIndex: index };
      return feedAlertState;
    } catch (e) {
      return null;
    }
  }

  function saveFeedAlert(alert) {
    feedAlertState = alert;
    feedAlertLoaded = true;
    try { localStorage.setItem(FEED_ALERT_KEY, JSON.stringify(alert)); } catch (e) {}
  }

  function clearFeedAlertIfIdle() {
    if (loadFeedAlert()) {
      feedAlertState = null;
      feedAlertLoaded = true;
      try { localStorage.removeItem(FEED_ALERT_KEY); } catch (e) {}
    }
  }

  function feedAlertTick(source) {
    var elapsedMs = source.elapsed();
    var index = Math.floor(elapsedMs / (source.minutes * 60000));
    var alert = loadFeedAlert();

    if (!alert || alert.feedId !== source.feedId) {
      alert = { feedId: source.feedId, minutes: source.minutes, lastIndex: index };
      saveFeedAlert(alert);
      if (index > 0) pingFeed(Math.floor(elapsedMs / 60000), source.feedId);
      return;
    }

    if (alert.minutes !== source.minutes) {
      // Changing the threshold mid-feed applies from the next milestone rather
      // than firing for every multiple that has already passed.
      alert.minutes = source.minutes;
      alert.lastIndex = index;
      saveFeedAlert(alert);
      return;
    }

    if (index > alert.lastIndex) {
      alert.lastIndex = index;
      saveFeedAlert(alert);
      pingFeed(Math.floor(elapsedMs / 60000), source.feedId);
    }
  }

  function pingFeed(minutes, feedId) {
    var visible = document.visibilityState === "visible";
    var spoken = minutes < 1 ? "less than a minute" : minutes + (minutes === 1 ? " minute" : " minutes");
    showFeedNotification(spoken, feedId, visible);
    try {
      if (navigator.vibrate) navigator.vibrate([180, 120, 180]);
    } catch (e) {}

    if (!visible) return;
    playPingSound();
    localToast("Nursing for " + spoken + ". Tap Done when finished.", "info");
  }

  /* ---------- Device notifications ---------- */

  function notificationPermission() {
    if (typeof Notification === "undefined" || typeof Notification.requestPermission !== "function") {
      return "unsupported";
    }
    return Notification.permission === "granted" || Notification.permission === "denied"
      ? Notification.permission
      : "default";
  }

  function refreshNotificationUI() {
    var permission = notificationPermission();
    var message;
    switch (permission) {
      case "granted":
        message = "Device notifications: on. The ping can appear outside this tab.";
        break;
      case "denied":
        message = "Device notifications: blocked in browser settings. The in-app ping still works.";
        break;
      case "unsupported":
        message = "Device notifications: not supported here. The in-app ping still works.";
        break;
      default:
        message = "Device notifications: off. The in-app ping, sound, and vibration still work.";
    }
    document.querySelectorAll("[data-notification-status]").forEach(function (el) {
      if (el.textContent !== message) el.textContent = message;
    });
    document.querySelectorAll("[data-enable-notifications]").forEach(function (button) {
      // A denied permission cannot prompt again; the copy explains the fallback.
      button.hidden = permission !== "default";
    });
    document.querySelectorAll("[data-install-hint]").forEach(function (el) {
      el.hidden = isStandalone();
    });
  }

  function isStandalone() {
    if (window.navigator.standalone === true) return true;
    return !!(window.matchMedia && window.matchMedia("(display-mode: standalone)").matches);
  }

  function requestNotificationPermission() {
    if (notificationPermission() === "unsupported") {
      refreshNotificationUI();
      return;
    }
    try {
      var result = Notification.requestPermission(refreshNotificationUI);
      if (result && typeof result.then === "function") {
        result.then(refreshNotificationUI).catch(refreshNotificationUI);
      }
    } catch (e) {
      refreshNotificationUI();
    }
  }

  function showFeedNotification(spoken, feedId, visible) {
    if (notificationPermission() !== "granted") return;
    var title = "Nursing for " + spoken;
    var options = {
      body: "Still feeding? Tap Done when finished.",
      tag: "nurtur-feed-" + feedId,
      renotify: true,
      // The visible tab plays its own softer WebAudio ping instead.
      silent: !!visible,
      icon: "/static/img/icon-192.png",
      badge: "/static/img/icon-192.png",
      data: { url: "/" }
    };

    try {
      if (navigator.serviceWorker && typeof navigator.serviceWorker.getRegistration === "function") {
        navigator.serviceWorker.getRegistration().then(function (registration) {
          if (registration && typeof registration.showNotification === "function") {
            var shown = registration.showNotification(title, options);
            if (shown && typeof shown.catch === "function") {
              shown.catch(function () { legacyNotification(title, options); });
            }
            return;
          }
          legacyNotification(title, options);
        }).catch(function () {
          legacyNotification(title, options);
        });
        return;
      }
    } catch (e) {}
    legacyNotification(title, options);
  }

  function legacyNotification(title, options) {
    try { new Notification(title, options); } catch (e) {}
  }

  var audioContext = null;

  function unlockAudio() {
    var Ctor = window.AudioContext || window.webkitAudioContext;
    if (!Ctor) return;
    try {
      if (!audioContext) audioContext = new Ctor();
      if (audioContext.state === "suspended") {
        var resumed = audioContext.resume();
        if (resumed && typeof resumed.catch === "function") resumed.catch(function () {});
      }
      if (!audioContext.__nurturUnlocked) {
        var buffer = audioContext.createBuffer(1, 1, 22050);
        var source = audioContext.createBufferSource();
        source.buffer = buffer;
        source.connect(audioContext.destination);
        source.start(0);
        audioContext.__nurturUnlocked = true;
      }
    } catch (e) {}
  }

  function playPingSound() {
    unlockAudio();
    if (!audioContext) return;
    try {
      if (audioContext.state === "suspended") {
        var resumed = audioContext.resume();
        if (resumed && typeof resumed.catch === "function") resumed.catch(function () {});
      }
      var start = audioContext.currentTime;
      tone(start, 880);
      tone(start + 0.18, 1174.66);
    } catch (e) {}
  }

  function tone(start, frequency) {
    var oscillator = audioContext.createOscillator();
    var gain = audioContext.createGain();
    oscillator.type = "sine";
    oscillator.frequency.value = frequency;
    gain.gain.setValueAtTime(0.0001, start);
    gain.gain.exponentialRampToValueAtTime(0.16, start + 0.02);
    gain.gain.exponentialRampToValueAtTime(0.0001, start + 0.26);
    oscillator.connect(gain);
    gain.connect(audioContext.destination);
    oscillator.start(start);
    oscillator.stop(start + 0.28);
  }

  // Notification permission needs an explicit gesture, so the settings button
  // owns the prompt. Audio also unlocks from the first tap anywhere.
  document.addEventListener("click", function (event) {
    var trigger = event.target.closest ? event.target.closest("[data-enable-notifications]") : null;
    if (trigger) requestNotificationPermission();
  });
  document.addEventListener("pointerdown", unlockAudio, { passive: true });
  document.addEventListener("keydown", unlockAudio);

  /* ---------- Reconciliation with the server ---------- */

  var reconciling = false;
  var lastReconcileAt = 0;

  function reconcile(force) {
    if (reconciling || !window.htmx || !timerCard()) return;
    var now = Date.now();
    if (!force && now - lastReconcileAt < 8000) return;

    reconciling = true;
    lastReconcileAt = now;

    htmx.ajax("GET", "/partials/feed/timer", {
      target: "#timer-card",
      swap: "outerHTML"
    }).then(function () {
      reconciling = false;
      isOffline = false;
      onTimerSwap();
      updateRelativeLabels();
    }).catch(function () {
      reconciling = false;
      if (navigator.onLine === false) isOffline = true;
      updateOfflineHint();
    });
  }

  function onTimerSwap() {
    var card = timerCard();
    timerState.key = null;
    timerState.feedId = null;
    timerState.side = null;
    if (card && card.dataset.feedId && !timerPaused(card)) {
      syncFromCard(card);
      hideCachedHint(card);
    } else {
      clearCache();
      // A paused feed keeps its alert marker so resuming does not ping for
      // milestones that already passed.
      if (!timerPaused(card)) clearFeedAlertIfIdle();
    }
    updateOfflineHint();
  }

  /* ---------- Relative labels ---------- */

  function updateRelativeLabels() {
    // Use the server's clock as the reference for "ago" and active-row totals,
    // not the phone's potentially skewed clock.
    var now = Date.now() - labelOffset;

    document.querySelectorAll("[data-relative-since]").forEach(function (el) {
      var then = Date.parse(el.dataset.relativeSince || "");
      if (!isFinite(then)) return;
      var elapsed = Math.max(0, now - then);
      var text = el.dataset.relativeMode === "duration"
        ? formatDurationShort(elapsed)
        : formatAgo(elapsed);
      if (el.textContent !== text) el.textContent = text;
    });

    document.querySelectorAll("[data-elapsed-since]").forEach(function (el) {
      var then = Date.parse(el.dataset.elapsedSince || "");
      if (!isFinite(then)) return;
      var text = formatDurationShort(Math.max(0, now - then));
      if (el.textContent !== text) el.textContent = text;
    });
  }

  /* ---------- Dialog ---------- */

  function openDialog(dialog) {
    if (!dialog || !dialog.querySelector(".sheet-inner")) return;
    if (!dialog.open) {
      if (typeof dialog.showModal === "function") {
        dialog.showModal();
      } else {
        dialog.setAttribute("open", "");
      }
    }
  }

  function closeDialog(dialog) {
    if (!dialog) dialog = document.querySelector("dialog.sheet[open]");
    if (!dialog) return;
    if (dialog.open && typeof dialog.close === "function") {
      dialog.close();
    } else {
      dialog.removeAttribute("open");
    }
    if (!dialog.hasAttribute("data-keep-content")) dialog.innerHTML = "";
    if (!document.activeElement || document.activeElement === document.body) {
      var fallback = document.querySelector(".timer-adjust") || document.querySelector("[data-theme-toggle]");
      if (fallback) fallback.focus({ preventScroll: true });
    }
  }

  function closeOpenDialogs() {
    document.querySelectorAll("dialog.sheet[open]").forEach(function (item) {
      closeDialog(item);
    });
  }

  document.querySelectorAll("dialog.sheet").forEach(function (dialog) {
    var dragStart = null;
    dialog.addEventListener("close", function () {
      if (!dialog.hasAttribute("data-keep-content")) dialog.innerHTML = "";
    });
    dialog.addEventListener("click", function (event) {
      if (event.target === dialog) closeDialog(dialog);
    });
    dialog.addEventListener("touchstart", function (event) {
      if (event.target.closest && event.target.closest("[data-sheet-drag]")) {
        dragStart = event.touches[0].clientY;
      }
    }, { passive: true });
    dialog.addEventListener("touchmove", function (event) {
      if (dragStart === null) return;
      if (event.touches[0].clientY - dragStart > 64) {
        dragStart = null;
        closeDialog(dialog);
      }
    }, { passive: true });
    dialog.addEventListener("touchend", function () { dragStart = null; }, { passive: true });

    // A no-JS sheet ships with the open attribute. Upgrade it to a real modal
    // and keep focus trapped.
    if (dialog.hasAttribute("open") && dialog.querySelector(".sheet-inner")) {
      dialog.removeAttribute("open");
      openDialog(dialog);
    }
  });

  document.addEventListener("click", function (event) {
    var trigger = event.target.closest ? event.target.closest("[data-close-dialog]") : null;
    if (trigger) {
      event.preventDefault();
      closeDialog(trigger.closest("dialog.sheet"));
    }
  });

  document.body.addEventListener("feed-saved", closeOpenDialogs);
  document.body.addEventListener("sheet-saved", closeOpenDialogs);
  document.body.addEventListener("timer-cleared", function () {
    timerState.key = null;
    timerState.feedId = null;
    timerState.side = null;
    clearCache();
    clearFeedAlertIfIdle();
    updateOfflineHint();
  });

  /* ---------- Changelog ---------- */

  // The sheet renders open when the server sees an unread version. "Got it"
  // posts through htmx; closing by backdrop, Escape, or the X posts the same
  // dismissal in the background so the sheet does not return on the next page.
  var changelogDialog = document.getElementById("changelog-dialog");
  if (changelogDialog) {
    var changelogDismissed = false;
    var changelogForm = changelogDialog.querySelector("form[action='/changelog/dismiss']");

    function dismissChangelog() {
      if (changelogDismissed) return;
      changelogDismissed = true;
      if (!window.fetch) return;
      var action = changelogForm ? changelogForm.action : "/changelog/dismiss";
      fetch(action, {
        method: "POST",
        credentials: "same-origin",
        headers: { "Content-Type": "application/x-www-form-urlencoded" },
        body: ""
      }).catch(function () {
        // Keep quiet; the next load will offer the notes again if this failed.
      });
    }

    changelogDialog.addEventListener("close", dismissChangelog);
    document.body.addEventListener("changelog-dismissed", function () {
      changelogDismissed = true;
      closeDialog(changelogDialog);
    });
  }

  /* ---------- Toasts ---------- */

  var toastTimer = null;

  function armToast() {
    var toast = document.querySelector("[data-toast]");
    if (!toast) return;
    if (toastTimer) window.clearTimeout(toastTimer);
    toast.classList.remove("is-leaving");

    var duration = parseInt(toast.getAttribute("data-toast-duration") || "5000", 10);
    if (!isFinite(duration) || duration <= 0) duration = 5000;

    var dismiss = function () {
      toast.classList.add("is-leaving");
      window.setTimeout(function () {
        if (toast.parentNode) toast.parentNode.removeChild(toast);
      }, 250);
    };
    var schedule = function () {
      if (toastTimer) window.clearTimeout(toastTimer);
      toastTimer = window.setTimeout(dismiss, duration);
    };
    var pause = function () {
      if (toastTimer) {
        window.clearTimeout(toastTimer);
        toastTimer = null;
      }
    };

    if (toast.dataset.armed !== "1") {
      toast.dataset.armed = "1";
      toast.addEventListener("mouseenter", pause);
      toast.addEventListener("mouseleave", function () {
        if (toast.parentNode) schedule();
      });
      toast.addEventListener("focusin", pause);
      toast.addEventListener("focusout", function () {
        if (toast.parentNode) schedule();
      });
    }
    schedule();
  }

  var ALERT_ICON = '<svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.25" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true" focusable="false"><circle cx="12" cy="12" r="8.5"/><path d="M12 7.5v5"/><circle cx="12" cy="16.4" r=".6" fill="currentColor" stroke="none"/></svg>';

  function clearToast() {
    if (toastTimer) {
      window.clearTimeout(toastTimer);
      toastTimer = null;
    }
    document.querySelectorAll("[data-toast]").forEach(function (toast) {
      if (toast.parentNode) toast.parentNode.removeChild(toast);
    });
  }

  function localToast(message, kind, actionLabel, actionURL, actionMethod, actionTarget, duration) {
    var region = document.getElementById("toast-region");
    if (!region) return;
    region.innerHTML = "";
    var toast = document.createElement("div");
    toast.className = "toast toast-" + (kind || "error");
    toast.setAttribute("data-toast", "");
    if (duration) toast.setAttribute("data-toast-duration", String(duration));
    toast.innerHTML = '<span class="toast-icon" aria-hidden="true">' + ALERT_ICON + "</span>";
    var text = document.createElement("p");
    text.className = "toast-text";
    text.textContent = message;
    toast.appendChild(text);
    if (actionLabel && actionURL) {
      if (actionMethod === "post") {
        var form = document.createElement("form");
        form.className = "toast-action-form";
        form.method = "post";
        form.action = actionURL;
        form.setAttribute("hx-post", actionURL);
        if (actionTarget) form.setAttribute("hx-target", actionTarget);
        form.setAttribute("hx-swap", "outerHTML");
        form.setAttribute("hx-disabled-elt", "find button[type='submit']");
        var button = document.createElement("button");
        button.type = "submit";
        button.className = "toast-action";
        button.textContent = actionLabel;
        form.appendChild(button);
        toast.appendChild(form);
        if (window.htmx && typeof window.htmx.process === "function") htmx.process(form);
      } else {
        var action = document.createElement("a");
        action.className = "toast-action";
        action.href = actionURL;
        action.textContent = actionLabel;
        action.addEventListener("click", clearToast);
        toast.appendChild(action);
      }
    }
    region.appendChild(toast);
    armToast();
  }

  // Album uploads and mutations report toast results without an htmx form.
  // The event keeps the toast markup and timer in one place.
  document.body.addEventListener("nurtur:toast", function (event) {
    var detail = event.detail || {};
    localToast(
      detail.message,
      detail.kind,
      detail.actionLabel,
      detail.actionURL,
      detail.actionMethod,
      detail.actionTarget,
      detail.duration
    );
  });

  /* ---------- HTMX lifecycle ---------- */

  function handleSwap(target) {
    if (!target) return;

    if (target.id === "main") {
      // A boosted tab swap only replaces the page body; bring the tab bar,
      // dock, and focus along with it, after the new page is on screen. Use
      // the tapped path because htmx updates the URL around this callback.
      syncPageChrome(tabNavigationPending ? tabNavigationPath : "");
      if (tabNavigationPending) {
        tabNavigationPending = false;
        tabNavigationTarget = "";
        tabNavigationPath = "";
        try { target.focus({ preventScroll: true }); } catch (e) {}
      }
    }
    if (target.tagName === "DIALOG" && target.classList.contains("sheet")) {
      setDockOpen(false);
      document.querySelectorAll("dialog.sheet[open]").forEach(function (other) {
        if (other !== target) closeDialog(other);
      });
      openDialog(target);
    }
    if (target.id === "timer-card") {
      onTimerSwap();
      syncBodyFeedState(target);
    }
    if (target.id === "toast-region") {
      armToast();
    }
    updateRelativeLabels();
    tickLiveClocks();
    refreshNotificationUI();
    syncDockExpanded();
    syncThemeToggles(currentThemeMode());
  }

  document.body.addEventListener("htmx:afterSwap", function (event) {
    handleSwap(event.detail ? event.detail.target : null);
  });

  // Out-of-band fragments (the toast, status strip, timeline, sleep pill) are
  // swapped with htmx:oobAfterSwap, not htmx:afterSwap. The toast must be armed
  // here or it would stay on screen forever.
  document.body.addEventListener("htmx:oobAfterSwap", function (event) {
    handleSwap(event.detail ? event.detail.target : null);
  });

  // Boosted history restores do not run the tab link's request, so update the
  // active tab after htmx puts the cached page back.
  document.body.addEventListener("htmx:historyRestore", function () {
    syncPageChrome();
  });

  function isAlbumPagingRequest(event) {
    var detail = event && event.detail;
    var path = detail && detail.pathInfo && detail.pathInfo.requestPath;
    return typeof path === "string" && path.indexOf("/album/partial") === 0;
  }

  document.body.addEventListener("htmx:responseError", function (event) {
    var status = event.detail && event.detail.xhr ? event.detail.xhr.status : 0;
    if (tabNavigationPending) {
      tabNavigationPending = false;
      tabNavigationTarget = "";
      tabNavigationPath = "";
      syncPageChrome();
    }
    if (status === 422) return;
    // The album shows its own inline retry beside "Load earlier days".
    if (isAlbumPagingRequest(event)) return;
    localToast("Couldn't save that. Check the connection and try again.", "error");
  });

  document.body.addEventListener("htmx:sendError", function (event) {
    if (tabNavigationPending && tabNavigationTarget) {
      // A boosted tab cannot load; fall back to a normal navigation so the
      // service worker can serve its offline page.
      var fallback = tabNavigationTarget;
      tabNavigationPending = false;
      tabNavigationTarget = "";
      tabNavigationPath = "";
      window.location.assign(fallback);
      return;
    }
    isOffline = true;
    updateOfflineHint();
    if (isAlbumPagingRequest(event)) return;
    localToast("Can't reach the server. Your timer is still running.", "warn");
  });

  document.body.addEventListener("htmx:afterRequest", function (event) {
    var detail = event.detail || {};
    if (!detail.successful || !detail.requestConfig) return;
    if (String(detail.requestConfig.verb).toLowerCase() === "get") return;
    try {
      if (navigator.vibrate) navigator.vibrate(8);
    } catch (e) {}
  });

  /* ---------- Resume and connectivity ---------- */

  document.addEventListener("visibilitychange", function () {
    if (document.visibilityState === "visible") {
      tick();
      updateRelativeLabels();
      reconcile(false);
    }
  });

  window.addEventListener("focus", function () {
    tick();
    reconcile(false);
  });

  window.addEventListener("pageshow", function (event) {
    tick();
    updateRelativeLabels();
    reconcile(!!event.persisted || !!cachedTimer);
  });

  window.addEventListener("online", function () {
    isOffline = false;
    updateOfflineHint();
    updateConnectivity();
    reconcile(true);
  });

  window.addEventListener("offline", function () {
    isOffline = true;
    updateOfflineHint();
    updateConnectivity();
  });

  function updateConnectivity() {
    var banner = document.getElementById("offline-banner");
    if (banner) banner.hidden = navigator.onLine !== false;
  }

  if ("serviceWorker" in navigator) {
    window.addEventListener("load", function () {
      navigator.serviceWorker.register("/sw.js").catch(function () {});
    });
  }

  /* ---------- Live Pump Timer ---------- */

  var PUMP_STORAGE_KEY = "nurtur_pump_started_at";
  var pumpInterval = null;

  function pumpStartedAt() {
    try {
      var raw = localStorage.getItem(PUMP_STORAGE_KEY);
      if (!raw) return 0;
      var ts = Number(raw);
      return isFinite(ts) && ts > 0 ? ts : 0;
    } catch (e) { return 0; }
  }

  function setPumpStartedAt(ts) {
    try {
      if (ts > 0) localStorage.setItem(PUMP_STORAGE_KEY, String(ts));
      else localStorage.removeItem(PUMP_STORAGE_KEY);
    } catch (e) {}
  }

  function renderPumpTimer() {
    var slot = document.getElementById("pump-dock-slot");
    if (!slot) return;
    var idle = slot.querySelector("[data-pump-idle]");
    var live = slot.querySelector("[data-pump-live]");
    var digits = slot.querySelector("[data-pump-digits]");
    if (!idle || !live || !digits) return;
    var started = pumpStartedAt();
    if (!started) {
      idle.hidden = false;
      live.hidden = true;
      if (pumpInterval) { window.clearInterval(pumpInterval); pumpInterval = null; }
      return;
    }
    idle.hidden = true;
    live.hidden = false;
    var secs = Math.max(0, Math.floor((Date.now() - started) / 1000));
    var mins = Math.floor(secs / 60);
    var rem = secs % 60;
    digits.textContent = (mins < 10 ? "0" : "") + mins + ":" + (rem < 10 ? "0" : "") + rem;
  }

  function startPumpTimer() {
    setPumpStartedAt(Date.now());
    renderPumpTimer();
    if (!pumpInterval) pumpInterval = window.setInterval(renderPumpTimer, 500);
  }

  function stopPumpTimer() {
    var started = pumpStartedAt();
    var mins = started ? Math.max(1, Math.round((Date.now() - started) / 60000)) : 15;
    setPumpStartedAt(0);
    renderPumpTimer();
    if (window.htmx) {
      window.htmx.ajax("GET", "/pumps/sheet?side=both&duration_minutes=" + mins, {
        target: "#action-dialog",
        swap: "innerHTML"
      });
    }
  }

  document.addEventListener("click", function (event) {
    var target = event.target;
    if (!target || !target.closest) return;
    if (target.closest("[data-pump-start]")) { startPumpTimer(); return; }
    if (target.closest("[data-pump-cancel]")) { setPumpStartedAt(0); renderPumpTimer(); return; }
    if (target.closest("[data-pump-stop]")) { stopPumpTimer(); return; }
  });

  document.addEventListener("htmx:afterSettle", renderPumpTimer);

  /* ---------- Feed edit auto-end ---------- */

  function parseLocalDateTimeInput(raw) {
    var m = /^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2})(?::(\d{2}))?$/.exec((raw || "").trim());
    if (!m) return null;
    var d = new Date(
      Number(m[1]),
      Number(m[2]) - 1,
      Number(m[3]),
      Number(m[4]),
      Number(m[5]),
      m[6] ? Number(m[6]) : 0
    );
    return isNaN(d.getTime()) ? null : d;
  }

  function formatLocalDateTimeInput(d) {
    var p = function (n) { return n < 10 ? "0" + n : String(n); };
    return d.getFullYear() + "-" + p(d.getMonth() + 1) + "-" + p(d.getDate()) +
      "T" + p(d.getHours()) + ":" + p(d.getMinutes()) + ":" + p(d.getSeconds());
  }

  function syncFeedEditEnd(form) {
    var startEl = form.querySelector('input[name="started_at"]');
    var endEl = form.querySelector('input[name="ended_at"]');
    var leftEl = form.querySelector('input[name="left_minutes"]');
    var rightEl = form.querySelector('input[name="right_minutes"]');
    if (!startEl || !endEl || !leftEl || !rightEl) return;

    var start = parseLocalDateTimeInput(startEl.value);
    if (!start) return;

    var left = parseInt(leftEl.value, 10);
    var right = parseInt(rightEl.value, 10);
    if (isNaN(left)) left = 0;
    if (isNaN(right)) right = 0;
    if (left < 0 || right < 0 || left + right <= 0) return;

    var end = new Date(start.getTime() + (left + right) * 60000);
    endEl.value = formatLocalDateTimeInput(end);
  }

  function handleFeedEditChange(event) {
    var target = event.target;
    if (!target || !target.closest) return;
    var form = target.closest("[data-feed-edit-form]");
    if (!form) return;

    if (target.name === "ended_at") {
      form.dataset.endManual = "1";
      return;
    }
    if (target.name === "left_minutes" || target.name === "right_minutes") {
      form.dataset.endManual = "";
      syncFeedEditEnd(form);
      return;
    }
    if (target.name === "started_at" && form.dataset.endManual !== "1") {
      syncFeedEditEnd(form);
    }
  }

  document.addEventListener("input", handleFeedEditChange);
  document.addEventListener("change", handleFeedEditChange);

  /* ---------- Boot ---------- */

  var card = timerCard();
  if (card && card.dataset.feedId && !timerPaused(card)) {
    syncFromCard(card);
  } else if (timerPaused(card)) {
    clearCache();
  } else if (cachedTimer) {
    // Paint the cached session immediately, then let the server win.
    reconcile(true);
  }

  updateRelativeLabels();
  armToast();
  updateConnectivity();
  refreshNotificationUI();
  syncDockView(location.pathname);
  renderPumpTimer();
  if (pumpStartedAt() && !pumpInterval) pumpInterval = window.setInterval(renderPumpTimer, 500);
  tick();
  window.setInterval(tick, 250);
  window.setInterval(updateRelativeLabels, 30000);
})();
