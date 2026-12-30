"use client";
import { useEffect, useRef, useState } from "react";
import {
  QueryClient,
  QueryClientProvider,
  useQuery,
} from "@tanstack/react-query";
import {
  useReactTable,
  getCoreRowModel,
  ColumnDef,
  flexRender,
} from "@tanstack/react-table";
import { ReactFlow, Background, Controls } from "@xyflow/react";
import "@xyflow/react/dist/style.css";
import { motion } from "motion/react";
import {
  LayoutGrid,
  Waypoints,
  ListFilter,
  Layers3,
  Wallet,
  FlaskConical,
  Activity,
  SlidersHorizontal,
  ChevronRight,
  ArrowUpRight,
  Clock3,
  Radio,
  Play,
  X,
  Box,
  Menu,
  KeyRound,
  ArrowRight,
  Server,
  Coins,
  Timer,
  GitBranch,
} from "lucide-react";
type Row = {
  ID: string;
  Model: string;
  Provider: string;
  Status: string;
  At: string;
  MS: number;
  TTFT: number;
  Cost: number;
  Reserved: number;
  Reason: string;
  Trace: string;
  Valid: boolean;
  Usage: { prompt_tokens: number; completion_tokens: number };
  Attempt: number;
  Confirmed: boolean;
};
type Model = {
  ID: string;
  Provider: string;
  State: string;
  Calls: number;
  Errors: number;
  Latency: number;
  Tools: boolean;
  JSON: boolean;
  Local: boolean;
  Input: number;
  Output: number;
};
type Policy = {
  Strategy: string;
  Weights: number[];
  Local: boolean;
  Allow: string[] | null;
  Sample: number;
  Tools: boolean;
  JSON: boolean;
  MaxMS: number;
};
type Account = { Spent: number; Held: number; Limit: number };
type Data = {
  requests: Row[];
  shadow: Row[];
  providers: Model[];
  policy: Policy;
  primary: Account;
  secondary: Account;
};
const nav = [
  "Overview",
  "Routing map",
  "Requests",
  "Providers",
  "Cost intelligence",
  "Shadow evaluation",
  "Resilience lab",
  "Routing policy",
];
const icons = [
  LayoutGrid,
  Waypoints,
  ListFilter,
  Layers3,
  Wallet,
  FlaskConical,
  Activity,
  SlidersHorizontal,
];
const colors = ["#8b9fff", "#42d6a4", "#f8c767", "#ef89bf"];
const usd = (x: number) => "$" + (x / 1e6).toFixed(6);
async function api(path: string, body?: unknown, method = "POST") {
  const r = await fetch("/api/v1/" + path, {
    method: body ? method : "GET",
    headers: {
      Authorization:
        "Bearer " + (sessionStorage.getItem("key") || "demo-admin"),
    },
    body: body ? JSON.stringify(body) : undefined,
  });
  const x = await r.json();
  if (!r.ok) throw Error(x.error?.message || "Gateway unavailable");
  return x;
}
function Chart({
  values,
  labels,
  small = false,
  color = colors[0],
}: {
  values: number[][];
  labels: string[];
  small?: boolean;
  color?: string;
}) {
  const ref = useRef<HTMLDivElement>(null);
  useEffect(() => {
    let disposed = false,
      clean = () => {};
    import("echarts").then((e) => {
      if (disposed || !ref.current) return;
      const chart = e.init(ref.current, undefined, { renderer: "svg" });
      chart.setOption({
        animation: false,
        grid: small
          ? { left: 0, right: 0, top: 4, bottom: 0 }
          : { top: 12, bottom: 26, left: 42, right: 16 },
        tooltip: small
          ? undefined
          : {
              trigger: "axis",
              backgroundColor: "#171a20",
              borderColor: "#272b34",
              textStyle: { color: "#fff" },
            },
        xAxis: {
          type: "category",
          boundaryGap: false,
          data: labels,
          show: !small,
          axisTick: { show: false },
          axisLine: { show: false },
          axisLabel: {
            color: "#9299a9",
            fontSize: 11,
            interval: Math.max(0, Math.floor(labels.length / 6) - 1),
          },
        },
        yAxis: {
          type: "value",
          show: !small,
          scale: small,
          splitNumber: 4,
          axisLabel: { color: "#9299a9", fontSize: 11 },
          splitLine: { lineStyle: { color: "#252933", type: "dashed" } },
        },
        series: values.map((data, i) => {
          const c = small ? color : colors[i % 4];
          return {
            type: "line",
            name: small ? "" : i ? "Shadow" : "Primary",
            data,
            symbol: "none",
            smooth: 0.22,
            lineStyle: { width: small ? 1.5 : 2, color: c },
            itemStyle: { color: c },
            areaStyle: {
              color: new e.graphic.LinearGradient(0, 0, 0, 1, [
                { offset: 0, color: c + "55" },
                { offset: 1, color: c + "00" },
              ]),
            },
          };
        }),
      });
      const ro = new ResizeObserver(() => chart.resize());
      ro.observe(ref.current);
      clean = () => {
        ro.disconnect();
        chart.dispose();
      };
    });
    return () => {
      disposed = true;
      clean();
    };
  }, [values, labels, small, color]);
  return <div ref={ref} style={{ height: small ? 40 : 235, width: "100%" }} />;
}
function Table({ rows, open }: { rows: Row[]; open: (r: Row) => void }) {
  const columns: ColumnDef<Row>[] = [
    "Request ID",
    "Model",
    "Status",
    "Latency",
    "Tokens",
    "Cost",
    "Time",
  ].map((header, i) => ({
    header,
    cell: ({ row: { original: r } }) =>
      [
        <code key="id">{r.ID.slice(0, 12)}</code>,
        r.Model,
        <span key="status" className={r.Status === "ok" ? "green" : "red"}>
          ● {r.Status === "ok" ? "Success" : "Failed"}
        </span>,
        r.MS.toFixed(1) + " ms",
        r.Usage.prompt_tokens + r.Usage.completion_tokens,
        usd(r.Cost),
        new Date(r.At).toLocaleTimeString(),
      ][i],
  }));
  const t = useReactTable({
    data: rows,
    columns,
    getCoreRowModel: getCoreRowModel(),
  });
  return (
    <div className="scroll">
      <table>
        <thead>
          {t.getHeaderGroups().map((g) => (
            <tr key={g.id}>
              {g.headers.map((h) => (
                <th key={h.id}>{String(h.column.columnDef.header)}</th>
              ))}
            </tr>
          ))}
        </thead>
        <tbody>
          {t.getRowModel().rows.map((r) => (
            <tr
              key={r.id}
              tabIndex={0}
              onKeyDown={(e) => { if(e.key==="Enter"){ e.preventDefault(); open(r.original) } }}
              onClick={() => open(r.original)}
            >
              {r.getVisibleCells().map((c) => (
                <td key={c.id}>
                  {flexRender(c.column.columnDef.cell, c.getContext())}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
      {!rows.length && (
        <p>No attempts yet. Run a sample to populate this view.</p>
      )}
    </div>
  );
}
function Console() {
  const [page, set] = useState(0),
    [drawer, show] = useState<Row>(),
    [mobile, toggle] = useState(false),
    [busy, wait] = useState(false),
    [error, warn] = useState(""),
    [filter, search] = useState(""),
    [range, period] = useState(1),
    [lab, report] = useState<Record<number, string>>({}),
    [draft, edit] = useState<Policy>();
  const query = useQuery<Data>({
    queryKey: ["overview"],
    queryFn: () => api("overview"),
    refetchInterval: 5000,
    retry: false,
  });
  const d = query.data;
  async function action(f: () => Promise<unknown>) {
    wait(true);
    warn("");
    try {
      await f();
      await query.refetch();
    } catch (e) {
      warn(String(e));
    } finally {
      wait(false);
    }
  }
  const sample = () =>
    action(async () => {
      for (let i = 0; i < 6; i++)
        await api("evaluations", {
          model: i % 3 ? "mock-pro" : "mock-fast",
          messages: [{ role: "user", content: "Check local gateway " + i }],
          response_format: { type: "json_object" },
        });
    });
  function go(i: number) {
    set(i);
    toggle(false);
    show(undefined);
    warn("");
  }
  const access = () => {
    const key = prompt("Admin bearer key for this tab");
    if (key) {
      sessionStorage.setItem("key", key);
      query.refetch();
    }
  };
  const now = Date.now(),
    step = range * 1000,
    base = Math.floor(now / step) * step;
  const rows =
      d?.requests.filter((r) => Date.parse(r.At) >= base - 59 * step) || [],
    shadow =
      d?.shadow.filter((r) => Date.parse(r.At) >= base - 59 * step) || [];
  const bins = (a: Row[], fn = (r: Row) => 1) =>
    Array.from({ length: 60 }, (_, i) =>
      a
        .filter(
          (r) => Math.floor(Date.parse(r.At) / step) === base / step - 59 + i,
        )
        .reduce((n, r) => n + fn(r), 0),
    );
  const labels = Array.from({ length: 60 }, (_, i) =>
    new Date(base - (59 - i) * step)
      .toTimeString()
      .slice(0, range === 1 ? 8 : 5),
  );
  const p = draft || d?.policy,
    models = d?.providers || [],
    healthy = models.filter((m) => m.State === "CLOSED").length,
    lat = rows.map((r) => r.MS).sort((a, b) => a - b);
  const stats = [
    ["Requests", new Set(rows.map((r) => r.ID)).size, bins(rows), Radio],
    [
      "Inference cost",
      usd(rows.reduce((a, r) => a + r.Cost, 0)),
      bins(rows, (r) => r.Cost),
      Coins,
    ],
    [
      "P95 latency",
      rows.length
        ? lat[Math.ceil(0.95 * lat.length) - 1].toFixed(1) + " ms"
        : "—",
      bins(rows, (r) => r.MS).map((v, i) => v / (bins(rows)[i] || 1)),
      Timer,
    ],
    ["Healthy providers", healthy + " / " + models.length, [], Server],
  ] as const;
  const last = d?.requests[0];
  return (
    <>
      <aside className={mobile ? "visible" : ""}>
        <div className="brand">
          <svg width="32" height="32" viewBox="0 0 32 32" fill="#9aabff">
            <path d="M1 25 15 2h6L7 25zM11 25 22 7l3 5-8 13zM21 25l6-10 5 10z" />
          </svg>
          STRATOS
        </div>
        <div className="workspace">
          <Box size={17} />
          Local workspace
        </div>
        {nav.map((n, i) => {
          const I = icons[i];
          return (
            <div key={n}>
              {[0, 4, 7].includes(i) && (
                <small>
                  {i === 0 ? "MONITOR" : i === 4 ? "ANALYZE" : "CONFIGURE"}
                </small>
              )}
              <button
                className={page === i ? "active" : ""}
                onClick={() => go(i)}
              >
                <I size={17} />
                {n}
              </button>
            </div>
          );
        })}
        <footer>
          <button onClick={access}>
            <KeyRound size={16} />
            Admin access
          </button>
          <div className="owner">
            <b>MO</b>Marsel Otska
          </div>
        </footer>
      </aside>
      <main>
        <header>
          <button className="hamb" onClick={() => toggle(!mobile)}>
            <Menu size={18} />
          </button>
          Console <ChevronRight size={14} />
          <strong>{nav[page]}</strong>
          <span className="push" />
          <span className={query.isError ? "red" : "green"}>
            ● {query.isError ? "Disconnected" : d ? "Connected" : "Connecting"}
          </span>
        </header>
        <article>
          <div className="title">
            <h1>{nav[page]}</h1>
            <span className="push" />
            {!page && (
              <label className="select">
                <Clock3 size={15} />
                <select value={range} onChange={(e) => period(+e.target.value)}>
                  <option value={1}>Last minute</option>
                  <option value={60}>Last hour</option>
                  <option value={1440}>Last 24 hours</option>
                </select>
              </label>
            )}
            <button className="primary" disabled={busy} onClick={sample}>
              <Play size={14} />
              {busy ? "Working…" : "Run sample"}
            </button>
          </div>
          {(query.error || error) && (
            <p className="red">
              {error || query.error?.message}{" "}
              <button onClick={access}>Set admin key</button>
            </p>
          )}
          {!d && !query.error && <p>Loading gateway…</p>}
          {d && p && (
            <motion.div
              key={page}
              initial={{ opacity: 0.45 }}
              animate={{ opacity: 1 }}
            >
              {page === 0 && (
                <>
                  <div className="stats">
                    {stats.map(([name, value, series, I], i) => (
                      <section key={name}>
                        <div className="muted">
                          <I size={16} />
                          {name}
                        </div>
                        <h2>{value}</h2>
                        {i < 3 ? (
                          <Chart
                            small
                            values={[[...series]]}
                            labels={labels}
                            color={colors[i]}
                          />
                        ) : (
                          <div className="bars">
                            {models.map((m) => (
                              <span
                                key={m.ID}
                                style={{
                                  background:
                                    m.State === "CLOSED"
                                      ? colors[1]
                                      : colors[2],
                                }}
                              />
                            ))}
                          </div>
                        )}
                      </section>
                    ))}
                  </div>
                  <div className="pair">
                    <section>
                      <h3>
                        Request traffic
                        <span className="push" />
                        <em>● Primary</em>
                        <em className="green">● Shadow</em>
                      </h3>
                      <Chart
                        values={[bins(rows), bins(shadow)]}
                        labels={labels}
                      />
                    </section>
                    <section>
                      <h3>
                        Providers
                        <span className="push" />
                        <button
                          onClick={() => go(3)}
                          aria-label="All providers"
                        >
                          <ArrowUpRight size={16} />
                        </button>
                      </h3>
                      {models.map((m, i) => (
                        <div className="line" key={m.ID}>
                          <b style={{ color: colors[i % 4] }}>
                            <Layers3 size={18} />
                          </b>
                          <div>
                            {m.Provider}
                            <sub>{m.ID}</sub>
                          </div>
                          <span className="push" />
                          {m.Latency ? m.Latency.toFixed(1) + " ms" : "Idle"}
                          <span
                            className={m.State === "CLOSED" ? "green" : "red"}
                          >
                            ●
                          </span>
                        </div>
                      ))}
                      <button className="line" onClick={() => go(7)}>
                        <GitBranch size={16} />
                        Routing policy
                        <span className="push" />
                        <em>{d.policy.Strategy}</em>
                      </button>
                    </section>
                  </div>
                </>
              )}
              {(page === 0 || page === 2) && (
                <section>
                  <h3>
                    {page ? "Request explorer" : "Recent requests"}
                    <span className="push" />
                    {page ? (
                      <input
                        placeholder="Filter ID, model, status"
                        value={filter}
                        onChange={(e) => search(e.target.value)}
                      />
                    ) : (
                      <button onClick={() => go(2)}>
                        View all <ArrowRight size={14} />
                      </button>
                    )}
                  </h3>
                  <Table
                    rows={
                      page
                        ? d.requests.filter((r) =>
                            [r.ID, r.Model, r.Status]
                              .join(" ")
                              .includes(filter),
                          )
                        : rows.slice(0, 7)
                    }
                    open={show}
                  />
                </section>
              )}
              {page === 1 && (
                <section>
                  <h3>Latest route · {last?.Model || "Idle"}</h3>
                  <div style={{ height: 450 }}>
                    <ReactFlow
                      colorMode="dark"
                      fitView
                      nodes={[
                        "Client",
                        "Gateway",
                        d.policy.Strategy,
                        ...models.map((m) => m.ID),
                        "Response",
                      ].map((label, i) => ({
                        id: String(i),
                        position: {
                          x:
                            i < 3
                              ? i * 190
                              : i === models.length + 3
                                ? 810
                                : 590,
                          y:
                            i >= 3 && i < models.length + 3
                              ? (i - 3 - (models.length - 1) / 2) * 95
                              : 0,
                        },
                        data: { label },
                      }))}
                      edges={[
                        ["0", "1"],
                        ["1", "2"],
                        ...models.map((m, i) => ["2", String(i + 3), m.ID]),
                        ...models.map((m, i) => [
                          String(i + 3),
                          String(models.length + 3),
                          m.ID,
                        ]),
                      ].map(([source, target, id]) => ({
                        id: source + target,
                        source,
                        target,
                        animated: !!last && (!id || id === last.Model),
                        style: {
                          stroke:
                            !!last && (!id || id === last.Model)
                              ? colors[1]
                              : "#535969",
                          strokeWidth: 2,
                        },
                      }))}
                    >
                      <Controls />
                      <Background />
                    </ReactFlow>
                  </div>
                  <p>{last?.Reason}</p>
                </section>
              )}
              {page === 3 &&
                models.map((m) => (
                  <section key={m.ID}>
                    <h3>
                      {m.Provider} / {m.ID}
                      <span className="push" />
                      {m.State}
                    </h3>
                    <p>
                      {m.Calls} calls · {m.Errors} errors ·{" "}
                      {m.Latency.toFixed(2)} ms EWMA · SSE{" "}
                      {m.Tools ? "· Tools" : ""} {m.JSON ? "· JSON" : ""} ·{" "}
                      {m.Local ? "Local" : "Network"}
                    </p>
                  </section>
                ))}
              {page === 4 && (
                <>
                  {[d.primary, d.secondary].map((a, i) => (
                    <section key={i}>
                      <h3>{i ? "Shadow" : "Primary"} budget</h3>
                      <p>
                        {usd(a.Spent)} spent · {usd(a.Held)} held ·{" "}
                        {usd(a.Limit)} limit
                      </p>
                      <progress value={a.Spent + a.Held} max={a.Limit || 1} />
                      <button
                        onClick={() => {
                          const v = prompt(
                            "Limit in integer microdollars",
                            String(a.Limit),
                          );
                          if (v)
                            action(() =>
                              api(
                                "budgets/" + (i ? "shadow" : "primary"),
                                { Limit: Number(v) },
                                "PUT",
                              ),
                            );
                        }}
                      >
                        Edit limit
                      </button>
                    </section>
                  ))}
                  {models.map((m) => (
                    <p key={m.ID}>
                      {m.Provider} ·{" "}
                      {usd(
                        d.requests
                          .filter((r) => r.Model === m.ID)
                          .reduce((v, r) => v + r.Cost, 0),
                      )}{" "}
                      in retained attempts
                    </p>
                  ))}
                </>
              )}
              {page === 5 && (
                <section>
                  <h3>JSON validity · {d.shadow.length} shadow attempts</h3>
                  {!d.shadow.length && (
                    <p>Run a sample to compare local models.</p>
                  )}
                  {d.shadow.map((r) => (
                    <div className="compare" key={r.ID}>
                      {[d.requests.find((x) => x.ID === r.ID), r].map(
                        (x, i) =>
                          x && (
                            <button key={i} onClick={() => show(x)}>
                              {i ? "Shadow" : "Primary"} · {x.Model} ·{" "}
                              {x.Valid && x.Status === "ok" ? "Pass" : "Fail"}
                              <sub>
                                {x.MS.toFixed(1)} ms · {usd(x.Cost)} ·{" "}
                                {x.Usage.completion_tokens} output tokens
                              </sub>
                            </button>
                          ),
                      )}
                    </div>
                  ))}
                </section>
              )}
              {page === 6 && (
                <section>
                  <h3>Isolated mock providers</h3>
                  {[
                    "Primary unavailable",
                    "Slow provider",
                    "Budget exhausted",
                    "Local only",
                    "Stream interruption",
                    "Invalid shadow JSON",
                    "100 concurrent requests",
                    "Circuit recovery",
                  ].map((n, i) => (
                    <div className="line" key={n}>
                      0{i + 1}　{n}
                      <span className="push" />
                      {lab[i]}
                      <button
                        disabled={busy}
                        onClick={() =>
                          action(async () => {
                            const x = await api("lab/" + (i + 1), {});
                            report({
                              ...lab,
                              [i]:
                                (x.Pass ? "Passed · " : "Failed · ") + x.Detail,
                            });
                          })
                        }
                      >
                        <Play size={13} />
                        Run
                      </button>
                    </div>
                  ))}
                </section>
              )}
              {page === 7 && (
                <section>
                  <h3>Active policy</h3>
                  <div className="form">
                    <select
                      value={p.Strategy}
                      onChange={(e) => edit({ ...p, Strategy: e.target.value })}
                    >
                      {[
                        "balanced",
                        "cost",
                        "quality",
                        "latency",
                        "weighted",
                        "priority",
                        "local",
                        "capability",
                      ].map((n) => (
                        <option key={n}>{n}</option>
                      ))}
                    </select>
                    {["Quality", "Latency", "Cost", "Reliability"].map(
                      (n, i) => (
                        <label key={n}>
                          {n}
                          <input
                            type="number"
                            step=".05"
                            value={p.Weights[i]}
                            onChange={(e) =>
                              edit({
                                ...p,
                                Weights: p.Weights.map((w, j) =>
                                  i === j ? +e.target.value : w,
                                ),
                              })
                            }
                          />
                        </label>
                      ),
                    )}
                    {(["Local", "JSON", "Tools"] as const).map((n) => (
                      <label key={n}>
                        {n}
                        <input
                          type="checkbox"
                          checked={p[n]}
                          onChange={() => edit({ ...p, [n]: !p[n] })}
                        />
                      </label>
                    ))}
                    <label>
                      Providers (blank allows all)
                      <input
                        value={p.Allow?.join(",") || ""}
                        onChange={(e) =>
                          edit({
                            ...p,
                            Allow: e.target.value
                              ? e.target.value.split(",")
                              : [],
                          })
                        }
                      />
                    </label>
                    <label>
                      Shadow sample (0–1)
                      <input
                        type="number"
                        step=".1"
                        value={p.Sample}
                        onChange={(e) =>
                          edit({ ...p, Sample: +e.target.value })
                        }
                      />
                    </label>
                    <button
                      className="primary"
                      onClick={() =>
                        action(async () => {
                          await api("policy", p, "PUT");
                          edit(undefined);
                        })
                      }
                    >
                      Apply policy
                    </button>
                  </div>
                </section>
              )}
              <p>
                Live · Last 500 attempts per ledger · Demo pricing in USD ·
                Samples use mock models
              </p>
            </motion.div>
          )}
        </article>
      </main>
      {drawer && (
        <dialog
          ref={(el) => {
            if (el && !el.open) el.showModal();
          }}
          onClose={() => show(undefined)}
        >
          <button onClick={() => show(undefined)}>
            <X size={18} />
            Close
          </button>
          <h2>{drawer.Model}</h2>
          <p>{drawer.Reason}</p>
          <pre>{JSON.stringify(drawer, null, 2)}</pre>
        </dialog>
      )}
    </>
  );
}
const client = new QueryClient();
export default function Page() {
  return (
    <QueryClientProvider client={client}>
      <Console />
    </QueryClientProvider>
  );
}
