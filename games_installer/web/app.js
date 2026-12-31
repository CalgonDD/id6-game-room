// ID6 Game Room Installer - front end. Talks to the Go side only through the
// goXxx() functions main.go binds (each returns a Promise) and the single
// window.__ipcEvent(kind, payload) callback Go pushes results through.
// All UI state (busy, detected cars, accepted fingerprint, pending trust
// action) lives here - the Go side is stateless per call.

const LANGUAGES = [
  { code: "en", name: "English" },
  { code: "ru", name: "Русский" },
  { code: "es", name: "Español" },
  { code: "fr", name: "Français" },
  { code: "de", name: "Deutsch" },
  { code: "it", name: "Italiano" },
  { code: "pt", name: "Português" },
  { code: "nl", name: "Nederlands" },
  { code: "pl", name: "Polski" },
  { code: "tr", name: "Türkçe" },
  { code: "zh-Hans", name: "简体中文" },
  { code: "ja", name: "日本語" },
];

// Error/result codes the Go side returns directly (not through an SSH
// round-trip), so they can be localized exactly instead of as raw English.
const ERROR_CODES = {
  err_need_ips: "errNeedIps",
  err_need_custom_size: "errNeedCustomSize",
  err_need_diag_choice: "errNeedDiagChoice",
  err_car_busy: "errCarBusy",
};

const state = {
  theme: "dark",
  lang: "en",
  strings: {},
  fallbackStrings: {},
  busy: false,
  detected: [],
  fingerprint: "",          // the fingerprint this session has accepted
  pendingAction: null,      // Saved action kind, input and choices, sent again once the car is trusted
  car: null,                // what the car has said: { version, display, totalMB, freeMB }
  ready: false,             // Check compatibility/Install succeeded, nothing changed since
};

const el = (id) => document.getElementById(id);

// ---------------- i18n ----------------

function t(key, vars) {
  let s = state.strings[key];
  if (s === undefined) s = state.fallbackStrings[key];
  if (s === undefined) return key;
  if (vars) for (const k in vars) s = s.replace("{" + k + "}", vars[k]);
  return s;
}

// Outside links open in the PC's own browser (main.go openOutside); without this the window opened them itself.
document.addEventListener("click", (e) => {
  const a = e.target.closest && e.target.closest('a[target="_blank"]');
  if (a && window.openLink && /^https:/.test(a.href)) {
    e.preventDefault();
    window.openLink(a.href);
  }
});

async function loadLanguage(code) {
  const resp = await fetch("i18n/" + code + ".json");
  if (!resp.ok) throw new Error("missing language file " + code);
  return resp.json();
}

async function applyLanguage(code) {
  if (!LANGUAGES.some((l) => l.code === code)) code = "en";
  state.lang = code;
  document.documentElement.lang = code;
  state.fallbackStrings = await loadLanguage("en");
  state.strings = code === "en" ? state.fallbackStrings : await loadLanguage(code).catch(() => ({}));
  document.querySelectorAll("[data-i18n]").forEach((node) => {
    node.textContent = t(node.getAttribute("data-i18n"));
  });
  document.querySelectorAll("[data-i18n-title]").forEach((node) => {
    node.title = t(node.getAttribute("data-i18n-title"));
  });
  document.querySelectorAll("[data-i18n-placeholder]").forEach((node) => {
    node.placeholder = t(node.getAttribute("data-i18n-placeholder"));
  });
  el("check-remember").title = t("rememberTooltip");
  renderLanguageMenu();
  applyTheme(state.theme); // relabels its button
  renderCar();
  renderDiagSections();
}

function renderLanguageMenu() {
  const list = el("language-list");
  el("language-name").textContent = LANGUAGES.find((l) => l.code === state.lang).name;
  list.innerHTML = "";
  for (const lang of LANGUAGES) {
    const btn = document.createElement("button");
    btn.className = "menu-item" + (lang.code === state.lang ? " selected" : "");
    btn.innerHTML = '<span class="dot"></span><span></span>';
    btn.querySelector("span:last-child").textContent = lang.name;
    btn.onclick = () => {
      closeMenus();
      applyLanguage(lang.code);
      window.goSetLanguage(lang.code);
    };
    list.appendChild(btn);
  }
}

