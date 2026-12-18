import test from "node:test";
import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";

import {
  createBindings,
  createLifetime,
  createLoop,
  createSubscriptions,
  decodePath,
  registerApp,
  routeBuild,
  routeParams,
  runCommand,
  sendTo,
  virtualRowsWindow,
  virtualVariableWindow,
  virtualWindow,
} from "./gothic.js";

function deferred() {
  let resolve;
  let reject;
  const promise = new Promise((res, rej) => {
    resolve = res;
    reject = rej;
  });
  return { promise, resolve, reject };
}

test("createLoop drains messages in FIFO order and renders once", () => {
  const frames = [];
  const applied = [];
  let renders = 0;
  let model = 0;
  let loop;
  loop = createLoop({
    schedule(fn) {
      frames.push(fn);
    },
    apply(msg) {
      applied.push(msg);
      if (msg === 1) {
        loop.send(2);
        loop.send(3);
      }
      model += msg;
      return null;
    },
    render() {
      renders++;
    },
  });

  loop.send(1);

  assert.deepEqual(applied, [1, 2, 3]);
  assert.equal(renders, 0);
  assert.equal(frames.length, 1);

  frames.shift()();
  assert.equal(renders, 1);
  assert.equal(model, 6);
});

test("createLoop defers messages sent during render", () => {
  const order = [];
  const frames = [];
  let loop;
  let renders = 0;
  loop = createLoop({
    schedule(fn) {
      frames.push(fn);
    },
    apply(msg) {
      order.push(`apply:${msg}`);
      return null;
    },
    render() {
      renders++;
      order.push(`render:${renders}`);
      if (renders === 1) {
        loop.send(2);
        order.push("render:end");
      }
    },
  });

  loop.send(1);
  assert.deepEqual(order, ["apply:1"]);
  frames.shift()();
  assert.equal(renders, 1);
  assert.deepEqual(order, ["apply:1", "render:1", "render:end", "apply:2"]);
  frames.shift()();
  assert.equal(renders, 2);
  assert.deepEqual(order, ["apply:1", "render:1", "render:end", "apply:2", "render:2"]);
});

test("createLoop stops applying and rendering after dispose", () => {
  let renders = 0;
  let applied = 0;
  const loop = createLoop({
    schedule(fn) {
      fn();
    },
    apply() {
      applied++;
      return null;
    },
    render() {
      renders++;
    },
  });

  loop.send(1);
  loop.dispose();
  loop.send(2);

  assert.equal(applied, 1);
  assert.equal(renders, 1);
});

test("createLifetime aborts and runs cleanups once", () => {
  const lifetime = createLifetime();
  let cleanups = 0;
  let aborted = false;
  lifetime.signal.addEventListener("abort", () => {
    aborted = true;
  });
  lifetime.onDispose(() => {
    cleanups++;
  });

  lifetime.dispose();
  lifetime.dispose();

  assert.equal(lifetime.alive, false);
  assert.equal(aborted, true);
  assert.equal(cleanups, 1);
});

test("runCommand dispatches the returned message", async () => {
  const lifetime = createLifetime();
  const sent = [];
  await runCommand(async () => ({ tag: "Done" }), lifetime, (msg) => sent.push(msg));
  assert.deepEqual(sent, [{ tag: "Done" }]);
});

test("runCommand turns failures into CommandFailed messages", async () => {
  const lifetime = createLifetime();
  const sent = [];
  await runCommand(
    async () => {
      const err = new Error("boom");
      err.code = "bad";
      err.procedure = "Ping";
      throw err;
    },
    lifetime,
    (msg) => sent.push(msg),
  );
  assert.deepEqual(sent, [
    { tag: "CommandFailed", Procedure: "Ping", Message: "boom", Code: "bad" },
  ]);
});

test("runCommand ignores cancellation and results after dispose", async () => {
  const lifetime = createLifetime();
  const sent = [];
  const aborted = async () => {
    const err = new Error("aborted");
    err.name = "AbortError";
    throw err;
  };
  await runCommand(aborted, lifetime, (msg) => sent.push(msg));
  assert.deepEqual(sent, []);

  const pending = deferred();
  const other = createLifetime();
  const result = runCommand(() => pending.promise, other, (msg) => sent.push(msg));
  other.dispose();
  pending.resolve({ tag: "Late" });
  await result;
  assert.deepEqual(sent, []);
});

