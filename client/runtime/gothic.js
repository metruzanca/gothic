// gothic.js is the iteration 1 client runtime. It is embedded in the Go binary
// and served at /_gothic/runtime.js. It contains signals, a small effect
// scheduler, DOM adoption helpers, and the JSON procedure transport.

let activeEffect = null;
let scheduled = false;
const pending = new Set();

export function createLifetime() {
  const cleanups = new Set();
  const controller = typeof AbortController !== "undefined" ? new AbortController() : null;
  let alive = true;
  return {
    get alive() { return alive; },
    get signal() { return controller ? controller.signal : undefined; },
    onDispose(fn) {
      if (!alive) {
        try { fn(); } catch (_) {}
        return () => {};
      }
      cleanups.add(fn);
      return () => cleanups.delete(fn);
    },
    dispose() {
      if (!alive) return;
      alive = false;
      if (controller) controller.abort();
      for (const fn of [...cleanups]) {
        cleanups.delete(fn);
        try { fn(); } catch (_) {}
      }
    },
  };
}

export function childLifetime(parent) {
  const child = createLifetime();
  const off = parent.onDispose(() => child.dispose());
  const dispose = child.dispose;
  child.dispose = () => {
    off();
    dispose();
  };
  return child;
}

function wait(lifetime, ms) {
  return new Promise((resolve) => {
    if (!lifetime.alive) {
      resolve(false);
      return;
    }
    let done = false;
    let off = () => {};
    const finish = (fired) => {
      if (done) return;
      done = true;
      off();
      clearTimeout(timer);
      resolve(fired);
    };
    const timer = setTimeout(() => finish(true), Math.max(0, ms));
    off = lifetime.onDispose(() => finish(false));
  });
}

function defaultSchedule(fn) {
  if (typeof requestAnimationFrame === "function") {
    requestAnimationFrame(() => fn());
    return;
  }
  queueMicrotask(fn);
}

export function errorMessage(err) {
  if (err && typeof err.message === "string" && err.message) return err.message;
  return String(err);
}

export function reportRuntimeError(err, phase) {
  if (typeof console !== "undefined") {
    console.error(`gothic: ${phase} failed`, err);
  }
  if (!globalThis.__gothicDev || typeof document === "undefined") return;
  let el = document.querySelector("[data-gothic-error-overlay]");
  if (!el) {
    el = document.createElement("pre");
    el.setAttribute("data-gothic-error-overlay", "");
    el.style.position = "fixed";
    el.style.inset = "0";
    el.style.zIndex = "2147483647";
    el.style.margin = "0";
    el.style.padding = "1rem";
    el.style.overflow = "auto";
    el.style.background = "#fff";
    el.style.color = "#b00020";
    el.style.font = "13px/1.5 ui-monospace, monospace";
    document.body.appendChild(el);
  }
  const detail = errorMessage(err);
  const stack = err && typeof err.stack === "string" ? `\n\n${err.stack}` : "";
  el.textContent = `gothic ${phase} failed\n\n${detail}${stack}`;
}

export function createLoop({ apply, render, run, schedule, onError }) {
  const scheduleFrame = schedule || defaultSchedule;
  const queue = [];
  let alive = true;
  let applying = false;
  let rendering = false;
  let dirty = false;
  let frameScheduled = false;

  function report(err, phase, msg) {
    if (typeof onError === "function") {
      try {
        onError(err, phase, msg);
        return;
      } catch (nested) {
        reportRuntimeError(nested, phase);
        return;
      }
    }
    reportRuntimeError(err, phase);
  }

  function flushRender() {
    frameScheduled = false;
    if (!alive || !dirty || rendering) return;
    dirty = false;
    rendering = true;
    try {
      render();
    } catch (err) {
      report(err, "render");
    } finally {
      rendering = false;
      if (queue.length) drain();
    }
  }

  function scheduleRender() {
    if (!alive || frameScheduled) return;
    frameScheduled = true;
    scheduleFrame(flushRender);
  }

  function drain() {
    if (!alive || applying || rendering) return;
    applying = true;
    try {
      while (alive && queue.length) {
        const msg = queue.shift();
        let cmd = null;
        try {
          cmd = apply(msg);
        } catch (err) {
          report(err, "update", msg);
          continue;
        }
        dirty = true;
        scheduleRender();
        if (cmd && run) run(cmd);
      }
    } finally {
      applying = false;
    }
  }

  function send(msg) {
    if (!alive || msg == null) return;
    queue.push(msg);
    if (!applying && !rendering) drain();
  }

  function dispose() {
    if (!alive) return;
    alive = false;
    queue.length = 0;
    dirty = false;
  }

  function flush() {
    flushRender();
    drain();
  }

  return { send, dispose, flush };
}

function isAbortError(err) {
  return !!err && (err.name === "AbortError" || err.code === "ABORT_ERR");
}

function commandErrorMessage(err, field) {
  if (err && typeof err[field] === "string" && err[field]) return err[field];
  if (field === "Message" && err && typeof err.message === "string" && err.message) return err.message;
  if (field === "Message" && typeof err === "string") return err;
  return "";
}

const latestByLifetime = new WeakMap();