// ---------------- theme ----------------

function applyTheme(theme) {
  state.theme = theme === "light" ? "light" : "dark";
  document.body.setAttribute("data-theme", state.theme);
  el("theme-name").textContent = t(state.theme === "dark" ? "themeLight" : "themeDark"); // what a press gives
}

// ---------------- top bar ----------------

function closeMenus() {
  document.querySelectorAll(".menu.open").forEach((m) => m.classList.remove("open"));
}

function wireTopBar() {
  const menu = el("menu-language");
  menu.querySelector(".menu-btn").onclick = (e) => {
    menu.classList.toggle("open");
    e.stopPropagation();
  };
  document.addEventListener("click", closeMenus);
  el("action-theme").onclick = () => {
    applyTheme(state.theme === "dark" ? "light" : "dark");
    window.goSetTheme(state.theme);
  };
}

// ---------------- steps and My car ----------------

function goStep(n) {
  document.querySelectorAll("[data-pane]").forEach((p) => (p.hidden = Number(p.dataset.pane) !== n));
  document.querySelectorAll("#stepper [data-step]").forEach((b) => {
    const step = Number(b.dataset.step);
    b.classList.toggle("done", step < n);
    b.classList.toggle("current", step === n);
    if (step === n) b.setAttribute("aria-current", "step");
    else b.removeAttribute("aria-current");
  });
}

function wireSteps() {
  document.querySelectorAll("#stepper [data-step]").forEach((b) => (b.onclick = () => goStep(Number(b.dataset.step))));
  document.querySelectorAll("[data-plug-pick]").forEach((b) => (b.onclick = () => pickPlug(b.dataset.plugPick)));
  pickPlug("cable");
  document.querySelectorAll("[data-how]").forEach((b) => (b.onclick = () => openHow(b.dataset.how)));
  el("how-close").onclick = () => (el("how-sheet").hidden = true);
  goStep(1);
}

// My car: null is "not connected"; otherwise what the car's answers have said so far.
function setCar(facts) {
  state.car = facts && { ...state.car, ...facts };
  renderCar();
}

const LOW_SPACE_MB = 200;

function renderCar() {
  const car = state.car;
  el("car-state").textContent = t(car ? "carConnected" : "carNotConnected");
  el("car-state").classList.toggle("ok", !!car);
  el("car-empty").hidden = !!car;
  el("car-facts").hidden = !car;
  if (!car) return;
  el("car-version").textContent = car.version || "";
  el("car-version-row").hidden = !car.version;
  el("car-screen").textContent = car.display || "";
  el("car-screen-row").hidden = !car.display;
  el("car-space-row").hidden = !car.totalMB;
  if (!car.totalMB) return;
  el("car-space-fill").style.width = Math.round((100 * (car.totalMB - car.freeMB)) / car.totalMB) + "%";
  el("car-space-fill").classList.toggle("low", car.freeMB < LOW_SPACE_MB);
  el("car-space").textContent = t("carSpaceOf", { free: car.freeMB + " MB", total: car.totalMB + " MB" });
}

// ---------------- diagnostics list ----------------

let appList = []; // [{Name, Display}]: what Install installs
let diagSectionList = []; // [{Key, Label}]

// renderDiagSections runs again on every language switch, so boxes already there keep their ticks.
function renderDiagSections() {
  const container = el("diag-sections");
  const known = {}; // translated label, falling back to the Go-sent label
  for (const s of diagSectionList) known[s.Key] = t("diag_" + s.Key) !== "diag_" + s.Key ? t("diag_" + s.Key) : s.Label;
  const previous = {};
  container.querySelectorAll("input[type=checkbox]").forEach((i) => (previous[i.dataset.diag] = i.checked));
  const hasPrevious = Object.keys(previous).length > 0;
  container.innerHTML = "";
  for (const s of diagSectionList) {
    const label = document.createElement("label");
    label.className = "check";
    const checked = hasPrevious ? !!previous[s.Key] : true; // all start ticked
    label.innerHTML = `<input type="checkbox" data-diag="${s.Key}"${checked ? " checked" : ""}><span></span>`;
    label.querySelector("span").textContent = known[s.Key];
    container.appendChild(label);
  }
}

// ---------------- status / busy ----------------

