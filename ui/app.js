export const columns = {
  normal: "Normal",
  steelPath: "Steel Path",
  voidStorms: "Void Storms",
};
const modes = Object.keys(columns);
const tiers = {
  Lith: "#e7a987",
  Meso: "#bdd1e2",
  Neo: "#f3cf83",
  Axi: "#c2affa",
  Omnia: "#7fe6d7",
  Requiem: "#fc999e",
};
const fold = (s) => s.toLowerCase().replaceAll("’", "'").trim();
const selected = (w, row) =>
  modes.some((m) => w[m]?.[row.kind].includes(row.id));

export function buildLists(nodes, pins) {
  const types = new Map();
  const list = Object.entries(nodes).map(([id, node]) => {
    const available = node.railjack ? ["voidStorms"] : ["normal", "steelPath"];
    if (!types.has(node.mission)) types.set(node.mission, new Set());
    for (const m of available) types.get(node.mission).add(m);
    return { ...node, id, kind: "nodes", modes: available };
  });
  const missions = [...types].map(([id, available]) => ({
    id,
    name: id,
    region: "",
    kind: "missions",
    modes: modes.filter((m) => available.has(m)),
  }));
  function order(rows) {
    const priority = [...new Set(modes.flatMap((m) => pins[m][rows[0].kind]))];
    if (rows[0].kind === "missions") priority.push("Defense");
    for (const row of rows) {
      const index = priority.indexOf(row.id);
      row.pinned = index >= 0;
      row.rank = row.pinned ? index : Infinity;
      row.search = fold(row.name + " " + row.region);
    }
    return rows.sort((a, b) =>
      a.rank - b.rank || a.name.localeCompare(b.name, "en") ||
      a.region.localeCompare(b.region, "en")
    );
  }
  return { nodes: order(list), missions: order(missions) };
}
export function selectedRows(rows, term, expanded, watch) {
  const q = fold(term);
  return rows.filter((r) =>
    q ? r.search.includes(q) : expanded || r.pinned || selected(watch, r)
  );
}
export function clock(n) {
  if (n <= 0) return "";
  const pad = (n) => String(n).padStart(2, "0");
  return (n >= 3600 ? Math.floor(n / 3600) + ":" : "") +
    pad(Math.floor(n / 60) % 60) + ":" + pad(n % 60);
}
export const shouldTick = (visible, paused) => visible && !paused;
export function emptyText(v) {
  if (v.paused) return "Tracking paused";
  if (v.loading) return "Checking…";
  if (v.feedError) return "Data unavailable";
  return "No active matches";
}
export function controller(save) {
  let chain = Promise.resolve();
  return {
    view: null,
    watch: null,
    accept(v) {
      if (this.view && v.revision <= this.view.revision) return false;
      this.view = v;
      this.watch ??= structuredClone(v.watch);
      return true;
    },
    edit(mode, kind, id, on) {
      const values = new Set(this.watch[mode][kind]);
      if (on) values.add(id);
      else values.delete(id);
      this.watch[mode][kind] = [...values];
      const copy = structuredClone(this.watch);
      const write = chain.then(() => save(copy));
      chain = write.catch(() => {});
      return write;
    },
  };
}
const el = (id) => document.getElementById(id);
function element(tag, cls = "", value = "") {
  const e = document.createElement(tag);
  e.className = cls;
  e.textContent = value;
  return e;
}
function row(e) {
  const block = element("div", "entry"),
    detail = element("div", "detail"),
    name = element("div", "name", e.node);
  if (e.region) name.append(element("span", "", "(" + e.region + ")"));
  const line = element("p");
  block.style.setProperty("--tier", tiers[e.tier] || "#c3cedc");
  line.append(element("span", "", e.tier), element("i", "", "·"), e.mission);
  detail.append(name, line);
  const timer = element("time", "clock");
  timer.dataset.end = Date.parse(e.end);
  timer.title = "Time remaining";
  block.append(detail, timer);
  return block;
}

