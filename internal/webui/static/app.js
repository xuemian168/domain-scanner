"use strict";

(() => {
  // ---------- i18n ----------
  const I18N = {
    zh: {
      github: "GitHub", configTitle: "扫描设置", modeLabel: "生成方式", modePattern: "字符组合", modeDict: "字典文件",
      suffixLabel: "域名后缀", charsetLabel: "字符集", charsetLetters: "字母 a-z", charsetDigits: "数字 0-9",
      charsetMixed: "字母+数字", lengthLabel: "长度（不含后缀）", dictLabel: "字典文件（每行一个词）",
      dictHint: "点击选择或拖入 .txt 文件", dictLoaded: "已载入 {n} 个词 · {name}",
      regexLabel: "正则过滤", optional: "（可选，只匹配后缀前的部分）", advanced: "高级设置",
      workersLabel: "并发数", workersHint: "并发越高越快，但更容易被注册局限流。",
      delayLabel: "每次查询后的等待（毫秒）", showRegistered: "同时记录已注册的域名",
      expiringLabel: "列出 N 天内到期的已注册域名（0 = 关闭）",
      expiringHint: "已进入删除流程的域名也会列出。依赖注册局的 RDAP 数据：.de、.ch、.li 不公开到期日。",
      tabExpiring: "快到期", emptyExpiringOff: "在「高级设置」里填写天数后，这里会列出快到期或正在删除的域名。",
      stage_auto_renew_period: "已过期·宽限期", stage_redemption_period: "赎回期", stage_pending_delete: "待删除",
      estCandidates: "候选数量", estTime: "预计耗时",
      estWarn: "规模较大，扫描可能持续很久。建议缩短长度或加上正则过滤。",
      cmdLabel: "等价命令行", copy: "复制", start: "开始扫描", stop: "停止扫描", stopping: "正在停止…",
      resultsTitle: "扫描结果", statProgress: "进度", statChecked: "已检查", statFound: "可注册",
      statQps: "速度", statEta: "剩余时间", statWorkers: "工作中",
      tabAvailable: "可注册", tabRegistered: "已注册", filter: "筛选", copyAll: "复制全部", export: "导出 txt",
      emptyIdle: "在左侧设置好参数，点击「开始扫描」。找到的可注册域名会实时出现在这里。",
      emptyRunning: "正在扫描，暂未发现可注册域名…", emptyNone: "没有结果。",
      emptyRegisteredOff: "开启「高级设置 → 同时记录已注册的域名」后，这里会列出已注册域名及检测依据。",
      state_idle: "空闲", state_running: "扫描中", state_stopping: "正在停止", state_done: "已完成",
      state_stopped: "已停止", state_failed: "失败",
      copied: "已复制", copiedN: "已复制 {n} 个域名", matchExact: "正则匹配 {n} 个：", matchPartial: "示例：",
      noMatch: "正则没有匹配任何候选", atLeast: "≥ ", perSec: "/秒",
      tokenMissing: "缺少访问令牌，请使用终端里打印的完整链接打开本页面。",
      disconnected: "与扫描程序的连接已断开，请确认终端中的 domain-scanner 仍在运行。",
      done: "扫描完成，共找到 {n} 个可注册域名", confirmLarge: "候选数量超过 {n}，可能需要很长时间。确定开始吗？",
      regexPresets: [["以 ab 开头", "^ab"], ["以 z 结尾", "z$"], ["全部相同 (aaa)", "^(.)\\1+$"], ["不含数字", "^[a-z]+$"]],
    },
    en: {
      github: "GitHub", configTitle: "Scan settings", modeLabel: "Generate from", modePattern: "Characters", modeDict: "Dictionary",
      suffixLabel: "Domain suffix", charsetLabel: "Character set", charsetLetters: "Letters a-z", charsetDigits: "Digits 0-9",
      charsetMixed: "Letters + digits", lengthLabel: "Length (without suffix)", dictLabel: "Dictionary file (one word per line)",
      dictHint: "Click to choose or drop a .txt file", dictLoaded: "{n} words loaded · {name}",
      regexLabel: "Regex filter", optional: "(optional, matches the part before the suffix)", advanced: "Advanced",
      workersLabel: "Workers", workersHint: "More workers are faster but more likely to be rate-limited by registries.",
      delayLabel: "Wait after each query (ms)", showRegistered: "Also keep registered domains",
      expiringLabel: "List registered domains expiring within (days, 0 = off)",
      expiringHint: "Domains already being deleted are listed too. Needs the registry's RDAP data: .de, .ch and .li publish no expiry date.",
      tabExpiring: "Expiring", emptyExpiringOff: "Set a number of days under “Advanced” to list domains that expire soon or are being deleted.",
      stage_auto_renew_period: "Expired · grace", stage_redemption_period: "Redemption", stage_pending_delete: "Pending delete",
      estCandidates: "Candidates", estTime: "Estimated time",
      estWarn: "This is a large scan and may take a very long time. Try a shorter length or a regex filter.",
      cmdLabel: "Equivalent command", copy: "Copy", start: "Start scan", stop: "Stop scan", stopping: "Stopping…",
      resultsTitle: "Results", statProgress: "Progress", statChecked: "Checked", statFound: "Available",
      statQps: "Speed", statEta: "Remaining", statWorkers: "Busy",
      tabAvailable: "Available", tabRegistered: "Registered", filter: "Filter", copyAll: "Copy all", export: "Export txt",
      emptyIdle: "Choose your settings on the left and press “Start scan”. Available domains will appear here as they are found.",
      emptyRunning: "Scanning — no available domains yet…", emptyNone: "No results.",
      emptyRegisteredOff: "Enable “Advanced → Also keep registered domains” to list registered domains and their evidence here.",
      state_idle: "Idle", state_running: "Scanning", state_stopping: "Stopping", state_done: "Done",
      state_stopped: "Stopped", state_failed: "Failed",
      copied: "Copied", copiedN: "Copied {n} domains", matchExact: "{n} match the regex:", matchPartial: "Examples:",
      noMatch: "The regex matches no candidates", atLeast: "≥ ", perSec: "/s",
      tokenMissing: "Access token missing. Open this page with the full link printed in the terminal.",
      disconnected: "Lost connection to the scanner. Make sure domain-scanner is still running in your terminal.",
      done: "Scan finished — {n} available domains found", confirmLarge: "More than {n} candidates — this may take a long time. Start anyway?",
      regexPresets: [["starts with ab", "^ab"], ["ends with z", "z$"], ["all same (aaa)", "^(.)\\1+$"], ["no digits", "^[a-z]+$"]],
    },
  };
  const SUFFIXES = [".com", ".net", ".org", ".io", ".ai", ".me", ".li", ".cx", ".cz", ".de"];
  const STORE_KEY = "domain-scanner:config";
  const LARGE = 1_000_000;

  // 默认英文；用户切换后记住选择
  let lang = localStorage.getItem("domain-scanner:lang") === "zh" ? "zh" : "en";
  const t = (key, vars = {}) => String(I18N[lang][key] ?? key).replace(/\{(\w+)\}/g, (_, k) => vars[k]);

  // ---------- DOM ----------
  const $ = (id) => document.getElementById(id);
  const form = $("form");
  const el = {
    suffix: $("suffix"), length: $("length"), regex: $("regex"), workers: $("workers"),
    workersOut: $("workers-out"), delay: $("delay"), showRegistered: $("show-registered"),
    expiringDays: $("expiring-days"),
    dictFile: $("dict-file"), dictStatus: $("dict-status"), dropzone: $("dropzone"),
    estTotal: $("est-total"), estTime: $("est-time"), estPreview: $("est-preview"),
    estWarn: $("est-warn"), estError: $("est-error"), command: $("command"), start: $("start"),
    badge: $("state-badge"), bar: $("progress-bar"), list: $("list"), empty: $("empty"),
    filter: $("filter"), banner: $("banner"), toast: $("toast"), runningCmd: $("running-cmd"),
  };

  const token = new URLSearchParams(location.hash.slice(1)).get("t") || "";
  const state = {
    dict: null, // { name, text, count }
    tab: "available",
    available: [],
    registered: [],
    expiring: [],
    job: { state: "idle", showRegistered: false, expiringDays: 0 },
    lastEstimate: null,
  };

  // ---------- helpers ----------
  const fmtInt = (n) => Number(n || 0).toLocaleString(lang === "zh" ? "zh-CN" : "en-US");
  function fmtDuration(sec) {
    if (!sec || sec <= 0) return "–";
    const units = lang === "zh" ? ["天", "小时", "分", "秒", "年"] : ["d", "h", "m", "s", "y"];
    if (sec < 1) return "< 1" + units[3];
    if (sec >= 365 * 86400) return `${fmtInt(Math.round(sec / (365 * 86400)))}${units[4]}`;
    const d = Math.floor(sec / 86400), h = Math.floor((sec % 86400) / 3600);
    const m = Math.floor((sec % 3600) / 60), s = Math.floor(sec % 60);
    if (d > 0) return `${d}${units[0]} ${h}${units[1]}`;
    if (h > 0) return `${h}${units[1]} ${m}${units[2]}`;
    if (m > 0) return `${m}${units[2]} ${s}${units[3]}`;
    return `${s}${units[3]}`;
  }
  let toastTimer;
  function toast(msg) {
    el.toast.textContent = msg;
    el.toast.classList.remove("hidden");
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => el.toast.classList.add("hidden"), 1800);
  }
  function banner(msg) {
    el.banner.textContent = msg || "";
    el.banner.classList.toggle("hidden", !msg);
  }
  async function copy(text, msg) {
    try {
      await navigator.clipboard.writeText(text);
    } catch {
      const ta = document.createElement("textarea");
      ta.value = text;
      document.body.appendChild(ta);
      ta.select();
      document.execCommand("copy");
      ta.remove();
    }
    toast(msg || t("copied"));
  }
  async function api(path, body) {
    const res = await fetch(path, {
      method: body === undefined ? "GET" : "POST",
      headers: { "X-Token": token, "Content-Type": "application/json" },
      body: body === undefined ? undefined : JSON.stringify(body),
    });
    if (res.status === 204) return null;
    const data = await res.json().catch(() => ({}));
    if (!res.ok) throw new Error(data.error || res.statusText);
    return data;
  }

  // ---------- form state ----------
  const mode = () => form.elements.mode.value;
  function readConfig() {
    return {
      length: Number(el.length.value),
      suffix: el.suffix.value,
      pattern: form.elements.pattern.value,
      regex: el.regex.value,
      dictName: mode() === "dict" ? (state.dict?.name || "") : "",
      workers: Number(el.workers.value),
      delayMs: Number(el.delay.value),
      showRegistered: el.showRegistered.checked,
      expiringDays: Number(el.expiringDays.value) || 0,
    };
  }
  function requestBody() {
    const config = readConfig();
    return { config, dict: mode() === "dict" ? (state.dict?.text || "") : "" };
  }
  function applyConfig(c, isDict) {
    el.suffix.value = c.suffix;
    el.length.value = c.length;
    el.regex.value = c.regex || "";
    el.workers.value = c.workers;
    el.delay.value = c.delayMs;
    el.showRegistered.checked = !!c.showRegistered;
    el.expiringDays.value = c.expiringDays || 0;
    form.elements.pattern.value = c.pattern;
    form.elements.mode.value = isDict ? "dict" : "pattern";
  }
  function saveConfig() {
    const c = readConfig();
    delete c.dictName;
    localStorage.setItem(STORE_KEY, JSON.stringify({ ...c, mode: mode() }));
  }

  function syncFormUI() {
    const dict = mode() === "dict";
    document.querySelector(".mode-pattern").classList.toggle("hidden", dict);
    document.querySelector(".mode-dict").classList.toggle("hidden", !dict);
    el.workersOut.textContent = el.workers.value;
    const suffix = el.suffix.value.trim().toLowerCase().replace(/^(?!\.)/, ".");
    document.querySelectorAll("#suffix-chips .chip").forEach((c) => c.classList.toggle("active", c.dataset.value === suffix));
    if (state.dict) {
      el.dictStatus.textContent = t("dictLoaded", { n: fmtInt(state.dict.count), name: state.dict.name });
      el.dropzone.classList.add("loaded");
    } else {
      el.dictStatus.textContent = t("dictHint");
      el.dropzone.classList.remove("loaded");
    }
  }

  // ---------- estimate (debounced) ----------
  let estTimer, estSeq = 0;
  function scheduleEstimate() {
    syncFormUI();
    saveConfig();
    clearTimeout(estTimer);
    estTimer = setTimeout(runEstimate, 250);
  }
  async function runEstimate() {
    const seq = ++estSeq;
    if (mode() === "dict" && !state.dict) {
      showEstimateError("");
      el.estTotal.textContent = el.estTime.textContent = "–";
      el.estPreview.textContent = "";
      el.command.textContent = "domain-scanner -dict words.txt -s " + (el.suffix.value || ".com");
      state.lastEstimate = null;
      updateStartButton();
      return;
    }
    try {
      const est = await api("/api/estimate", requestBody());
      if (seq !== estSeq) return;
      state.lastEstimate = est;
      showEstimateError("");
      const hasRegex = !!el.regex.value.trim();
      const total = hasRegex && est.exhausted ? est.matched : est.total;
      el.estTotal.textContent = (hasRegex && !est.exhausted ? "≤ " : "") + fmtInt(total);
      const secs = hasRegex && est.exhausted && est.total
        ? est.durationSeconds * (est.matched / est.total) : est.durationSeconds;
      el.estTime.textContent = secs >= 1 ? t("atLeast") + fmtDuration(secs) : fmtDuration(secs || 0.1);
      el.command.textContent = est.command;
      el.estWarn.classList.toggle("hidden", !(est.largeScan && !(est.exhausted && est.matched <= LARGE)));
      renderPreview(est);
    } catch (err) {
      if (seq !== estSeq) return;
      state.lastEstimate = null;
      showEstimateError(err.message);
    }
    updateStartButton();
  }
  function renderPreview(est) {
    if (!el.regex.value.trim()) { el.estPreview.textContent = ""; return; }
    if (!est.samples || est.samples.length === 0) {
      el.estPreview.textContent = est.exhausted ? t("noMatch") : "";
      return;
    }
    const head = est.exhausted ? t("matchExact", { n: fmtInt(est.matched) }) : t("matchPartial");
    el.estPreview.textContent = `${head} ${est.samples.join("  ")}${est.matched > est.samples.length ? " …" : ""}`;
  }
  function showEstimateError(msg) {
    el.estError.textContent = msg;
    el.estError.classList.toggle("hidden", !msg);
    if (msg) el.estWarn.classList.add("hidden");
  }

  // ---------- start / stop ----------
  const isActive = () => state.job.state === "running" || state.job.state === "stopping";
  function updateStartButton() {
    const active = isActive();
    el.start.classList.toggle("stop", active);
    el.start.textContent = state.job.state === "stopping" ? t("stopping") : active ? t("stop") : t("start");
    el.start.disabled = state.job.state === "stopping" || (!active && !state.lastEstimate);
    form.querySelectorAll("input, .chip, .stepper button").forEach((x) => { x.disabled = active; });
  }
  form.addEventListener("submit", async (e) => {
    e.preventDefault();
    try {
      if (isActive()) {
        await api("/api/scan/stop", {});
        return;
      }
      const est = state.lastEstimate;
      if (est && est.largeScan && !(est.exhausted && est.matched <= LARGE) && !confirm(t("confirmLarge", { n: fmtInt(LARGE) }))) return;
      await api("/api/scan", requestBody());
    } catch (err) {
      toast(err.message);
    }
  });

  // ---------- results ----------
  function itemNode(item) {
    const li = document.createElement("li");
    const name = document.createElement("span");
    name.className = "domain";
    name.textContent = item.domain;
    li.appendChild(name);
    // expiring items show their deletion stage and expiry date as badges
    const badges = item.signatures ||
      [item.stage && t("stage_" + item.stage.replaceAll(" ", "_")), item.expires].filter(Boolean);
    if (badges.length) {
      const sigs = document.createElement("span");
      sigs.className = "sigs";
      for (const s of badges) {
        const b = document.createElement("span");
        b.className = "sig";
        b.textContent = s;
        sigs.appendChild(b);
      }
      li.appendChild(sigs);
    }
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "ghost small copy";
    btn.textContent = t("copy");
    btn.addEventListener("click", () => copy(item.domain));
    li.appendChild(btn);
    return li;
  }
  const currentItems = () => state[state.tab];

  const matchesFilter = (item) => !el.filter.value || item.domain.includes(el.filter.value.trim().toLowerCase());
  function renderList() {
    const items = currentItems().filter(matchesFilter);
    el.list.replaceChildren(...items.map(itemNode));
    updateEmpty();
  }
  function appendItems(tab, items) {
    if (tab !== state.tab || items.length === 0) return;
    const frag = document.createDocumentFragment();
    for (const item of items.filter(matchesFilter)) {
      const node = itemNode(item);
      node.classList.add("new");
      frag.appendChild(node);
    }
    el.list.appendChild(frag);
    updateEmpty();
  }
  function updateEmpty() {
    const has = el.list.children.length > 0;
    el.empty.classList.toggle("hidden", has);
    if (has) return;
    let key = "emptyIdle";
    if (state.tab === "registered" && state.job.state !== "idle" && !state.job.showRegistered) key = "emptyRegisteredOff";
    else if (state.tab === "expiring" && state.job.state !== "idle" && !state.job.expiringDays) key = "emptyExpiringOff";
    else if (state.job.state === "running") key = "emptyRunning";
    else if (state.job.state !== "idle") key = "emptyNone";
    el.empty.textContent = t(key);
  }
  function renderStats(s) {
    if (!s) {
      ["s-progress", "s-checked", "s-qps", "s-eta", "s-workers"].forEach((id) => { $(id).textContent = "–"; });
      $("s-found").textContent = "0";
      el.bar.style.width = "0";
      return;
    }
    const pct = Math.min(100, s.progress || 0);
    el.bar.style.width = pct.toFixed(1) + "%";
    $("s-progress").textContent = pct.toFixed(1) + "%";
    $("s-checked").textContent = `${fmtInt(s.processed)} / ${fmtInt(s.total)}`;
    $("s-found").textContent = fmtInt(s.available);
    $("s-qps").textContent = s.qps.toFixed(2) + t("perSec");
    $("s-eta").textContent = isActive() ? fmtDuration(s.etaSeconds) : "–";
    $("s-workers").textContent = `${s.activeWorkers} / ${s.totalWorkers}`;
  }
  function renderCounts() {
    $("count-available").textContent = fmtInt(state.available.length);
    $("count-registered").textContent = fmtInt(state.registered.length);
    $("count-expiring").textContent = fmtInt(state.expiring.length);
  }

  function onEvent(ev) {
    const prev = state.job.state;
    if (ev.reset) {
      state.available = [];
      state.registered = [];
      state.expiring = [];
      state.job.showRegistered = !!ev.config?.showRegistered;
      state.job.expiringDays = ev.config?.expiringDays || 0;
      el.runningCmd.textContent = ev.command ? "$ " + ev.command : "";
      el.runningCmd.classList.toggle("hidden", !ev.command);
      el.list.replaceChildren();
    }
    state.job.state = ev.state;
    const avail = (ev.available || []).map((d) => ({ domain: d }));
    state.available.push(...avail);
    state.registered.push(...(ev.registered || []));
    appendItems("available", avail);
    appendItems("registered", ev.registered || []);
    state.expiring.push(...(ev.expiring || []));
    appendItems("expiring", ev.expiring || []);

    el.badge.dataset.state = ev.state;
    el.badge.textContent = t("state_" + ev.state);
    renderStats(ev.stats);
    renderCounts();
    updateStartButton();
    updateEmpty();
    if (ev.state === "failed" && ev.error) toast(ev.error);
    if (prev === "running" && ev.state === "done") toast(t("done", { n: fmtInt(state.available.length) }));
  }

  function connect() {
    const es = new EventSource("/api/scan/events?t=" + encodeURIComponent(token));
    es.onmessage = (m) => { banner(""); onEvent(JSON.parse(m.data)); };
    es.onerror = () => banner(t("disconnected"));
  }

  // ---------- wiring ----------
  function buildChips() {
    $("suffix-chips").replaceChildren(...SUFFIXES.map((s) => {
      const b = document.createElement("button");
      b.type = "button";
      b.className = "chip";
      b.dataset.value = s;
      b.textContent = s;
      b.addEventListener("click", () => { el.suffix.value = s; scheduleEstimate(); });
      return b;
    }));
    $("regex-chips").replaceChildren(...I18N[lang].regexPresets.map(([label, re]) => {
      const b = document.createElement("button");
      b.type = "button";
      b.className = "chip";
      b.title = re;
      b.textContent = label;
      b.addEventListener("click", () => { el.regex.value = re; scheduleEstimate(); });
      return b;
    }));
  }
  function applyLang() {
    document.documentElement.lang = lang === "zh" ? "zh-CN" : "en";
    document.querySelectorAll("[data-i18n]").forEach((n) => { n.textContent = t(n.dataset.i18n); });
    document.querySelectorAll("[data-i18n-placeholder]").forEach((n) => { n.placeholder = t(n.dataset.i18nPlaceholder); });
    $("lang-toggle").textContent = lang === "zh" ? "EN" : "中文";
    buildChips();
    syncFormUI();
    el.badge.textContent = t("state_" + state.job.state);
    updateStartButton();
    renderList();
    runEstimate();
  }

  async function loadDict(file) {
    if (!file) return;
    const text = await file.text();
    const count = text.split(/\r?\n/).filter((w) => w.trim() && !/\s/.test(w.trim())).length;
    state.dict = { name: file.name, text, count };
    scheduleEstimate();
  }

  form.addEventListener("input", scheduleEstimate);
  form.addEventListener("change", scheduleEstimate);
  document.querySelectorAll("[data-step]").forEach((b) => b.addEventListener("click", () => {
    const v = Math.min(63, Math.max(1, Number(el.length.value) + Number(b.dataset.step)));
    el.length.value = v;
    scheduleEstimate();
  }));
  el.dictFile.addEventListener("change", () => loadDict(el.dictFile.files[0]));
  el.dropzone.addEventListener("dragover", (e) => { e.preventDefault(); el.dropzone.classList.add("over"); });
  el.dropzone.addEventListener("dragleave", () => el.dropzone.classList.remove("over"));
  el.dropzone.addEventListener("drop", (e) => {
    e.preventDefault();
    el.dropzone.classList.remove("over");
    loadDict(e.dataTransfer.files[0]);
  });
  $("copy-cmd").addEventListener("click", () => copy(el.command.textContent));
  $("lang-toggle").addEventListener("click", () => {
    lang = lang === "zh" ? "en" : "zh";
    localStorage.setItem("domain-scanner:lang", lang);
    applyLang();
  });
  document.querySelectorAll(".tab").forEach((tab) => tab.addEventListener("click", () => {
    state.tab = tab.dataset.tab;
    document.querySelectorAll(".tab").forEach((x) => {
      x.classList.toggle("active", x === tab);
      x.setAttribute("aria-selected", String(x === tab));
    });
    renderList();
  }));
  el.filter.addEventListener("input", renderList);
  $("copy-all").addEventListener("click", () => {
    const items = currentItems().filter(matchesFilter);
    if (items.length) copy(items.map((i) => i.domain).join("\n"), t("copiedN", { n: fmtInt(items.length) }));
  });
  $("export").addEventListener("click", () => {
    if (state.job.state === "idle") return;
    location.href = `/api/scan/export?type=${state.tab}&t=${encodeURIComponent(token)}`;
  });

  // ---------- boot ----------
  async function boot() {
    if (!token) { banner(t("tokenMissing")); }
    let defaults = { length: 3, suffix: ".li", pattern: "D", regex: "", workers: 10, delayMs: 1000, showRegistered: false, expiringDays: 0 };
    try {
      const meta = await api("/api/meta");
      $("version").textContent = /^v?\d/.test(meta.version) ? "v" + meta.version.replace(/^v/, "") : meta.version;
      el.workers.max = Math.min(meta.maxWorkers, 50);
      el.length.max = meta.maxLength;
      defaults = meta.defaults;
    } catch (err) {
      if (token) banner(err.message);
    }
    let saved = null;
    try { saved = JSON.parse(localStorage.getItem(STORE_KEY)); } catch { /* ignore */ }
    applyConfig({ ...defaults, ...(saved || {}) }, saved?.mode === "dict");
    applyLang();
    if (token) connect();
  }
  boot();
})();