function setStatus(text) {
  el("status-text").textContent = text;
  el("card-status").classList.toggle("empty", !text);
}

function setBusy(busy) {
  state.busy = busy;
  el("spinner").hidden = !busy;
  updateButtonStates();
}

function updateButtonStates() {
  const busy = state.busy;
  document.querySelectorAll(".btn").forEach((b) => (b.disabled = busy));
  if (!busy) {
    el("action-add-games").disabled = checkedOwn("yours-checked").length === 0;
    el("action-remove-games").disabled = checkedOwn("car-games").length === 0;
  }
}

// ---------------- building the action input ----------------

function buildInput() {
  const resolution = document.querySelector('input[name="res"]:checked');
  return {
    Head: el("field-head").value.trim(),
    Gateway: el("field-gateway").value.trim(),
    Local: state.local || "",
    Version: el("field-version").value.trim(),
    Password: el("field-password").value,
    Fingerprint: state.fingerprint,
    Apps: appList.map((a) => a.Name),
    Display: resolution ? resolution.value : "",
    Width: parseInt(el("field-width").value, 10) || 0,
    Height: parseInt(el("field-height").value, 10) || 0,
    Remember: el("field-remember").checked,
  };
}

function resetConnectionState() {
  state.fingerprint = "";
  state.pendingAction = null;
  state.ready = false;
  setCar(null);
  el("panel-recover").hidden = true;
}

// ---------------- result handling (mirrors the old applyResult) ----------------

function applyInspection(result) {
  if (result.CarGamesListed) renderCarGames(result.CarGames || []);
  state.ready = !!result.Ready;
  if (result.Version || result.Display) setCar({ version: result.Version, display: result.Display });
  if (result.TotalMB) setCar({ totalMB: result.TotalMB, freeMB: result.FreeMB });
  showDetected(result);
  el("panel-recover").hidden = !(result.CanRecover || result.CanUnlockEmpty);
  el("action-recover").hidden = !result.CanRecover;
  el("action-unlock-empty").hidden = !result.CanUnlockEmpty;
  const lines = [];
  if (result.Version) lines.push(result.Version);
  if (result.Display) lines.push(t("statusDisplay", { value: result.Display }));
  if (result.Touch) lines.push(result.Touch);
  if (result.Result) lines.push(result.Result);
  setStatus(lines.join("\n"));
  updateButtonStates();
}

// What the car reported fills the boxes, so nobody has to type the version or pick the screen size.
function showDetected(result) {
  if (result.Version) el("field-version").value = result.Version;
  if (!result.Resolution) return;
  const radio = document.querySelector(`input[name="res"][value="${result.Resolution}"]`) ||
    document.querySelector('input[name="res"][value="custom"]');
  radio.checked = true;
  el("custom-size").hidden = radio.value !== "custom";
  if (radio.value === "custom") [el("field-width").value, el("field-height").value] = result.Resolution.split("x");
}

// ---------------- action wiring ----------------

function wireFindCar() {
  el("action-find").onclick = () => {
    setStatus(t("statusFinding"));
    setBusy(true);
    window.goFindCar();
  };
}

function onFindCarResult(result) {
  setBusy(false);
  if (result.Error) {
    setStatus("");
    tellProblem({ statusNoLink: "nolink", statusNoGateway: "noreply" }[result.Error], {}, t(result.Error)); // the system's own words come through as they are
    return;
  }
  state.detected = result.Items || [];
  const select = el("field-detected");
  select.innerHTML = "";
  state.detected.forEach((item, i) => {
    const opt = document.createElement("option");
    opt.value = i;
    opt.textContent = [item.Gateway || item.Head, item.Local].filter(Boolean).join(" via ");
    select.appendChild(opt);
  });
  if (state.detected.length === 1) {
    select.selectedIndex = 0;
    pickCar(0);
  } else if (state.detected.length > 1) {
    state.local = "";
    el("field-gateway").value = "";
    resetConnectionState();
    select.selectedIndex = -1;
    setStatus("");
    tell("manyCars", { go: "", choices: state.detected.map((item, i) => [
      t("carNumber", { n: i + 1 }) + "  ·  " + (item.Gateway || item.Head), () => { select.selectedIndex = i; pickCar(i); }]) });
  } else {
    setStatus("");
    tellProblem("noreply", {}, t("statusNoGateway"));
  }
}

