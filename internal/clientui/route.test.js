const assert = require("node:assert/strict");
const test = require("node:test");
const fs = require("node:fs");
const vm = require("node:vm");

test("an unrestricted invitation leaves the next import usable", async () => {
  const elements = new Map();
  const element = id => {
    if (!elements.has(id)) elements.set(id, {
      value: "",
      replaceChildren(...options) { this.options = options; },
    });
    return elements.get(id);
  };
  let policy;
  const context = vm.createContext({
    location: { hash: "" }, sessionStorage: { getItem: () => null },
    document: { body: { classList: { toggle() {} } }, createElement: () => ({}) },
    $: element, post: async () => ({ ok: true }),
    fetch: async () => ({ ok: true, json: async () => ({ state: "off", policy }) }),
  });
  vm.runInContext(fs.readFileSync(require.resolve("./route.js"), "utf8"), context);
  policy = { domains: null, checked_at: "2026-01-01T00:00:00Z" };
  await context.runRoute("invite");
  assert.equal(element("routeInvite").disabled, false);
  assert.equal(element("routeDomainPicker").hidden, true);

  policy = { domains: ["example.org"], checked_at: "2026-01-01T00:00:01Z" };
  await context.runRoute("invite");
  assert.equal(element("routeDomainPicker").hidden, false);
  assert.equal(element("routeDomain").options[0].value, "example.org");
});