export function runCommand(cmd, lifetime, send) {
  if (!cmd || !lifetime || !lifetime.alive) return Promise.resolve();
  if (cmd.__gothicBatch) {
    return Promise.all(cmd.__gothicBatch.map((sub) => runCommand(sub, lifetime, send)));
  }
  if (cmd.__gothicSequence) {
    return (async () => {
      for (const sub of cmd.__gothicSequence) {
        if (!lifetime.alive) return;
        await runCommand(sub, lifetime, send);
      }
    })();
  }
  if (cmd.__gothicTick) {
    return (async () => {
      const duration = Number(cmd.__gothicTick.duration) / 1e6;
      const fired = await wait(lifetime, duration);
      if (fired && lifetime.alive && cmd.__gothicTick.msg != null) {
        send(cmd.__gothicTick.msg);
      }
    })();
  }
  if (cmd.__gothicLatest) {
    let latest = latestByLifetime.get(lifetime);
    if (!latest) {
      latest = new Map();
      latestByLifetime.set(lifetime, latest);
    }
    const key = cmd.__gothicLatest.key;
    const previous = latest.get(key);
    if (previous) previous.dispose();
    const child = childLifetime(lifetime);
    latest.set(key, child);
    return runCommand(cmd.__gothicLatest.cmd, child, send).finally(() => {
      if (latest.get(key) === child) latest.delete(key);
    });
  }
  return (async () => {
    try {
      const msg = await cmd(lifetime);
      if (lifetime.alive && msg != null) send(msg);
    } catch (err) {
      if (!lifetime.alive || isAbortError(err)) return;
      if (globalThis.__gothicDev && typeof console !== "undefined") {
        console.error("gothic: command failed", err);
      }
      send({
        tag: "CommandFailed",
        Procedure: commandErrorMessage(err, "procedure"),
        Message: commandErrorMessage(err, "Message"),
        Code: commandErrorMessage(err, "code"),
      });
    }
  })();
}

function appBaseURL() {
  // The runtime is served from <base>/_gothic/runtime.js, so the app base is
  // its parent directory. This keeps RPC and streams working under a prefix.
  return new URL("../", import.meta.url);
}

function requestHeaders(contentType, accept) {
  const headers = { "Content-Type": contentType };
  const config = globalThis.__gothic;
  if (config && config.csrf) {
    headers[config.csrfHeader || "X-Gothic-Csrf"] = config.csrf;
  }
  if (accept) headers.Accept = accept;
  return headers;
}

function rpcResponseError(name, res, detail) {
  const err = new Error((detail && detail.message) || `rpc ${name} failed`);
  err.name = "GothicError";
  err.status = res.status;
  err.procedure = name;
  if (detail && detail.code) err.code = detail.code;
  if (detail && detail.fields) err.fields = detail.fields;
  return err;
}

async function readEventStream(res, onData) {
  if (!res.body || typeof res.body.getReader !== "function") {
    throw new Error("streaming response body is not readable");
  }
  const reader = res.body.getReader();
  const decoder = new TextDecoder();
  let buffer = "";
  let dataLines = [];
  const processLine = (line) => {
    if (line.endsWith("\r")) line = line.slice(0, -1);
    if (line === "") {
      if (dataLines.length) {
        const data = dataLines.join("\n");
        dataLines = [];
        onData(data);
      }
      return;
    }
    if (line.startsWith(":")) return;
    const index = line.indexOf(":");
    let field = line;
    let value = "";
    if (index >= 0) {
      field = line.slice(0, index);
      value = line.slice(index + 1);
      if (value.startsWith(" ")) value = value.slice(1);
    }
    if (field === "data") dataLines.push(value);
  };
  try {
    while (true) {
      const { done, value } = await reader.read();
      if (done) break;
      buffer += decoder.decode(value, { stream: true });
      let index;
      while ((index = buffer.indexOf("\n")) >= 0) {
        processLine(buffer.slice(0, index));
        buffer = buffer.slice(index + 1);
      }
    }
    buffer += decoder.decode();
    if (buffer) processLine(buffer);
    processLine("");
  } finally {
    try {
      reader.releaseLock();
    } catch (_) {}
  }
}