function pickCar(i) {
  const item = state.detected[i];
  if (!item) return;
  state.local = item.Local;
  el("field-gateway").value = item.Gateway;
  const head = el("field-head").value.trim();
  const onCable = (ip) => ip.startsWith("169.254.");
  if (item.Head) el("field-head").value = item.Head;
  // The usual or remembered address is no use when the car is on the other kind of network (a Wi-Fi adapter's own range).
  else if (head && onCable(head) !== onCable(item.Gateway || item.Local)) el("field-head").value = onCable(item.Gateway || item.Local) ? "169.254.199.119" : "";
  resetConnectionState();
  // Another address typed in by hand is not where Find car looked for SSH, so it says nothing about that one.
  setStatus("");
  if (item.NoSSH && ["", "169.254.199.119", item.Head].includes(el("field-head").value.trim())) tellProblem("locked", {}, t("statusFoundNoSSH"));
  else if (el("field-head").value.trim()) ACTIONS.inspect(); // found: goes on by itself
  else tellProblem("locked", {}, t("statusFoundGatewayOnly"));
}

function wireConnectionFields() {
  el("field-detected").onchange = (e) => pickCar(parseInt(e.target.value, 10));
  el("field-head").oninput = resetConnectionState;
  el("field-gateway").oninput = resetConnectionState;
  el("field-remember").onchange = () => {
    if (!el("field-remember").checked) window.goClearRemembered();
  };
  document.querySelectorAll('input[name="res"]').forEach((rb) => {
    rb.onchange = () => {
      el("custom-size").hidden = rb.value !== "custom";
      el("panel-recover").hidden = true;
      state.ready = false;
      updateButtonStates();
    };
  });
}

// What each action does when (re)started: every button registers here, and trustCar and Try again look it up here.
const ACTIONS = {};

// The Go side refused to start the action.
function sayRefused(code) {
  const problem = { err_need_ips: "badaddress", err_need_custom_size: "badscreen", err_car_busy: "carbusy" }[code];
  setStatus("");
  if (problem) tellProblem(problem, {}, t(ERROR_CODES[code]));
  else setStatus(t(ERROR_CODES[code] || code));
}

function runAction(action, label, input) {
  state.ready = false;
  setBusy(true);
  setStatus(label);
  window.goDoAction(action, input).then((code) => {
    if (code) {
      setBusy(false);
      sayRefused(code);
    }
    // "" means it started; the result arrives via __ipcEvent(action, ...).
  });
}

// Every ACTIONS.* entry takes the `saved` pendingAction it was (re)started from: undefined on the button press, or what
// trustCar resumes. Resuming sends saved.input as it was, not the form's current state, with the car's fingerprint.
function resumedInput(saved) {
  return saved ? { ...saved.input, Fingerprint: state.fingerprint } : buildInput();
}
function wireCoreActions() {
  ACTIONS.inspect = (saved) => {
    const input = resumedInput(saved);
    state.pendingAction = { kind: "inspect", input };
    runAction("inspect", t("statusChecking"), input);
  };
  ACTIONS.install = (saved) => {
    const input = resumedInput(saved);
    state.pendingAction = { kind: "install", input };
    runAction("install", t("statusInstalling"), input);
  };
  ACTIONS.recover = (saved) => {
    const input = resumedInput(saved);
    state.pendingAction = { kind: "recover", input };
    runAction("recover", t("statusInstalling"), input);
  };
  ACTIONS.unlockempty = (saved) => {
    const input = resumedInput(saved);
    state.pendingAction = { kind: "unlockempty", input };
    runAction("unlockempty", t("unlockEmptyBtn"), input);
  };
  el("action-unlock-empty").onclick = () => ACTIONS.unlockempty();
  el("action-inspect").onclick = () => ACTIONS.inspect();
  el("action-install").onclick = () => ACTIONS.install();
  el("action-recover").onclick = () => ACTIONS.recover();
}

function onDiagnosticsResult(result) {
  const lines = [];
  if (result.Error) lines.push(result.Error);
  if (result.Text) lines.push(result.Text);
  setStatus(lines.join("\n"));
}