async function start() {
  const api = window.go.desktop.Bridge;
  const bus = window.runtime;
  const state = controller((w) => api.SetWatch(w));
  let lists, interval, hidden = false, saveError = "";
  const expanded = { nodes: false, missions: false };
  function warnings() {
    const v = state.view, messages = [];
    if (v.feedError) {
      const last = Date.parse(v.lastSuccess);
      messages.push(
        "Refresh failed" + (last > 0
          ? " · Last updated " + new Date(last).toLocaleTimeString()
          : "") +
          " · " + v.feedError,
      );
    }
    if (v.settingsError || saveError) {
      messages.push(
        "Watchlist changes are in memory only. " +
          (v.settingsError || saveError),
      );
    }
    if (v.notificationError) {
      messages.push("Windows notification failed. " + v.notificationError);
    }
    el("warning").textContent = messages.join("\n");
    el("warning").hidden = !messages.length;
  }
  function tick() {
    const now = Date.now();
    for (const timer of el("active").querySelectorAll("time")) {
      const left = Math.ceil((Number(timer.dataset.end) - now) / 1000);
      if (left <= 0) {
        renderActive();
        return;
      }
      timer.textContent = clock(left);
      timer.classList.toggle("urgent", left < 600);
    }
  }
  function renderActive() {
    clearInterval(interval);
    const v = state.view;
    if (!v) return;
    const now = Date.now();
    const items = v.active.filter((e) => Date.parse(e.end) > now);
    el("total").textContent = v.loading ? "" : items.length;
    warnings();
    if (el("active").hidden || hidden || document.hidden) return;
    el("active").replaceChildren(...modes.map((mode) => {
      const panel = element("div", "panel " + mode);
      panel.append(element("h2", "", columns[mode]));
      const events = items.filter((e) => e.mode === mode);
      if (!events.length) panel.append(element("div", "empty", emptyText(v)));
      for (const e of events) panel.append(row(e));
      return panel;
    }));
    if (items.length) {
      tick();
      if (shouldTick(true, v.paused)) interval = setInterval(tick, 1000);
    }
  }
  function option(item, mode) {
    if (!item.modes.includes(mode)) return element("span", "option na", "—");
    const label = element("label", "option " + mode);
    const input = element("input");
    input.type = "checkbox";
    input.checked = state.watch[mode][item.kind].includes(item.id);
    input.setAttribute(
      "aria-label",
      [item.name, item.region, columns[mode]].filter(Boolean).join(", "),
    );
    input.onchange = async () => {
      try {
        await state.edit(mode, item.kind, item.id, input.checked);
        saveError = "";
      } catch (err) {
        saveError = String(err);
      }
      warnings();
    };
    label.append(input);
    return label;
  }
  function table(kind) {
    const root = el(kind === "nodes" ? "nodes" : "types");
    const query = el("query").value;
    const h = element("h2", "", kind === "nodes" ? "Nodes" : "Mission types");
    if (!query.trim()) {
      const button = element(
        "button",
        "",
        expanded[kind] ? "Show fewer" : "Show more",
      );
      button.setAttribute("aria-expanded", String(expanded[kind]));
      button.onclick = () => {
        expanded[kind] = !expanded[kind];
        table(kind);
        root.querySelector("button").focus();
      };
      h.append(button);
    }
    const titles = element(
      "div",
      "rule titles",
      kind === "nodes" ? "Node" : "Mission type",
    );
    titles.append(...modes.map((m) => element("span", m, columns[m])));
    const rows = selectedRows(lists[kind], query, expanded[kind], state.watch);
    const items = rows.map((item) => {
      const rule = element("div", "rule"), name = element("div", "", item.name);
      if (item.region) name.append(element("small", "", item.region));
      rule.append(name, ...modes.map((m) => option(item, m)));
      return rule;
    });
    root.replaceChildren(h, titles, ...items);
    if (!rows.length) root.append(element("div", "empty", "No results"));
    root.scrollTop = 0;
  }
  function filters() {
    table("missions");
    table("nodes");
  }
  function navigate(settings) {
    el("active").hidden = settings;
    el("filters").hidden = !settings;
    el("showActive").setAttribute("aria-pressed", String(!settings));
    el("showFilters").setAttribute("aria-pressed", String(settings));
    if (settings && lists) filters();
    renderActive();
  }
  bus.EventsOn("view", (v) => {
    if (state.accept(v) && lists) renderActive();
  });
  bus.EventsOn("open-active", () => {
    hidden = false;
    navigate(false);
  });
  bus.EventsOn("hide-window", () => {
    hidden = true;
    clearInterval(interval);
  });
  const model = await api.Initial();
  lists = buildLists(model.nodes, model.pins);
  hidden = model.hidden;
  state.accept(model.view);
  el("showActive").onclick = () => navigate(false);
  el("showFilters").onclick = () => navigate(true);
  el("query").oninput = filters;
  document.addEventListener("visibilitychange", renderActive);
  renderActive();
}
if (typeof document !== "undefined") {
  start().catch((e) => {
    el("warning").hidden = false;
    el("warning").textContent = "Unable to load tracker. " + String(e);
  });
}