test("runCommand runs batches concurrently and sequences in order", async () => {
  const lifetime = createLifetime();
  const sent = [];
  const first = deferred();
  const second = deferred();

  const batch = {
    __gothicBatch: [() => first.promise, () => second.promise],
  };
  const batchDone = runCommand(batch, lifetime, (msg) => sent.push(msg));
  second.resolve({ tag: "B" });
  await Promise.resolve();
  await Promise.resolve();
  assert.deepEqual(sent, [{ tag: "B" }]);
  first.resolve({ tag: "A" });
  await batchDone;
  assert.deepEqual(sent, [{ tag: "B" }, { tag: "A" }]);

  const order = [];
  const sequence = {
    __gothicSequence: [
      async () => {
        order.push("one");
        return { tag: "One" };
      },
      async () => {
        order.push("two");
        return { tag: "Two" };
      },
    ],
  };
  await runCommand(sequence, lifetime, (msg) => sent.push(msg));
  assert.deepEqual(order, ["one", "two"]);
  assert.deepEqual(sent.slice(-2), [{ tag: "One" }, { tag: "Two" }]);
});

test("runCommand Tick waits for the timer and stops on dispose", async () => {
  const lifetime = createLifetime();
  const sent = [];
  await runCommand(
    { __gothicTick: { duration: 1000000, msg: { tag: "Tick" } } },
    lifetime,
    (msg) => sent.push(msg),
  );
  assert.deepEqual(sent, [{ tag: "Tick" }]);

  const stopped = createLifetime();
  const pending = runCommand(
    { __gothicTick: { duration: 1000000, msg: { tag: "Late" } } },
    stopped,
    (msg) => sent.push(msg),
  );
  stopped.dispose();
  await pending;
  assert.deepEqual(sent, [{ tag: "Tick" }]);
});

test("runCommand Latest cancels the previous command at the same key", async () => {
  const lifetime = createLifetime();
  const sent = [];
  let firstAborted = false;
  const first = {
    __gothicLatest: {
      key: "same",
      cmd: (scope) =>
        new Promise((_, reject) => {
          scope.signal.addEventListener("abort", () => {
            firstAborted = true;
            const err = new Error("aborted");
            err.name = "AbortError";
            reject(err);
          });
        }),
    },
  };
  const second = {
    __gothicLatest: {
      key: "same",
      cmd: async () => ({ tag: "Second" }),
    },
  };

  const p1 = runCommand(first, lifetime, (msg) => sent.push(msg));
  const p2 = runCommand(second, lifetime, (msg) => sent.push(msg));
  await p2;
  await p1;

  assert.equal(firstAborted, true);
  assert.deepEqual(sent, [{ tag: "Second" }]);
});

function fakeEvents() {
  const listeners = new Map();
  return {
    addEventListener(name, fn) {
      if (!listeners.has(name)) listeners.set(name, new Set());
      listeners.get(name).add(fn);
    },
    removeEventListener(name, fn) {
      if (listeners.has(name)) listeners.get(name).delete(fn);
    },
    emit(name, event) {
      for (const fn of [...(listeners.get(name) || [])]) fn(event);
    },
    count(name) {
      return listeners.has(name) ? listeners.get(name).size : 0;
    },
  };
}

test("createSubscriptions runs and stops Every timers", () => {
  const lifetime = createLifetime();
  const sent = [];
  const timers = new Map();
  let next = 0;
  const env = {
    setInterval(fn, ms) {
      const id = ++next;
      timers.set(id, { fn, ms });
      return id;
    },
    clearInterval(id) {
      timers.delete(id);
    },
  };
  const subs = createSubscriptions(lifetime, (msg) => sent.push(msg), env);

  subs.sync([{ id: "tick", kind: "every", duration: 2000000000, msg: { tag: "A" } }]);
  assert.equal(timers.size, 1);
  assert.equal([...timers.values()][0].ms, 2000);
  [...timers.values()][0].fn();
  assert.deepEqual(sent, [{ tag: "A" }]);

  subs.sync([{ id: "tick", kind: "every", duration: 2000000000, msg: { tag: "B" } }]);
  assert.equal(timers.size, 1);
  [...timers.values()][0].fn();
  assert.deepEqual(sent, [{ tag: "A" }, { tag: "B" }]);

  subs.sync([{ id: "tick", kind: "every", duration: 500000000, msg: { tag: "B" } }]);
  assert.equal(timers.size, 1);
  assert.equal([...timers.values()][0].ms, 500);

  subs.sync([]);
  assert.equal(timers.size, 0);

  subs.sync([{ id: "tick", kind: "every", duration: 500000000, msg: { tag: "C" } }]);
  assert.equal(timers.size, 1);
  lifetime.dispose();
  assert.equal(timers.size, 0);
});