// First answer from a car: its key is trusted without asking and the same action goes on with it. If the key changes
// later in the same session, Go still stops: that is another car, or something in between.
function trustCar(result) {
  const action = state.pendingAction;
  if (!result.Fingerprint || state.fingerprint || !action || !ACTIONS[action.kind]) return false;
  state.fingerprint = result.Fingerprint;
  ACTIONS[action.kind](action);
  return true;
}

// ---------------- plain messages ----------------

// Why the car can't be used, by the code Go sends (result.Problem, with result.Vars for the blanks).
// Texts: p_<code> (title), _why (the real reason), _1.._n (what to do), _car (what state the car is in).
const PROBLEMS = {
  nolink: {tips: 3, car: false, go: "find", how: "plug", diag: false},
  noreply: {tips: 3, car: false, go: "find", how: "plug", diag: false},
  locked: {tips: 4, car: true, go: "find", how: "unlock", diag: false},
  slow: {tips: 3, car: true, go: "find", how: "", diag: true},
  password: {tips: 2, car: true, go: "find", how: "unlock", diag: true},
  keychanged: {tips: 2, car: true, go: "", how: "", diag: false},
  wrongpart: {tips: 2, car: true, go: "find", how: "unlock", diag: true},
  noversion: {tips: 2, car: true, go: "find", how: "", diag: true},
  unsupported: {tips: 2, car: true, go: "", how: "", diag: true},
  otherfiles: {tips: 2, car: true, go: "", how: "", diag: true},
  notidrive: {tips: 2, car: true, go: "find", how: "", diag: true},
  readfail: {tips: 3, car: true, go: "find", how: "", diag: true},
  screen: {tips: 2, car: true, go: "", how: "", diag: true},
  wrongscreen: {tips: 2, car: true, go: "", how: "", diag: true},
  gateway: {tips: 2, car: true, go: "find", how: "", diag: true},
  readonly: {tips: 3, car: true, go: "find", how: "", diag: true},
  dropped: {tips: 3, car: false, go: "again", how: "", diag: true},
  unknown: {tips: 3, car: false, go: "again", how: "", diag: true},
  carbusy: {tips: 2, car: false, go: "", how: "", diag: false},
  badaddress: {tips: 2, car: true, go: "find", how: "", diag: false},
  badversion: {tips: 2, car: true, go: "find", how: "", diag: false},
  wrongversion: {tips: 2, car: true, go: "find", how: "", diag: false},
  badscreen: {tips: 2, car: true, go: "", how: "", diag: false},
  nopassword: {tips: 2, car: true, go: "", how: "unlock", diag: false},
};

const findAgain = () => el("action-find").click();

function tryAgain() {
  const action = state.pendingAction;
  if (!action || action.kind === "inspect") findAgain();
  else ACTIONS[action.kind]();
}

const PROBLEM_BUTTONS = { find: ["tryAgain", findAgain], again: ["tryAgain", tryAgain] };

// A code this page doesn't know still shows the installer's own words as the reason.
function tellProblem(code, vars, raw) {
  if (!PROBLEMS[code]) code = "unknown";
  const p = PROBLEMS[code], v = { raw, ...vars };
  const [go, ongo] = PROBLEM_BUTTONS[p.go] || ["okBtn", null];
  tell("p_" + code, { raw, go, ongo, how: p.how, diag: p.diag, title: t("p_" + code, v), text: t("p_" + code + "_why", v),
    list: Array.from({ length: p.tips }, (_, i) => t(`p_${code}_${i + 1}`, v)), car: p.car ? t(`p_${code}_car`, v) : "" });
}

