// gothic dev client. Soft-reloads the page after a rebuild and restores form
// state, focus, and scroll. It is only injected when GOTHIC_DEV is set.

const STATUS_URL = "/_gothic/dev/status";
const PREFIX = "gothic:dev:";
const PENDING_KEY = PREFIX + "pending";
const DOM_KEY = PREFIX + "dom";
const FOCUS_KEY = PREFIX + "focus";
const SCROLL_KEY = PREFIX + "scroll";
const PENDING_TTL = 15000;

let currentBuild = globalThis.__gothicDev?.build || "";
let overlay = null;
let reloading = false;

function storageGet(key) {
  try { return sessionStorage.getItem(key); } catch (_) { return null; }
}

function storageSet(key, value) {
  try { sessionStorage.setItem(key, value); } catch (_) {}
}

function storageRemove(key) {
  try { sessionStorage.removeItem(key); } catch (_) {}
}

function parseJSON(key, fallback) {
  const raw = storageGet(key);
  if (!raw) return fallback;
  try { return JSON.parse(raw); } catch (_) { return fallback; }
}

function hasPendingSnapshot() {
  const at = Number(storageGet(PENDING_KEY) || 0);
  return at > 0 && Date.now() - at < PENDING_TTL;
}

function domPath(el) {
  const parts = [];
  let node = el;
  while (node && node !== document.body && node.parentElement) {
    const parent = node.parentElement;
    let index = 0;
    for (let child = parent.firstElementChild; child; child = child.nextElementSibling) {
      if (child === node) break;
      index++;
    }
    parts.push(node.tagName + ":" + index);
    node = parent;
  }
  parts.push("body");
  return parts.reverse().join("/");
}

function elementKey(el) {
  if (el.attributes) {
    for (const attr of el.attributes) {
      if (attr.name.startsWith("data-gothic-attr-")) {
        return "attr:" + attr.name + "=" + attr.value + ":" + domPath(el);
      }
    }
  }
  if (el.id) return "id:" + el.id;
  if (el.name) return "name:" + el.tagName + ":" + el.name;
  return "path:" + domPath(el);
}

function snapshotForms() {
  const fields = [];
  for (const el of document.querySelectorAll("input, textarea, select")) {
    const entry = { key: elementKey(el), tag: el.tagName };
    if (el.type === "checkbox" || el.type === "radio") {
      entry.checked = el.checked;
    } else if (el.tagName === "SELECT") {
      entry.value = el.value;
      entry.selectedIndex = el.selectedIndex;
    } else {
      entry.value = el.value;
    }
    fields.push(entry);
  }
  storageSet(DOM_KEY, JSON.stringify(fields));

  const elements = [];
  for (const el of document.querySelectorAll("*")) {
    if (el.scrollTop || el.scrollLeft) {
      elements.push({ key: elementKey(el), top: el.scrollTop, left: el.scrollLeft });
    }
  }
  storageSet(SCROLL_KEY, JSON.stringify({
    x: window.scrollX || 0,
    y: window.scrollY || 0,
    elements,
  }));

  const active = document.activeElement;
  let focus = null;
  if (active && active !== document.body) {
    focus = { key: elementKey(active) };
    if (typeof active.selectionStart === "number") {
      focus.start = active.selectionStart;
      focus.end = active.selectionEnd;
    }
  }
  storageSet(FOCUS_KEY, JSON.stringify(focus));
  storageSet(PENDING_KEY, String(Date.now()));
}

function clearSnapshot() {
  storageRemove(PENDING_KEY);
  storageRemove(DOM_KEY);
  storageRemove(FOCUS_KEY);
  storageRemove(SCROLL_KEY);
}

function clearAll() {
  try {
    const keys = [];
    for (let i = 0; i < sessionStorage.length; i++) {
      const key = sessionStorage.key(i);
      if (key && key.startsWith(PREFIX)) keys.push(key);
    }
    for (const key of keys) sessionStorage.removeItem(key);
  } catch (_) {
    clearSnapshot();
  }
}

