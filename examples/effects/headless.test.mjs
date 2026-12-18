import test from "node:test";
import assert from "node:assert/strict";
import { mkdtemp, readFile, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";

async function loadModule(t) {
  const dir = fileURLToPath(new URL(".", import.meta.url));
  const runtimeURL = pathToFileURL(join(dir, "../../client/runtime/gothic.js")).href;
  const source = await readFile(join(dir, "app_gothic.js"), "utf8");
  const patched = source.replace(/from\s*["']\.\.\/runtime\.js["']/, `from ${JSON.stringify(runtimeURL)}`);
  if (patched === source) {
    throw new Error("generated app does not import ../runtime.js");
  }
  const temp = await mkdtemp(join(tmpdir(), "gothic-headless-"));
  t.after(() => rm(temp, { recursive: true, force: true }));
  const path = join(temp, "app.mjs");
  await writeFile(path, patched);
  return import(pathToFileURL(path).href);
}

async function settle() {
  for (let i = 0; i < 12; i++) await Promise.resolve();
}

test("generated app runs headlessly with commands and subscriptions", async (t) => {
  t.mock.timers.enable({ apis: ["setInterval", "setTimeout"] });
  globalThis.__gothicTestModel = {
    Query: "",
    Result: "",
    Searching: false,
    Error: "",
    Ticking: false,
    Ticks: 0,
    Watching: false,
    WatchLabel: "live",
    WatchCount: 0,
    LastLine: "",
  };
  t.after(() => {
    delete globalThis.__gothicTestModel;
  });

  const previousFetch = globalThis.fetch;
  let watchSignal = null;
  globalThis.fetch = async (url, init = {}) => {
    const name = decodeURIComponent(String(url).split("/").pop());
    const { args = [] } = JSON.parse(init.body || "{}");
    if (name === "Watch") {
      watchSignal = init.signal || null;
      const encoder = new TextEncoder();
      const body = new ReadableStream({
        start(controller) {
          controller.enqueue(encoder.encode(': connected\n\ndata: {"Text":"live 1"}\n\n'));
          controller.enqueue(encoder.encode(`data: {"Text":"${args[0]} 2"}\n\n`));
          controller.close();
        },
      });
      return { ok: true, status: 200, body };
    }
    if (name === "Search") {
      return {
        ok: true,
        status: 200,
        json: async () => ({ result: String(args[0]).toUpperCase() }),
      };
    }
    if (name === "Check") {
      return {
        ok: false,
        status: 500,
        json: async () => ({ error: { code: "internal", message: "check failed" } }),
      };
    }
    throw new Error(`unexpected rpc ${name}`);
  };
  t.after(() => {
    globalThis.fetch = previousFetch;
  });

  const mod = await loadModule(t);
  const app = mod.__gothicTest;
  t.after(() => app.dispose());
  assert.equal(app.model.Ticks, 0);

  app.send({ tag: "ToggleTicking" });
  assert.equal(app.model.Ticking, true);
  t.mock.timers.tick(1000);
  assert.equal(app.model.Ticks, 1);
  app.send({ tag: "ToggleTicking" });
  t.mock.timers.tick(1000);
  assert.equal(app.model.Ticks, 1);

  app.send({ tag: "QueryChanged", Query: "ada" });
  assert.equal(app.model.Searching, true);
  t.mock.timers.tick(299);
  await settle();
  assert.equal(app.model.Result, "");
  t.mock.timers.tick(1);
  await settle();
  assert.equal(app.model.Searching, false);
  assert.equal(app.model.Result, "ADA");

  app.send({ tag: "ToggleWatching" });
  await settle();
  assert.equal(app.model.Watching, true);
  assert.equal(app.model.WatchCount, 2);
  assert.equal(app.model.LastLine, "live 2");
  app.send({ tag: "ToggleWatching" });
  assert.equal(watchSignal.aborted, true);

  app.send({ tag: "CheckRequested" });
  await settle();
  assert.equal(app.model.Error, "check failed");
  app.flush();
});