test("createSubscriptions delivers visibility, online, and resize events", () => {
  const lifetime = createLifetime();
  const sent = [];
  const win = fakeEvents();
  win.innerWidth = 800;
  win.innerHeight = 600;
  const doc = fakeEvents();
  doc.visibilityState = "visible";
  const subs = createSubscriptions(lifetime, (msg) => sent.push(msg), { window: win, document: doc });

  subs.sync([
    { id: "vis", kind: "visibility" },
    { id: "net", kind: "online" },
    { id: "size", kind: "resize" },
  ]);
  assert.deepEqual(sent, [{ tag: "Resize", Width: 800, Height: 600 }]);

  doc.visibilityState = "hidden";
  doc.emit("visibilitychange");
  win.emit("offline");
  win.innerWidth = 1024;
  win.innerHeight = 768;
  win.emit("resize");
  assert.deepEqual(sent.slice(1), [
    { tag: "VisibilityChanged", Visible: false },
    { tag: "OnlineChanged", Online: false },
    { tag: "Resize", Width: 1024, Height: 768 },
  ]);

  assert.equal(doc.count("visibilitychange"), 1);
  assert.equal(win.count("online"), 1);
  assert.equal(win.count("resize"), 1);

  subs.sync([]);
  assert.equal(doc.count("visibilitychange"), 0);
  assert.equal(win.count("online"), 0);
  assert.equal(win.count("resize"), 0);

  subs.sync([{ id: "vis2", kind: "visibility" }]);
  lifetime.dispose();
  assert.equal(doc.count("visibilitychange"), 0);
});

test("registerApp exposes a send handle and clears it on dispose", () => {
  const root = {
    getAttribute(name) {
      return name === "data-gothic-root" ? "app" : null;
    },
  };
  const sent = [];
  let disposed = 0;
  const previous = globalThis.document;
  globalThis.document = { querySelectorAll: () => [root] };
  try {
    const dispose = registerApp(root, () => {
      disposed++;
    }, (msg) => sent.push(msg));

    assert.equal(sendTo("missing", { tag: "X" }), false);
    assert.equal(sendTo("app", { tag: "A" }), true);
    assert.deepEqual(sent, [{ tag: "A" }]);

    dispose();
    assert.equal(disposed, 1);
    assert.equal(sendTo("app", { tag: "B" }), false);
    assert.deepEqual(sent, [{ tag: "A" }]);
  } finally {
    if (previous === undefined) delete globalThis.document;
    else globalThis.document = previous;
  }
});

test("createLoop catches update and render errors without wedging", () => {
  const frames = [];
  const applied = [];
  const reported = [];
  let renders = 0;
  const loop = createLoop({
    schedule(fn) {
      frames.push(fn);
    },
    apply(msg) {
      if (msg === 1) throw new Error("bad update");
      applied.push(msg);
      return null;
    },
    render() {
      renders++;
      if (renders === 1) throw new Error("bad render");
    },
    onError(err, phase, msg) {
      reported.push([phase, msg, err.message]);
    },
  });

  loop.send(1);
  loop.send(2);
  assert.deepEqual(applied, [2]);
  assert.deepEqual(reported, [["update", 1, "bad update"]]);
  assert.equal(frames.length, 1);

  frames.shift()();
  assert.deepEqual(reported, [
    ["update", 1, "bad update"],
    ["render", undefined, "bad render"],
  ]);
  assert.equal(renders, 1);

  loop.send(3);
  assert.deepEqual(applied, [2, 3]);
  frames.shift()();
  assert.equal(renders, 2);
});