// A box that says what happened and what to try. raw: the installer's own words, folded away.
function tell(key, { raw = "", go = "okBtn", ongo = null, how = "", close = "closeBtn", choices = [], diag = false,
  title = t(key + "Title"), text = t(key + "Text"), list = [], car = "" } = {}) {
  el("tell-title").textContent = title;
  el("tell-text").textContent = text;
  el("tell-do").hidden = !list.length;
  el("tell-car").textContent = car && t("tellCar") + " " + car;
  el("tell-tips").replaceChildren(...list.map((tip) => {
    const li = document.createElement("li");
    li.textContent = tip;
    return li;
  }));
  const shut = () => (el("tell-sheet").hidden = true);
  el("tell-choices").replaceChildren(...choices.map(([label, run]) => {
    const b = document.createElement("button");
    b.className = "btn btn-big";
    b.textContent = label;
    b.onclick = () => { shut(); run(); };
    return b;
  }));
  el("tell-more").hidden = !raw;
  el("tell-more").open = false;
  el("tell-raw").textContent = raw;
  el("tell-go").hidden = !go;
  if (go) el("tell-go").textContent = t(go);
  el("tell-go").onclick = () => { shut(); if (ongo) ongo(); };
  el("tell-diag").hidden = !diag;
  el("tell-diag").onclick = () => { shut(); el("diag-sheet").hidden = false; };
  el("tell-how").hidden = !how;
  el("tell-how").onclick = () => { shut(); openHow(how); };
  el("tell-close").hidden = !ongo && !!go;
  el("tell-close").textContent = t(close);
  el("tell-close").onclick = shut;
  el("tell-sheet").hidden = false;
}

function openHow(page) {
  document.querySelectorAll("[data-how-page]").forEach((p) => (p.hidden = p.dataset.howPage !== page));
  el("how-title").textContent = t(page + "Title");
  el("how-next").textContent = t(page === "plug" ? "howNext" : "findCar");
  el("how-next").onclick = () => {
    if (page === "plug") return openHow("unlock");
    el("how-sheet").hidden = true;
    el("action-find").click();
  };
  el("how-sheet").hidden = false;
  document.querySelector(".how-scroll").scrollTop = 0;
}

function pickPlug(kind) {
  document.querySelectorAll("[data-plug]").forEach((p) => (p.hidden = p.dataset.plug !== kind));
  document.querySelectorAll("[data-plug-pick]").forEach((b) => b.setAttribute("aria-pressed", b.dataset.plugPick === kind));
}

function confirmModal(titleKey, bodyKey, vars, onConfirm) {
  el("modal-title").textContent = t(titleKey);
  el("modal-body").textContent = t(bodyKey, vars);
  el("modal-backdrop").hidden = false;
  const close = () => (el("modal-backdrop").hidden = true);
  el("modal-cancel").onclick = close;
  el("modal-confirm").onclick = () => {
    close();
    onConfirm();
  };
}

function wireUninstallAndBackups() {
  ACTIONS.uninstall = (saved) => {
    const input = resumedInput(saved);
    state.pendingAction = { kind: "uninstall", input };
    runAction("uninstall", t("statusRemovingAll"), input);
  };
  ACTIONS.deletebackups = (saved) => {
    const input = resumedInput(saved);
    state.pendingAction = { kind: "deletebackups", input };
    runAction("deletebackups", t("statusDeletingBackups"), input);
  };
  el("action-uninstall-all").onclick = () => {
    confirmModal("uninstallAllTitle", "uninstallAllBody", null, () => ACTIONS.uninstall());
  };
  el("action-delete-backups").onclick = () => {
    confirmModal("deleteBackupsTitle", "deleteBackupsBody", null, () => ACTIONS.deletebackups());
  };
}

function wireDiagnostics() {
  ACTIONS.diagnostics = (saved) => {
    const input = resumedInput(saved);
    let sections, crashDump, libraries;
    if (saved) {
      ({ sections, crashDump, libraries } = saved);
    } else {
      sections = {};
      document.querySelectorAll("#diag-sections input[type=checkbox]").forEach((cb) => {
        sections[cb.dataset.diag] = cb.checked;
      });
      crashDump = el("field-dump").checked;
      libraries = false; // the games installer does not copy the car's libraries
    }
    state.pendingAction = { kind: "diagnostics", input, sections, crashDump, libraries };
    setBusy(true);
    setStatus(t("statusPullingDiagnostics"));
    window.goPullDiagnostics(input, sections, crashDump, libraries).then((code) => {
      if (code) {
        setBusy(false);
        sayRefused(code);
      }
    });
  };
  const close = () => (el("diag-sheet").hidden = true);
  el("action-open-diag").onclick = () => (el("diag-sheet").hidden = false);
  el("action-diag-close").onclick = close;
  el("action-diagnostics").onclick = () => {
    close(); // progress and the report show in the status box
    ACTIONS.diagnostics();
  };
}