export function createSubscriptions(lifetime, send, env = {}) {
  const win = env.window !== undefined ? env.window : (typeof window !== "undefined" ? window : null);
  const doc = env.document !== undefined ? env.document : (typeof document !== "undefined" ? document : null);
  const setIntervalFn = env.setInterval || globalThis.setInterval;
  const clearIntervalFn = env.clearInterval || globalThis.clearInterval;
  const fetchFn = env.fetch || ((...args) => globalThis.fetch(...args));
  const AbortControllerCtor = env.AbortController || globalThis.AbortController;
  const active = new Map();

  function stopEntry(entry) {
    if (entry && typeof entry.stop === "function") entry.stop();
  }

  function start(sub, entry) {
    if (!lifetime.alive) return null;
    switch (sub.kind) {
      case "every": {
        const ms = Math.max(0, Number(sub.duration) / 1e6);
        const timer = setIntervalFn(() => {
          if (!lifetime.alive) return;
          const msg = entry.descriptor.msg;
          if (msg != null) send(msg);
        }, ms);
        entry.stop = () => clearIntervalFn(timer);
        return true;
      }
      case "visibility": {
        if (!doc || typeof doc.addEventListener !== "function") return null;
        const handler = () => {
          const hidden = doc.visibilityState === "hidden" || !!doc.hidden;
          send({ tag: "VisibilityChanged", Visible: !hidden });
        };
        doc.addEventListener("visibilitychange", handler);
        entry.stop = () => doc.removeEventListener("visibilitychange", handler);
        return true;
      }
      case "online": {
        if (!win || typeof win.addEventListener !== "function") return null;
        const onOnline = () => send({ tag: "OnlineChanged", Online: true });
        const onOffline = () => send({ tag: "OnlineChanged", Online: false });
        win.addEventListener("online", onOnline);
        win.addEventListener("offline", onOffline);
        entry.stop = () => {
          win.removeEventListener("online", onOnline);
          win.removeEventListener("offline", onOffline);
        };
        return true;
      }
      case "resize": {
        if (!win || typeof win.addEventListener !== "function") return null;
        const handler = () => {
          send({ tag: "Resize", Width: Number(win.innerWidth) || 0, Height: Number(win.innerHeight) || 0 });
        };
        win.addEventListener("resize", handler);
        entry.stop = () => win.removeEventListener("resize", handler);
        handler();
        return true;
      }
      case "stream": {
        const raw = sub.stream || sub;
        const stream = raw.__gothicStream || raw;
        const controller = AbortControllerCtor ? new AbortControllerCtor() : null;
        let stopped = false;
        const abort = () => {
          if (stopped) return;
          stopped = true;
          if (controller) controller.abort();
        };
        const off = lifetime.onDispose(abort);
        entry.stop = () => {
          off();
          abort();
        };
        (async () => {
          try {
            const request = {
              method: "POST",
              headers: requestHeaders("application/json", "text/event-stream"),
              body: JSON.stringify({ args: stream.args || [] }),
            };
            if (controller) request.signal = controller.signal;
            const res = await fetchFn(
              new URL(`_gothic/rpc/${encodeURIComponent(stream.procedure)}`, appBaseURL()),
              request,
            );
            if (!res.ok) {
              let data = null;
              try {
                data = await res.json();
              } catch (_) {}
              throw rpcResponseError(stream.procedure, res, (data && data.error) || {});
            }
            await readEventStream(res, (data) => {
              if (stopped || !lifetime.alive) return;
              let payload;
              try {
                payload = JSON.parse(data);
              } catch (_) {
                return;
              }
              if (payload && typeof payload === "object" && !Array.isArray(payload)) {
                send({ ...payload, tag: stream.tag });
              } else {
                send({ Value: payload, tag: stream.tag });
              }
            });
          } catch (err) {
            if (stopped || !lifetime.alive || isAbortError(err) || (controller && controller.signal.aborted)) return;
            send({
              tag: "StreamFailed",
              Procedure: stream.procedure,
              Message: errorMessage(err),
              Code: (err && err.code) || "",
            });
          }
        })();
        return true;
      }
      default:
        return null;
    }
  }

  function sync(subs) {
    if (!lifetime.alive) return;
    const next = new Map();
    for (const sub of subs || []) {
      if (!sub || !sub.id) continue;
      next.set(sub.id, sub);
    }
    for (const [id, entry] of active) {
      if (!next.has(id)) {
        stopEntry(entry);
        active.delete(id);
      }
    }
    for (const [id, sub] of next) {
      const previous = active.get(id);
      if (previous) {
        if (previous.descriptor.kind === sub.kind) {
          if (sub.kind === "every") {
            if (previous.descriptor.duration === sub.duration) {
              previous.descriptor = sub;
              continue;
            }
          } else if (sub.kind === "stream") {
            const prevRaw = previous.descriptor.stream || previous.descriptor;
            const nextRaw = sub.stream || sub;
            const prev = prevRaw.__gothicStream || prevRaw;
            const next = nextRaw.__gothicStream || nextRaw;
            if (
              prev.procedure === next.procedure &&
              prev.tag === next.tag &&
              JSON.stringify(prev.args || []) === JSON.stringify(next.args || [])
            ) {
              previous.descriptor = sub;
              continue;
            }
          } else {
            previous.descriptor = sub;
            continue;
          }
        }
        stopEntry(previous);
        active.delete(id);
      }
      const entry = { descriptor: sub, stop: null };
      if (start(sub, entry)) active.set(id, entry);
    }
  }

  lifetime.onDispose(() => {
    for (const entry of active.values()) stopEntry(entry);
    active.clear();
  });

  return { sync };
}

export function registerApp(root, dispose, send) {
  let onPageHide = null;
  const run = () => {
    if (onPageHide && typeof window !== "undefined") {
      window.removeEventListener("pagehide", onPageHide);
    }
    onPageHide = null;
    if (root) {
      if (root.__gothicDispose === run) root.__gothicDispose = null;
      if (root.__gothicSend === send) root.__gothicSend = null;
    }
    dispose();
  };
  if (typeof window !== "undefined") {
    onPageHide = () => run();
    window.addEventListener("pagehide", onPageHide);
  }
  if (root) {
    if (typeof root.__gothicDispose === "function") {
      root.__gothicDispose();
    }
    root.__gothicDispose = run;
    root.__gothicSend = typeof send === "function" ? send : null;
  }
  return run;
}