const routeCases = JSON.parse(await readFile(new URL("../../route/testdata/cases.json", import.meta.url), "utf8"));
const virtualCases = JSON.parse(await readFile(new URL("../../virtual/testdata/cases.json", import.meta.url), "utf8"));
const hydrationCases = JSON.parse(await readFile(new URL("../../internal/hydration/testdata/attributes.json", import.meta.url), "utf8"));

test("route Params matches shared cases", () => {
  for (const c of routeCases.params) {
    const got = routeParams(c.pattern, c.path);
    if (!c.matched) {
      assert.equal(got, null, c.name);
      continue;
    }
    assert.deepEqual(got, c.want, c.name);
  }
});

test("route Build matches shared cases", () => {
  for (const c of routeCases.build) {
    if (c.error) {
      assert.throws(() => routeBuild(c.pattern, ...c.pairs), Error, c.name);
      continue;
    }
    assert.equal(routeBuild(c.pattern, ...c.pairs), c.want, c.name);
  }
});

test("decodePath decodes each location path segment", () => {
  assert.equal(decodePath("/todos/hello%20world"), "/todos/hello world");
  assert.equal(decodePath("/files/a%20b/c"), "/files/a b/c");
  assert.equal(decodePath("/todos/100%25"), "/todos/100%");
  assert.equal(decodePath("/todos/%ZZ"), "/todos/%ZZ");
  assert.equal(decodePath(undefined), "");
});

test("virtual windows match shared cases", () => {
  for (const c of virtualCases.fixed) {
    assert.deepEqual(virtualWindow(c.scrollTop, c.rowHeight, c.viewportHeight, c.total), c.want, c.name);
  }
  for (const c of virtualCases.variable) {
    assert.deepEqual(
      virtualVariableWindow(c.heights, c.estimate, c.scrollTop, c.viewportHeight, c.total),
      c.want,
      c.name,
    );
  }
  for (const c of virtualCases.rows) {
    assert.deepEqual(
      virtualRowsWindow(c.heights, c.rowHeight, c.estimate, c.scrollTop, c.viewportHeight, c.total),
      c.want,
      c.name,
    );
  }
});

function stripQuotes(value) {
  if (value.startsWith('"') && value.endsWith('"')) return value.slice(1, -1);
  return value;
}

function matchesSelector(el, selector) {
  if (selector === ":popover-open") return !!el.__popoverOpen;
  if (!selector.startsWith("[") || !selector.endsWith("]")) return false;
  const body = selector.slice(1, -1);
  const tilde = body.indexOf("~=");
  const eq = body.indexOf("=");
  let name = body;
  let op = "=";
  let value = null;
  if (tilde >= 0) {
    name = body.slice(0, tilde);
    op = "~=";
    value = stripQuotes(body.slice(tilde + 2));
  } else if (eq >= 0) {
    name = body.slice(0, eq);
    value = stripQuotes(body.slice(eq + 1));
  }
  if (!el.hasAttribute(name)) return false;
  if (value === null) return true;
  const actual = el.getAttribute(name);
  if (op === "~=") return actual.split(/\s+/).includes(value);
  return actual === value;
}

class FakeNode {
  constructor(nodeType, nodeValue = "") {
    this.nodeType = nodeType;
    this.nodeValue = nodeValue;
    this.parentNode = null;
    this.childNodes = [];
  }

  get firstChild() {
    return this.childNodes[0] || null;
  }

  get nextSibling() {
    if (!this.parentNode) return null;
    const siblings = this.parentNode.childNodes;
    return siblings[siblings.indexOf(this) + 1] || null;
  }

  appendChild(child) {
    if (child.parentNode) child.parentNode.removeChild(child);
    child.parentNode = this;
    this.childNodes.push(child);
    return child;
  }

  insertBefore(child, before) {
    if (child.parentNode) child.parentNode.removeChild(child);
    child.parentNode = this;
    const index = this.childNodes.indexOf(before);
    if (index < 0) this.childNodes.push(child);
    else this.childNodes.splice(index, 0, child);
    return child;
  }

  removeChild(child) {
    const index = this.childNodes.indexOf(child);
    if (index >= 0) this.childNodes.splice(index, 1);
    child.parentNode = null;
    return child;
  }

  remove() {
    if (this.parentNode) this.parentNode.removeChild(this);
  }
}