// ---------------- Your games ----------------

function checkedOwn(listId) {
  return Array.from(document.querySelectorAll("#" + listId + " input[type=checkbox]:checked")).map((i) => i.dataset.key);
}

function ownRow(key, checked, enabled, title, lines, bad) {
  const row = document.createElement("label");
  row.className = "own-row" + (bad ? " own-bad" : "");
  const box = document.createElement("input");
  box.type = "checkbox";
  box.dataset.key = key;
  box.checked = checked;
  box.disabled = !enabled;
  box.onchange = updateButtonStates;
  const text = document.createElement("span");
  const head = document.createElement("div");
  head.textContent = title;
  text.appendChild(head);
  for (const [cls, line] of lines) {
    if (!line) continue;
    const d = document.createElement("div");
    d.className = cls;
    d.textContent = line;
    text.appendChild(d);
  }
  row.append(box, text);
  return row;
}

function sizeText(n) {
  if (n >= 1 << 20) return (n / (1 << 20)).toFixed(1) + " MB";
  return Math.max(1, Math.round(n / 1024)) + " KB";
}

function renderChecked(result) {
  const list = el("yours-checked");
  list.innerHTML = "";
  const games = result.Games || [];
  for (const g of games) {
    if (g.Problem) {
      list.appendChild(ownRow(g.Key, false, false, g.File.split(/[\\/]/).pop(), [["own-problem", g.Problem]], true));
    } else {
      list.appendChild(ownRow(g.Key, true, true, g.Title + "  →  " + (g.App || g.Game),
        [["own-file", g.File + " (" + sizeText(g.Size) + ")"], ["own-note", g.Note]], false));
    }
  }
  el("yours-skipped").hidden = !result.Skipped;
  el("yours-skipped").textContent = t("yoursSkipped", { count: result.Skipped || 0 });
  el("yours-checked-group").hidden = games.length === 0;
  const ok = games.filter((g) => !g.Problem).length;
  setStatus(t("yoursCheckedStatus", { ok: ok, bad: games.length - ok }));
  updateButtonStates();
}

function renderCarGames(paths) {
  const list = el("car-games");
  list.innerHTML = "";
  if (paths.length === 0) {
    const p = document.createElement("div");
    p.className = "hint";
    p.textContent = t("carGamesEmpty");
    list.appendChild(p);
  }
  for (const p of paths) {
    const parts = p.split("/");
    list.appendChild(ownRow(p, false, true, parts[parts.length - 1], [["own-file", parts.slice(0, -1).join(" / ")]], false));
  }
  updateButtonStates();
}

function wireYours() {
  const choose = (kind) => {
    if (state.busy) return;
    setStatus(t("statusChoosing"));
    window.goChooseGames(kind).then((result) => {
      if (result.Canceled) {
        setStatus("");
        return;
      }
      renderChecked(result);
    });
  };
  el("action-choose-files").onclick = () => choose("files");
  el("action-choose-folder").onclick = () => choose("folder");
  ACTIONS.addgames = (saved) => {
    const input = saved ? resumedInput(saved) : { ...buildInput(), OwnGames: checkedOwn("yours-checked") };
    if (!input.OwnGames || input.OwnGames.length === 0) return;
    state.pendingAction = { kind: "addgames", input };
    runAction("addgames", t("statusAddingGames"), input);
  };
  ACTIONS.listgames = (saved) => {
    const input = resumedInput(saved);
    state.pendingAction = { kind: "listgames", input };
    runAction("listgames", t("statusListingGames"), input);
  };
  ACTIONS.removegames = (saved) => {
    const input = saved ? resumedInput(saved) : { ...buildInput(), RemoveGames: checkedOwn("car-games") };
    if (!input.RemoveGames || input.RemoveGames.length === 0) return;
    state.pendingAction = { kind: "removegames", input };
    runAction("removegames", t("statusRemovingGames"), input);
  };
  ACTIONS.deletestates = (saved) => {
    const input = resumedInput(saved);
    state.pendingAction = { kind: "deletestates", input };
    runAction("deletestates", t("statusDeletingStates"), input);
  };
  el("action-delete-states").onclick = () => {
    confirmModal("deleteStatesTitle", "deleteStatesBody", null, () => ACTIONS.deletestates());
  };
  el("action-add-games").onclick = () => ACTIONS.addgames();
  el("action-list-games").onclick = () => ACTIONS.listgames();
  el("action-remove-games").onclick = () => {
    const n = checkedOwn("car-games").length;
    if (n === 0) return;
    confirmModal("removeGamesTitle", "removeGamesBody", { count: n }, () => ACTIONS.removegames());
  };
}