export function sendTo(rootID, msg) {
  if (typeof document === "undefined") return false;
  const roots = document.querySelectorAll("[data-gothic-root]");
  for (const root of roots) {
    if (root.getAttribute("data-gothic-root") !== String(rootID)) continue;
    if (typeof root.__gothicSend !== "function") return false;
    root.__gothicSend(msg);
    return true;
  }
  return false;
}

function disposeApp(root) {
  if (!root) return;
  if (typeof root.__gothicDispose === "function") {
    const dispose = root.__gothicDispose;
    root.__gothicDispose = null;
    dispose();
  }
}

export function signal(initial) {
  let value = initial;
  const subscribers = new Set();

  function read() {
    if (activeEffect) {
      subscribers.add(activeEffect);
      activeEffect.deps.push(subscribers);
    }
    return value;
  }

  read.set = (next) => {
    if (Object.is(next, value)) return;
    value = next;
    for (const subscriber of [...subscribers]) pending.add(subscriber);
    schedule();
  };

  read.push = (item) => {
    read.set([...value, item]);
  };

  return read;
}

export function effect(fn) {
  const e = { deps: [], run: null };
  e.run = () => {
    for (const dep of e.deps) dep.delete(e);
    e.deps = [];
    const previous = activeEffect;
    activeEffect = e;
    try {
      fn();
    } finally {
      activeEffect = previous;
    }
  };
  e.run();
  return e;
}

function schedule() {
  if (scheduled) return;
  scheduled = true;
  queueMicrotask(() => {
    scheduled = false;
    const effects = [...pending];
    pending.clear();
    for (const e of effects) e.run();
  });
}

function findComment(scope, data) {
  const { root, skipComponents } = scope;
  function walk(node) {
    for (let child = node.firstChild; child; child = child.nextSibling) {
      if (child.nodeType === 8 && child.nodeValue === data) return child;
      if (child.nodeType === 1) {
        if (skipComponents && child.hasAttribute("data-gothic-component")) continue;
        if (child.hasAttribute("data-gothic-scope")) continue;
        const found = walk(child);
        if (found) return found;
      }
    }
    return null;
  }
  return walk(root);
}

function findEl(scope, selector) {
  const { root, skipComponents } = scope;
  const candidates = [];
  if (root.matches?.(selector)) candidates.push(root);
  if (root.querySelectorAll) candidates.push(...root.querySelectorAll(selector));
  for (const el of candidates) {
    if (skipComponents) {
      const owner = el.closest?.("[data-gothic-component]") || null;
      if (owner && owner !== root && root.contains(owner)) continue;
    }
    const itemScope = el.closest?.("[data-gothic-scope]") || null;
    if (itemScope && itemScope !== root && root.contains(itemScope)) continue;
    return el;
  }
  return null;
}

function disconnectResizeObservers(node) {
  if (!node || node.nodeType !== 1) return;
  const nodes = [node];
  if (node.querySelectorAll) nodes.push(...node.querySelectorAll("*"));
  for (const n of nodes) {
    const observers = n.__gothicResizeObservers;
    if (!observers) continue;
    for (const observer of observers) observer.disconnect();
    n.__gothicResizeObservers = null;
  }
}

function destroyComponentTree(node) {
  if (!node || node.nodeType !== 1) return;
  disconnectResizeObservers(node);
  const nodes = [];
  if (node.matches && node.matches("[data-gothic-component]")) nodes.push(node);
  if (node.querySelectorAll) nodes.push(...node.querySelectorAll("[data-gothic-component]"));
  for (const n of nodes) {
    const instances = n.__gothicInstances;
    if (!instances) continue;
    for (const inst of Object.values(instances)) {
      if (inst && typeof inst.destroy === "function") inst.destroy();
    }
    n.__gothicInstances = null;
  }
}

export function each(root, marker, sig, render) {
  const scope = { root, skipComponents: true };
  const open = findComment(scope, `g:each:${marker}:open`);
  const close = findComment(scope, `g:each:${marker}:close`);
  if (!open || !close) return;

  const nodes = [];
  for (let node = open.nextSibling; node && node !== close; ) {
    const next = node.nextSibling;
    if (node.nodeType === 1) nodes.push(node);
    node = next;
  }

  effect(() => {
    const items = sig();
    while (nodes.length > items.length) {
      const node = nodes.pop();
      destroyComponentTree(node);
      node.remove();
    }
    for (let i = nodes.length; i < items.length; i++) {
      const node = render(i, items[i]);
      close.parentNode.insertBefore(node, close);
      nodes.push(node);
    }
  });
}

