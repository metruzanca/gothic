import test from "node:test";
import assert from "node:assert/strict";

import { createLifetime, createLoop, runCommand } from "./gothic.js";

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