// ---------------- events pushed from Go ----------------

window.__ipcEvent = function (kind, payload) {
  switch (kind) {
    case "findcar":
      onFindCarResult(payload);
      break;
    case "progress":
      setStatus(payload.Text);
      break;
    case "diagnostics":
      setBusy(false);
      if (trustCar(payload)) break;
      onDiagnosticsResult(payload);
      if (payload.Problem) tellProblem(payload.Problem, payload.Vars, payload.Error);
      break;
    case "inspect":
    case "install":
    case "recover":
    case "unlockempty":
    case "uninstall":
    case "deletebackups":
    case "addgames":
    case "listgames":
    case "removegames":
    case "deletestates":
      setBusy(false);
      if (trustCar(payload)) break;
      applyInspection(payload);
      if (kind === "inspect" && payload.Ready) goStep(2);
      if (payload.Problem) tellProblem(payload.Problem, payload.Vars, payload.Result);
      break;
    default:
      break;
  }
};

// ---------------- boot ----------------

// A file dropped on the window used to be opened by the browser inside it, replacing the installer page
// with it. Drops are caught here and pointed at Choose files.
function wireDropGuard() {
  const stop = (e) => {
    e.preventDefault();
    e.stopPropagation();
  };
  window.addEventListener("dragover", (e) => {
    stop(e);
    if (e.dataTransfer) e.dataTransfer.dropEffect = "none";
  }, true);
  window.addEventListener("drop", (e) => {
    stop(e);
    if (!state.busy) setStatus(t("dropNotSupported"));
  }, true);
}

// The terms come before anything else, once per installer version, then What's new. Not agreeing closes the installer.
function wireTerms(agreed) {
  const main = el("main");
  const done = () => {
    el("risk-box").hidden = true;
    main.inert = false; // the box only covers the page: without inert, Tab still reaches what is behind it
    document.body.classList.remove("unagreed");
  };
  if (agreed) return done();
  el("risk-box").hidden = false;
  el("action-risk-disagree").onclick = () => window.goQuit();
  el("action-risk-agree").onclick = async () => {
    await window.goAgree().catch(() => {}); // not remembered: asked again next time
    done();
    const resp = await fetch("whatsnew.txt");
    const lines = resp.ok ? (await resp.text()).split("\n").filter((l) => l.trim()) : [];
    if (lines.length === 0) return;
    el("news-list").replaceChildren(...lines.map((line) => {
      const li = document.createElement("li");
      li.textContent = line;
      return li;
    }));
    main.inert = true;
    el("news-box").hidden = false;
  };
  el("action-news-close").onclick = () => {
    el("news-box").hidden = true;
    main.inert = false;
  };
}

async function boot() {
  wireDropGuard();
  wireTopBar();
  wireSteps();
  wireFindCar();
  wireConnectionFields();
  wireCoreActions();
  wireUninstallAndBackups();
  wireDiagnostics();
  wireYours();

  const data = await window.goBootstrap();
  appList = data.Apps || [];
  diagSectionList = data.DiagSections || [];
  await applyLanguage(data.Language || navigator.language || "en");
  applyTheme(data.Theme);
  wireTerms(data.Agreed);

  el("field-head").value = data.Head || ""; // the usual address and password when nothing is remembered
  el("field-password").value = data.Password || "";
  if (data.Remembered) {
    el("field-gateway").value = data.Gateway || "";
    el("field-version").value = data.Version || "";
    el("field-remember").checked = true;
    const res = data.Display || "";
    const radio = document.querySelector(`input[name="res"][value="${res}"]`);
    if (radio) radio.checked = true;
    el("custom-size").hidden = res !== "custom";
    if (res === "custom") {
      el("field-width").value = data.Width || "";
      el("field-height").value = data.Height || "";
    }
  }
  setStatus("");
  updateButtonStates();
}

boot();