function list(scope, marker, render, hydrate, key) {
  const open = findComment(scope, `g:each:${marker}:open`);
  const close = findComment(scope, `g:each:${marker}:close`);
  if (!open || !close) return () => {};

  const nodes = [];
  for (let node = open.nextSibling; node && node !== close; ) {
    const next = node.nextSibling;
    if (node.nodeType === 1) {
      node.setAttribute("data-gothic-scope", "item");
      nodes.push(node);
    }
    node = next;
  }

  let hydrated = false;
  return function update(items) {
    items = items || [];
    if (key) {
      const byKey = new Map();
      for (const node of nodes) byKey.set(node.getAttribute("data-gothic-key"), node);

      const next = [];
      for (let i = 0; i < items.length; i++) {
        const itemKey = String(key(items[i], i));
        let node = byKey.get(itemKey);
        if (node) {
          byKey.delete(itemKey);
          if (hydrate) hydrate(node, items[i], i);
        } else {
          node = render(items[i], i);
          node.setAttribute("data-gothic-scope", "item");
        }
        next.push(node);
      }
      for (const node of byKey.values()) {
        destroyComponentTree(node);
        node.remove();
      }

      let ref = close;
      for (let i = next.length - 1; i >= 0; i--) {
        const node = next[i];
        if (node.nextSibling !== ref) {
          close.parentNode.insertBefore(node, ref);
        }
        ref = node;
      }
      nodes.length = 0;
      nodes.push(...next);
      return;
    }

    if (!hydrated) {
      hydrated = true;
      if (hydrate) {
        for (let i = 0; i < nodes.length && i < items.length; i++) {
          hydrate(nodes[i], items[i], i);
        }
      }
    }
    while (nodes.length > items.length) {
      const node = nodes.pop();
      destroyComponentTree(node);
      node.remove();
    }
    for (let i = nodes.length; i < items.length; i++) {
      const node = render(items[i], i);
      node.setAttribute("data-gothic-scope", "item");
      close.parentNode.insertBefore(node, close);
      nodes.push(node);
    }
  };
}

function text(scope, marker, value) {
  const open = findComment(scope, `g:text:${marker}:open`);
  const close = findComment(scope, `g:text:${marker}:close`);
  if (!open || !close) return;

  let node = open.nextSibling;
  while (node && node !== close && node.nodeType !== 3) {
    node = node.nextSibling;
  }
  if (!node || node === close) {
    node = document.createTextNode("");
    close.parentNode.insertBefore(node, close);
  }
  node.nodeValue = String(value);
}

function on(scope, marker, event, handler) {
  const selector = `[data-gothic-on~="${marker}"]`;
  const el = findEl(scope, selector);
  if (!el) return;

  const markers = (el.getAttribute("data-gothic-on") || "")
    .split(/\s+/)
    .filter((value) => value && value !== String(marker));
  if (markers.length > 0) {
    el.setAttribute("data-gothic-on", markers.join(" "));
  } else {
    el.removeAttribute("data-gothic-on");
  }
  if (event === "resize") {
    const observer = new ResizeObserver(() => handler({ target: el }));
    observer.observe(el);
    (el.__gothicResizeObservers ||= []).push(observer);
    return;
  }
  el.addEventListener(event, handler);
}

export async function rpc(name, args = [], scope = null) {
  // The runtime is served from <base>/_gothic/runtime.js, so the app base is
  // its parent directory. This keeps RPC working when an app is mounted under
  // a prefix.
  const request = {
    method: "POST",
    headers: requestHeaders("application/json"),
    body: JSON.stringify({ args }),
  };
  if (scope && scope.signal) request.signal = scope.signal;
  const res = await fetch(new URL(`_gothic/rpc/${encodeURIComponent(name)}`, appBaseURL()), request);
  let data = null;
  try {
    data = await res.json();
  } catch (_) {
    data = null;
  }
  if (!res.ok || (data && data.error)) {
    throw rpcResponseError(name, res, (data && data.error) || {});
  }
  return data ? data.result : undefined;
}

export function len(value) {
  if (value == null) return 0;
  if (Array.isArray(value) || typeof value === "string") return value.length;
  if (typeof value === "object") return Object.keys(value).length;
  return 0;
}

export function entries(value) {
  if (value == null) return [];
  if (Array.isArray(value)) return value.map((item, index) => [index, item]);
  if (typeof value === "object") return Object.entries(value);
  return [];
}

function decodeRouteSegment(value) {
  try {
    return decodeURIComponent(value);
  } catch (_) {
    return value;
  }
}

export function decodePath(value) {
  return String(value ?? "").split("/").map(decodeRouteSegment).join("/");
}

function routeSegments(value) {
  return String(value ?? "").split("/");
}

export function routeParams(pattern, path) {
  const patternParts = routeSegments(pattern);
  const pathParts = routeSegments(path);
  const params = {};
  let pi = 0;
  for (let i = 0; i < patternParts.length; i++) {
    const part = patternParts[i];
    if (part.startsWith("*")) {
      const name = part.slice(1);
      if (name === "" || i !== patternParts.length - 1) return null;
      params[name] = pathParts.slice(pi).join("/");
      pi = pathParts.length;
      continue;
    }
    if (part.startsWith(":")) {
      let name = part.slice(1);
      const optional = name.endsWith("?");
      if (optional) name = name.slice(0, -1);
      if (name === "") return null;
      if (optional && !allOptional(patternParts.slice(i))) return null;
      if (pi >= pathParts.length || pathParts[pi] === "") {
        if (optional) continue;
        return null;
      }
      params[name] = pathParts[pi];
      pi++;
      continue;
    }
    if (pi >= pathParts.length || part !== pathParts[pi]) return null;
    pi++;
  }
  for (const rest of pathParts.slice(pi)) {
    if (rest !== "") return null;
  }
  return params;
}

function allOptional(parts) {
  return parts.every((part) => part.startsWith(":") && part.endsWith("?"));
}