class FakeElement extends FakeNode {
  constructor(tag = "div") {
    super(1);
    this.tagName = tag.toUpperCase();
    this.attributes = new Map();
    this.listeners = new Map();
    this.classes = new Set();
    this.value = "";
    this.checked = false;
    this.open = false;
    this.tabIndex = -1;
    this.classList = {
      toggle: (name, active) => {
        if (active) this.classes.add(name);
        else this.classes.delete(name);
      },
      contains: (name) => this.classes.has(name),
    };
  }

  getAttribute(name) {
    return this.attributes.has(name) ? this.attributes.get(name) : null;
  }

  setAttribute(name, value) {
    this.attributes.set(name, String(value));
  }

  removeAttribute(name) {
    this.attributes.delete(name);
  }

  hasAttribute(name) {
    return this.attributes.has(name);
  }

  matches(selector) {
    return matchesSelector(this, selector);
  }

  closest(selector) {
    let node = this;
    while (node && node.nodeType === 1) {
      if (node.matches(selector)) return node;
      node = node.parentNode;
    }
    return null;
  }

  contains(node) {
    for (let current = node; current; current = current.parentNode) {
      if (current === this) return true;
    }
    return false;
  }

  querySelectorAll(selector) {
    const found = [];
    const walk = (node) => {
      for (const child of node.childNodes) {
        if (child.nodeType !== 1) continue;
        if (child.matches(selector)) found.push(child);
        walk(child);
      }
    };
    walk(this);
    return found;
  }

  querySelector(selector) {
    return this.querySelectorAll(selector)[0] || null;
  }

  addEventListener(event, handler) {
    if (!this.listeners.has(event)) this.listeners.set(event, []);
    this.listeners.get(event).push(handler);
  }
}

test("shared attribute contract matches runtime bindings", () => {
  for (const c of hydrationCases.attributes) {
    const root = new FakeElement();
    const el = new FakeElement(c.attr === "value" ? "input" : "div");
    el.setAttribute("data-gothic-attr-0", c.attr);
    root.appendChild(el);
    createBindings(root).attr("0", c.value);
    assert.equal(el.hasAttribute(c.attr), c.present, `${c.name}: presence`);
    if (c.present) assert.equal(el.getAttribute(c.attr), c.text, `${c.name}: value`);
    if (c.attr === "value") assert.equal(el.value, c.text, `${c.name}: value property`);
    if (c.attr === "checked") assert.equal(el.checked, c.present, `${c.name}: checked property`);
  }
});

test("shared truthiness drives boolean attributes", () => {
  for (const c of hydrationCases.truthy) {
    const root = new FakeElement();
    const el = new FakeElement();
    el.setAttribute("data-gothic-attr-0", "disabled");
    root.appendChild(el);
    createBindings(root).attr("0", c.value);
    assert.equal(el.hasAttribute("disabled"), c.want, c.name);
  }
});

test("binding scope controls nested component lookup", () => {
  const root = new FakeElement();
  const nested = new FakeElement();
  nested.setAttribute("data-gothic-component", "Child");
  const nestedEl = new FakeElement("span");
  nestedEl.setAttribute("data-gothic-attr-0", "title");
  nested.appendChild(nestedEl);
  root.appendChild(nested);

  createBindings(root, true).attr("0", "skipped");
  assert.equal(nestedEl.hasAttribute("title"), false);
  createBindings(root, false).attr("0", "applied");
  assert.equal(nestedEl.getAttribute("title"), "applied");
});

test("class toggles and text regions use shared truthiness", () => {
  const root = new FakeElement();
  const el = new FakeElement();
  el.setAttribute("data-gothic-class-0", "open");
  root.appendChild(el);
  const bindings = createBindings(root);
  bindings.classToggle("0", "false");
  assert.equal(el.classList.contains("open"), false);
  bindings.classToggle("0", "true");
  assert.equal(el.classList.contains("open"), true);

  const open = new FakeNode(8, "g:text:0:open");
  const text = new FakeNode(3, "old");
  const close = new FakeNode(8, "g:text:0:close");
  root.appendChild(open);
  root.appendChild(text);
  root.appendChild(close);
  bindings.text("0", 42);
  assert.equal(text.nodeValue, "42");
});
