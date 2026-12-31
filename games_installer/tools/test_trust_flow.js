// Execute the real action registry and event handler with a small DOM/IPC stub: the car's first answer brings its key,
// and the page sends the same action again with it.
const assert = require("node:assert/strict");
const fs = require("node:fs");
const vm = require("node:vm");
const path = require("node:path");
const nodes = new Map();
const calls = [];
const node = id => {
  if (!nodes.has(id)) nodes.set(id, { value: "", checked: false, hidden: false, classList: { toggle() {} }, querySelectorAll() { return []; } });
  return nodes.get(id);
};
const window = {
  goDoAction: async (...args) => { calls.push(args); return ""; },
  goPullDiagnostics: async (...args) => { calls.push(["diagnostics", ...args]); return ""; },
};
const ctx = vm.createContext({ window, document: { getElementById: node, querySelectorAll: () => [], addEventListener() {} }, console, navigator: { language: "en" } });
const source = fs.readFileSync(path.join(__dirname, "../web/app.js"), "utf8").replace(/boot\(\);\s*$/, "");
vm.runInContext(source, ctx);
vm.runInContext(`
  setBusy = () => {};
  setStatus = () => {};
  t = key => key;
  buildInput = () => { throw new Error('trusting must not rebuild the current form'); };
  wireCoreActions(); wireUninstallAndBackups(); wireDiagnostics();
`, ctx);
const told = [];
ctx.tellProblem = code => told.push(code);
for (const kind of ["inspect", "install", "recover", "unlockempty", "uninstall", "deletebackups", "diagnostics"]) {
  vm.runInContext(`
    state.fingerprint = '';
    state.pendingAction = {
      kind: ${JSON.stringify(kind)},
      input: { Head: '169.254.1.2', Apps: ['GameRoom'], UninstallApps: ['GameRoom'], Fingerprint: '' },
      label: 'GameRoom', sections: { system: true }, crashDump: true, libraries: false
    };
  `, ctx);
  window.__ipcEvent(kind, { Fingerprint: "SHA256:confirmed", Error: "first answer", Result: "first answer" });
  const [action, input, sections, dump, libraries] = calls.at(-1);
  assert.equal(action, kind);
  assert.equal(input.Fingerprint, "SHA256:confirmed");
  assert.equal(input.Head, "169.254.1.2");
  assert.deepEqual(Array.from(input.UninstallApps), ["GameRoom"]);
  if (kind === "diagnostics") {
    assert.equal(sections.system, true);
    assert.equal(dump, true);
    assert.equal(libraries, false);
  }
}
assert.equal(calls.length, 7);
assert.equal(told.length, 0);
// A key that changed later in the session is never accepted: the action is not sent again, and the page says why.
window.__ipcEvent("install", { Fingerprint: "SHA256:other", Problem: "keychanged", Result: "changed" });
assert.equal(calls.length, 7);
assert.deepEqual(told, ["keychanged"]);
console.log("All seven actions go on with the saved input; a changed key stops them.");

vm.runInContext(`
  applyInspection({CanRecover:false,CanUnlockEmpty:true,Result:'empty lock'});
`,ctx);
assert.equal(node('panel-recover').hidden,false);
assert.equal(node('action-recover').hidden,true);
assert.equal(node('action-unlock-empty').hidden,false);
vm.runInContext(`applyInspection({CanRecover:false,CanUnlockEmpty:false,Result:'released'});`,ctx);
assert.equal(node('panel-recover').hidden,true);
console.log('Release-only button appears independently of full install recovery.');