export function routeBuild(pattern, ...pairs) {
  if (pairs.length % 2 !== 0) throw new Error("route.Build needs name and value pairs");
  const values = {};
  for (let i = 0; i < pairs.length; i += 2) values[pairs[i]] = pairs[i + 1];
  const used = {};
  const out = [];
  for (const part of String(pattern ?? "").split("/")) {
    if (part.startsWith("*")) {
      const name = part.slice(1);
      const value = values[name];
      if (!value) continue;
      used[name] = true;
      out.push(String(value).split("/").map(encodeURIComponent).join("/"));
      continue;
    }
    if (part.startsWith(":")) {
      const optional = part.endsWith("?");
      const name = optional ? part.slice(1, -1) : part.slice(1);
      if (!(name in values)) {
        if (optional) continue;
        throw new Error(`route.Build: missing "${name}"`);
      }
      used[name] = true;
      const value = values[name];
      if (value === "" || value == null) {
        if (optional) continue;
        throw new Error(`route.Build: "${name}" is empty`);
      }
      out.push(encodeURIComponent(String(value)));
      continue;
    }
    out.push(part);
  }
  for (const name of Object.keys(values)) {
    if (!used[name]) throw new Error(`route.Build: unknown parameter "${name}"`);
  }
  return out.join("/");
}

