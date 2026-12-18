import test from "node:test";
import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";

import {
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