function restoreForms() {
  if (!hasPendingSnapshot()) {
    clearSnapshot();
    return;
  }

  const byKey = new Map();
  for (const el of document.querySelectorAll("input, textarea, select")) {
    byKey.set(elementKey(el), el);
  }

  for (const entry of parseJSON(DOM_KEY, [])) {
    const el = byKey.get(entry.key);
    if (!el) continue;
    if (entry.checked !== undefined) {
      el.checked = entry.checked;
    } else if (el.tagName === "SELECT") {
      el.value = entry.value;
      if (el.value !== entry.value) el.selectedIndex = entry.selectedIndex;
    } else if (el.value !== entry.value) {
      el.value = entry.value;
    }
  }

  const focus = parseJSON(FOCUS_KEY, null);
  if (focus) {
    const el = byKey.get(focus.key);
    if (el && typeof el.focus === "function") {
      el.focus({ preventScroll: true });
      if (typeof focus.start === "number" && typeof el.setSelectionRange === "function") {
        try { el.setSelectionRange(focus.start, focus.end); } catch (_) {}
      }
    }
  }

  const scroll = parseJSON(SCROLL_KEY, null);
  if (scroll) {
    window.scrollTo(scroll.x || 0, scroll.y || 0);
    if (scroll.elements?.length) {
      const all = new Map();
      for (const el of document.querySelectorAll("*")) all.set(elementKey(el), el);
      for (const entry of scroll.elements) {
        const el = all.get(entry.key);
        if (!el) continue;
        el.scrollTop = entry.top;
        el.scrollLeft = entry.left;
      }
    }
  }

  clearSnapshot();
}

function scheduleRestore() {
  if (!hasPendingSnapshot()) clearAll();
  requestAnimationFrame(() => requestAnimationFrame(restoreForms));
}

function ensureStyles() {
  if (document.getElementById("gothic-dev-style")) return;
  const style = document.createElement("style");
  style.id = "gothic-dev-style";
  style.textContent = `
#gothic-dev-overlay {
  position: fixed;
  inset: 0;
  z-index: 2147483647;
  display: none;
  padding: 24px;
  background: rgba(12, 14, 18, 0.72);
  font: 13px/1.5 ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
}
#gothic-dev-overlay[data-open="1"] { display: block; }
#gothic-dev-overlay .gothic-dev-panel {
  max-width: 960px;
  max-height: 80vh;
  margin: 0 auto;
  overflow: auto;
  border: 1px solid #3a4150;
  border-radius: 8px;
  background: #161a22;
  color: #e6e9ef;
  box-shadow: 0 18px 48px rgba(0, 0, 0, 0.45);
}
#gothic-dev-overlay .gothic-dev-bar {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 10px 14px;
  border-bottom: 1px solid #2b313d;
}
#gothic-dev-overlay .gothic-dev-bar strong { flex: 1; font-weight: 600; }
#gothic-dev-overlay button {
  border: 1px solid #3a4150;
  border-radius: 4px;
  padding: 4px 10px;
  background: #222834;
  color: inherit;
  font: inherit;
  cursor: pointer;
}
#gothic-dev-overlay pre {
  margin: 0;
  padding: 16px;
  overflow: auto;
  white-space: pre-wrap;
  color: #ffb4a8;
}
`;
  document.head.appendChild(style);
}

function showOverlay(message) {
  ensureStyles();
  if (!overlay) {
    overlay = document.createElement("div");
    overlay.id = "gothic-dev-overlay";
    overlay.innerHTML = `
<div class="gothic-dev-panel">
  <div class="gothic-dev-bar">
    <strong>gothic dev: build failed</strong>
    <button type="button" data-action="close">close</button>
    <button type="button" data-action="reset">reset state and reload</button>
  </div>
  <pre></pre>
</div>`;
    overlay.querySelector('[data-action="close"]').addEventListener("click", hideOverlay);
    overlay.querySelector('[data-action="reset"]').addEventListener("click", () => {
      clearAll();
      location.reload();
    });
    document.documentElement.appendChild(overlay);
  }
  overlay.querySelector("pre").textContent = message;
  overlay.dataset.open = "1";
}

function hideOverlay() {
  if (overlay) overlay.dataset.open = "0";
}

function reloadWithSnapshot() {
  snapshotForms();
  location.reload();
}

async function poll() {
  try {
    const res = await fetch(STATUS_URL, { cache: "no-store" });
    if (res.ok) {
      const status = await res.json();
      if (status.error) {
        showOverlay(status.error);
      } else {
        hideOverlay();
        if (status.build) {
          if (!currentBuild) {
            currentBuild = status.build;
          } else if (status.build !== currentBuild && !reloading) {
            reloading = true;
            reloadWithSnapshot();
            return;
          }
        }
      }
    }
  } catch (_) {
    // The child server is restarting. Poll again shortly.
  }
  setTimeout(poll, 400);
}

if (document.readyState === "loading") {
  document.addEventListener("DOMContentLoaded", scheduleRestore, { once: true });
} else {
  scheduleRestore();
}
poll();