export function visitClick(event) {
  if (event.defaultPrevented || event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
  const el = event.currentTarget;
  if (!el || !el.hasAttribute("href")) return;
  if (el.hasAttribute("download")) return;
  if (el.target && el.target !== "_self") return;
  const url = new URL(el.href, location.href);
  if (url.origin !== location.origin) return;
  event.preventDefault();
  visit(url.href);
}

export async function visit(href, push = true) {
  const target = new URL(href, location.href);
  if (target.origin !== location.origin) {
    location.assign(target.href);
    return;
  }
  let doc;
  try {
    const res = await fetch(target.href, {
      headers: { "X-Gothic-Visit": "1" },
      credentials: "same-origin",
    });
    if (!res.ok) {
      location.assign(target.href);
      return;
    }
    doc = new DOMParser().parseFromString(await res.text(), "text/html");
  } catch (_) {
    location.assign(target.href);
    return;
  }
  const next = doc.querySelector("[data-gothic-root]");
  const current = document.querySelector("[data-gothic-root]");
  const script = doc.querySelector('script[type="module"][src*="/_gothic/modules/"]');
  if (!next || !current || !script) {
    location.assign(target.href);
    return;
  }
  destroyComponentTree(current);
  disposeApp(current);
  current.replaceWith(document.importNode(next, true));
  const src = new URL(script.getAttribute("src"), target.href);
  src.searchParams.set("v", String(Date.now()));
  const tag = document.createElement("script");
  tag.type = "module";
  tag.src = src.href;
  document.body.appendChild(tag);
  if (push) history.pushState({ gothicVisit: true }, "", target.href);
  window.scrollTo(0, 0);
}

if (typeof window !== "undefined") {
  window.addEventListener("popstate", () => {
    if (globalThis.__gothicVisit) visit(location.href, false);
  });
  window.__gothicSend = (rootID, msg) => sendTo(rootID, msg);
}

function joinRoutePath(prefix, pattern) {
  if (!prefix) return pattern;
  if (!pattern) return prefix;
  return `${String(prefix).replace(/\/$/, "")}/${String(pattern).replace(/^\//, "")}`;
}

export function virtualWindow(scrollTop, rowHeight, viewportHeight, total) {
  if (!(rowHeight > 0) || !(total > 0)) {
    return { Start: 0, Count: 0, Top: 0, Bottom: 0 };
  }
  let count = Math.floor(viewportHeight / rowHeight);
  if (count < 1) count = 1;
  if (count > total) count = total;
  let start = Math.floor(scrollTop / rowHeight);
  if (start < 0) start = 0;
  const maxStart = total - count;
  if (start > maxStart) start = maxStart;
  return {
    Start: start,
    Count: count,
    Top: start * rowHeight,
    Bottom: (total - start - count) * rowHeight,
  };
}

export function virtualVariableWindow(heights, estimate, scrollTop, viewportHeight, total) {
  if (!(total > 0)) return { Start: 0, Count: 0, Top: 0, Bottom: 0 };
  if (!(estimate > 0)) estimate = 40;
  if (!(viewportHeight > 0)) viewportHeight = 1;
  if (scrollTop < 0) scrollTop = 0;
  const heightAt = (i) => {
    const h = heights ? heights[i] : 0;
    return h > 0 ? h : estimate;
  };
  let top = 0;
  let start = 0;
  for (let i = 0; i < total; i++) {
    const h = heightAt(i);
    if (top + h > scrollTop) {
      start = i;
      break;
    }
    top += h;
    start = i + 1;
  }
  if (start >= total) {
    start = total - 1;
    top = 0;
    for (let i = 0; i < start; i++) top += heightAt(i);
  }
  let count = 0;
  let used = 0;
  for (let i = start; i < total; i++) {
    const h = heightAt(i);
    if (used > 0 && used + h > viewportHeight) break;
    used += h;
    count++;
    if (used >= viewportHeight) break;
  }
  if (count < 1) count = 1;
  let bottom = 0;
  for (let i = start + count; i < total; i++) bottom += heightAt(i);
  return { Start: start, Count: count, Top: top, Bottom: bottom };
}

export function virtualRowsWindow(heights, rowHeight, estimate, scrollTop, viewportHeight, total) {
  if (rowHeight > 0) {
    return virtualWindow(scrollTop, rowHeight, viewportHeight, total);
  }
  return virtualVariableWindow(heights, estimate, scrollTop, viewportHeight, total);
}

export function px(value) {
  return `${value}px`;
}

export function readState(id) {
  const el = document.querySelector(`script[data-gothic-state="${id}"]`);
  if (!el) return {};
  try {
    return JSON.parse(el.textContent || "{}");
  } catch (_) {
    return {};
  }
}

const devPrefix = "gothic:dev:";
const devPendingKey = devPrefix + "pending";
const devPendingTTL = 15000;

function devActive() {
  return typeof window !== "undefined" && !!window.__gothicDev;
}

function devPending() {
  if (!devActive()) return false;
  try {
    const at = Number(sessionStorage.getItem(devPendingKey) || 0);
    return at > 0 && Date.now() - at < devPendingTTL;
  } catch (_) {
    return false;
  }
}

function devRead(key) {
  try {
    return sessionStorage.getItem(devPrefix + key);
  } catch (_) {
    return null;
  }
}

function devWrite(key, value) {
  try {
    sessionStorage.setItem(devPrefix + key, value);
  } catch (_) {}
}

function devComponentKey(root) {
  if (!root || !root.getAttribute) return "";
  const type = root.getAttribute("data-gothic-component") || "";
  const id = root.getAttribute("data-gothic-component-id") || "";
  if (!type || !id) return "";
  return "component:" + type + ":" + id;
}

// mergeDevState restores saved values over the fresh server model. Keys that
// only exist on the server survive, so a new model field gets its zero value.
export function mergeDevState(current, saved) {
  if (saved == null) return current;
  if (Array.isArray(current) && Array.isArray(saved)) {
    return saved.map((item, i) => mergeDevState(current[i], item));
  }
  if (current && saved && typeof current === "object" && typeof saved === "object") {
    const out = { ...current };
    for (const key of Object.keys(saved)) out[key] = mergeDevState(current[key], saved[key]);
    return out;
  }
  return saved;
}

export function readDevState(id) {
  if (!devPending()) return null;
  const raw = devRead("model:" + id);
  if (!raw) return null;
  try {
    return JSON.parse(raw);
  } catch (_) {
    return null;
  }
}

export function writeDevState(id, model) {
  if (!devActive()) return;
  try {
    devWrite("model:" + id, JSON.stringify(model));
  } catch (_) {}
}

export function readDevComponentState(root) {
  if (!devPending()) return null;
  const key = devComponentKey(root);
  if (!key) return null;
  const raw = devRead(key);
  if (!raw) return null;
  try {
    return JSON.parse(raw);
  } catch (_) {
    return null;
  }
}

export function writeDevComponentState(root, model) {
  if (!devActive()) return;
  const key = devComponentKey(root);
  if (!key) return;
  try {
    devWrite(key, JSON.stringify(model));
  } catch (_) {}
}

function truthy(value) {
  if (value === null || value === undefined || value === false) return false;
  if (typeof value === "string") return value !== "" && value !== "false";
  if (typeof value === "number") return value !== 0 && !Number.isNaN(value);
  return true;
}

function stringify(value) {
  if (value === null || value === undefined) return "";
  if (typeof value === "boolean") return value ? "true" : "false";
  return String(value);
}

function isBooleanAttribute(name) {
  switch (name) {
    case "checked":
    case "disabled":
    case "selected":
    case "readonly":
    case "required":
    case "multiple":
    case "autofocus":
    case "hidden":
    case "open":
    case "inert":
    case "novalidate":
    case "formnovalidate":
      return true;
    default:
      return false;
  }
}

function isTokenAttribute(name) {
  return name.startsWith("aria-") || name.startsWith("data-");
}

function attr(scope, marker, value) {
  const key = `data-gothic-attr-${marker}`;
  const selector = `[${key}]`;
  const el = findEl(scope, selector);
  if (!el) return;

  const name = el.getAttribute(key);
  const next = stringify(value);
  if (name === "checked") {
    const active = truthy(value);
    el.checked = active;
    if (active) el.setAttribute(name, "");
    else el.removeAttribute(name);
    return;
  }
  if (name === "value") {
    if (el.value !== next) el.value = next;
    if (el.getAttribute(name) !== next) el.setAttribute(name, next);
    return;
  }
  if (isBooleanAttribute(name)) {
    if (truthy(value)) el.setAttribute(name, "");
    else el.removeAttribute(name);
    return;
  }
  if (isTokenAttribute(name)) {
    if (value == null || next === "") el.removeAttribute(name);
    else el.setAttribute(name, next);
    return;
  }
  if (value == null) {
    el.removeAttribute(name);
    return;
  }
  el.setAttribute(name, next);
}

function classToggle(scope, marker, active) {
  const key = `data-gothic-class-${marker}`;
  const selector = `[${key}]`;
  const el = findEl(scope, selector);
  if (!el) return;

  const name = el.getAttribute(key);
  if (name) el.classList.toggle(name, truthy(active));
}

function focus(scope, marker, active) {
  const selector = `[data-gothic-focus="${marker}"]`;
  const el = findEl(scope, selector);
  if (!el) return;

  if (truthy(active)) {
    if (!el.__gothicFocused) {
      el.__gothicFocused = true;
      setTimeout(() => {
        if (el.__gothicFocused) el.focus();
      }, 0);
    }
  } else {
    if (el.__gothicFocused) el.blur();
    el.__gothicFocused = false;
  }
}

function scroll(scope, marker, active) {
  const selector = `[data-gothic-scroll="${marker}"]`;
  const el = findEl(scope, selector);
  if (!el) return;

  if (truthy(active)) {
    if (!el.__gothicScrolled) {
      el.__gothicScrolled = true;
      setTimeout(() => {
        if (el.__gothicScrolled) el.scrollIntoView({ block: "nearest" });
      }, 0);
    }
  } else {
    el.__gothicScrolled = false;
  }
}


const ifControllers = new WeakMap();

function ifServerBranch(open, marker) {
  const node = open.nextSibling;
  if (!node || node.nodeType !== 8) return null;
  if (node.nodeValue === `g:if:${marker}:then`) return "then";
  if (node.nodeValue === `g:if:${marker}:else`) return "else";
  return null;
}

function ifClear(open, close) {
  let node = open.nextSibling;
  while (node && node !== close) {
    const next = node.nextSibling;
    destroyComponentTree(node);
    node.remove();
    node = next;
  }
}

function ifBlockInternal(scope, marker, test, buildThen, buildElse, bindThen, bindElse) {
  const open = findComment(scope, `g:if:${marker}:open`);
  const close = findComment(scope, `g:if:${marker}:close`);
  if (!open || !close) return;

  let state = ifControllers.get(open);
  if (!state) {
    state = { branch: null, started: false };
    ifControllers.set(open, state);
  }

  const want = test ? "then" : "else";

  if (!state.started) {
    state.started = true;
    const rendered = ifServerBranch(open, marker);
    if (rendered) {
      state.branch = rendered;
    }
  }

  if (state.branch === want) {
    (want === "then" ? bindThen : bindElse)(open.parentNode);
    return;
  }

  ifClear(open, close);
  close.parentNode.insertBefore(document.createComment(`g:if:${marker}:${want}`), close);
  const frag = want === "then" ? buildThen() : buildElse();
  close.parentNode.insertBefore(frag, close);
  state.branch = want;
  (want === "then" ? bindThen : bindElse)(open.parentNode);
}

function popover(scope, marker, open) {
  const el = findEl(scope, `[data-gothic-popover="${marker}"]`);
  if (!el) return;
  try {
    if (truthy(open)) {
      if (!el.matches(":popover-open")) el.showPopover();
    } else if (el.matches(":popover-open")) {
      el.hidePopover();
    }
  } catch (_) {}
}

function dialog(scope, marker, open) {
  const el = findEl(scope, `[data-gothic-dialog="${marker}"]`);
  if (!el) return;
  try {
    if (truthy(open)) {
      if (!el.open) el.showModal();
    } else if (el.open) {
      el.close();
    }
  } catch (_) {}
}

function roving(scope, marker, selector, activate) {
  const container = findEl(scope, `[data-gothic-roving="${marker}"]`);
  if (!container || container.__gothicRoving) return;
  container.__gothicRoving = true;
  container.addEventListener("keydown", (event) => {
    if (event.ctrlKey || event.metaKey || event.altKey) return;
    const items = [...container.querySelectorAll(selector)].filter((el) => !el.disabled && el.getAttribute("aria-disabled") !== "true");
    if (!items.length) return;
    let index = items.indexOf(document.activeElement);
    if (index < 0) index = 0;
    const key = event.key;
    if (key === "Home") index = 0;
    else if (key === "End") index = items.length - 1;
    else if (key === "ArrowRight" || key === "ArrowDown") index = (index + 1) % items.length;
    else if (key === "ArrowLeft" || key === "ArrowUp") index = (index - 1 + items.length) % items.length;
    else if (key === "Enter" || key === " ") {
      const active = document.activeElement;
      if (active && container.contains(active) && !["BUTTON", "A", "INPUT"].includes(active.tagName)) {
        event.preventDefault();
        active.click();
      }
      return;
    } else return;
    event.preventDefault();
    const next = items[index];
    if (!next.hasAttribute("tabindex") && next.tabIndex < 0) next.tabIndex = -1;
    next.focus();
    if (activate) next.click();
  });
}

export function createBindings(root, skipComponents = true) {
  const scope = { root, skipComponents };
  return {
    attr(marker, value) { attr(scope, marker, value); },
    classToggle(marker, active) { classToggle(scope, marker, active); },
    focus(marker, active) { focus(scope, marker, active); },
    scroll(marker, active) { scroll(scope, marker, active); },
    popover(marker, open) { popover(scope, marker, open); },
    dialog(marker, open) { dialog(scope, marker, open); },
    roving(marker, selector, activate) { roving(scope, marker, selector, activate); },
    text(marker, value) { text(scope, marker, value); },
    on(marker, event, handler) { on(scope, marker, event, handler); },
    ifBlock(marker, test, buildThen, buildElse, bindThen, bindElse) {
      ifBlockInternal(scope, marker, test, buildThen, buildElse, bindThen, bindElse);
    },
    list(marker, render, hydrate, key) { return list(scope, marker, render, hydrate, key); },
  };
}
