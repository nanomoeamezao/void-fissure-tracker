import {
  buildLists,
  clock,
  columns,
  controller,
  emptyText,
  selectedRows,
  shouldTick,
} from "./app.js";
function same(got, want) {
  if (JSON.stringify(got) !== JSON.stringify(want)) {
    throw Error(JSON.stringify({ got, want }));
  }
}
const selection = () => ({ missions: [], nodes: [] });
function makeWatch() {
  return {
    normal: selection(),
    steelPath: selection(),
    voidStorms: selection(),
  };
}
const pins = makeWatch();
pins.normal.missions.push("Alchemy");
const lists = buildLists({
  CrewBattleNode531: {
    name: "Fenton's Field",
    region: "Pluto",
    mission: "Survival",
    railjack: true,
  },
  SolNode232: {
    name: "Tuvul Commons",
    region: "Zariman",
    mission: "Void Cascade",
  },
  SolNode409: { name: "Mot", region: "Void", mission: "Survival" },
  SolNode408: { name: "Belenus", region: "Void", mission: "Defense" },
  SolNode718: { name: "Cambire", region: "Deimos", mission: "Alchemy" },
}, pins);
Deno.test("TestSearch", () => {
  for (const term of ["FENTON’S", "fenton's", "pluto"]) {
    same(selectedRows(lists.nodes, term, false, makeWatch()).map((r) => r.id), [
      "CrewBattleNode531",
    ]);
  }
  same(
    selectedRows(lists.nodes, "zariman", false, makeWatch())[0].id,
    "SolNode232",
  );
});
Deno.test("TestMatrix", () => {
  const w = makeWatch();
  same(selectedRows(lists.missions, "", false, w).map((r) => r.id), [
    "Alchemy",
    "Defense",
  ]);
  same(lists.missions.find((r) => r.id === "Survival").modes, [
    "normal",
    "steelPath",
    "voidStorms",
  ]);
  w.steelPath.nodes.push("SolNode232");
  same(selectedRows(lists.nodes, "", true, w).length, 5);
  same(selectedRows(lists.nodes, "", false, w).map((r) => r.id), [
    "SolNode232",
  ]);
});
Deno.test("TestTime", () => {
  same(clock(3601), "1:00:01");
  same(clock(599), "09:59");
  same(clock(0), "");
  same(shouldTick(false, false), false);
  same(shouldTick(true, true), false);
  same(shouldTick(true, false), true);
});
Deno.test("TestRevision", async () => {
  const writes = [];
  const c = controller(async (w) => {
    writes.push(structuredClone(w));
  });
  c.accept({ revision: 2, watch: makeWatch() });
  const a = c.edit("normal", "missions", "Defense", true);
  const b = c.edit("normal", "nodes", "SolNode232", true);
  c.accept({ revision: 3, watch: makeWatch() });
  await Promise.all([a, b]);
  same(writes[0].normal, { missions: ["Defense"], nodes: [] });
  same(writes[1].normal, { missions: ["Defense"], nodes: ["SolNode232"] });
  c.accept({ revision: 4, watch: writes[1] });
  c.accept({ revision: 1, watch: makeWatch() });
  same(c.watch, writes[1]);
});
Deno.test("TestScreens", () => {
  same(Object.values(columns), ["Normal", "Steel Path", "Void Storms"]);
  same(emptyText({ loading: true }), "Checking…");
  same(emptyText({ feedError: "offline" }), "Data unavailable");
  same(emptyText({}), "No active matches");
});
Deno.test("TestDelayedWatchEcho", async () => {
  const writes = [];
  const c = controller((w) => writes.push(w));
  c.accept({ revision: 1, watch: makeWatch() });
  await c.edit("normal", "missions", "Defense", true);
  await c.edit("normal", "nodes", "SolNode232", true);
  c.accept({ revision: 2, watch: writes[0] });
  await c.edit("normal", "nodes", "SolNode408", true);
  same(writes[2].normal, {
    missions: ["Defense"],
    nodes: ["SolNode232", "SolNode408"],
  });
});
