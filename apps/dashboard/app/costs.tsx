import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { Coins, ReceiptText, Database } from "lucide-react";

type Entry = {
  period: string;
  ledger: string;
  project: string;
  credential: string;
  provider: string;
  model: string;
  attempts: number;
  cost: number;
  confirmed_cost: number;
  reserved: number;
  input_tokens: number;
  output_tokens: number;
  cached_tokens: number;
};
type Rate = {
  ID: string;
  Provider: string;
  Input: number;
  Output: number;
  Quality: number;
};
type Report = {
  rates: Rate[];
  primary: { Spent: number };
  shadow: { Spent: number };
  data: Entry[];
};
const money = (n: number) => "$" + (n / 1e6).toFixed(6);
const sum = (rows: Entry[], value: (row: Entry) => number) =>
  rows.reduce((n, r) => n + value(r), 0);
export function CostReport({
  load,
}: {
  load: (url: string) => Promise<Report>;
}) {
  const [group, period] = useState("day"),
    [ledger, scope] = useState("all"),
    [project, select] = useState(""),
    [from, start] = useState(""),
    [until, end] = useState("");
  const result = useQuery({
    queryKey: ["spending", group],
    queryFn: () => load("costs?group=" + group),
    refetchInterval: 5000,
    retry: false,
  });
  const data = result.data;
  if (result.isError)
    return (
      <p role="alert">
        Could not load spending.{" "}
        <button onClick={() => result.refetch()}>Retry</button>
      </p>
    );
  if (!data) return <p role="status">Loading spending…</p>;
  const rows = data.data.filter(
    (r) =>
      (ledger === "all" || r.ledger === ledger) &&
      (!project || project === r.project) &&
      (!from || r.period >= from) &&
      (!until || r.period <= until),
  );
  const cost = sum(rows, (r) => r.cost),
    confirmed = sum(rows, (r) => r.confirmed_cost),
    gap =
      data.primary.Spent + data.shadow.Spent - sum(data.data, (r) => r.cost);
  const providers = [...new Set(rows.map((r) => r.provider))]
    .map((name) => ({
      name,
      cost: sum(
        rows.filter((r) => r.provider === name),
        (r) => r.cost,
      ),
    }))
    .sort((a, b) => b.cost - a.cost);
  const priced = rows.flatMap((r) => {
    const own = data.rates.find(
      (m) => m.ID === r.model && m.Provider === r.provider,
    );
    return own ? [{ ...r, own }] : [];
  });
  const input = sum(priced, (r) => r.input_tokens),
    output = sum(priced, (r) => r.output_tokens),
    current = priced.reduce(
      (n, r) =>
        n + r.input_tokens * r.own.Input + r.output_tokens * r.own.Output,
      0,
    );
  const scenarios = data.rates
    .map((m) => ({ ...m, cost: input * m.Input + output * m.Output }))
    .sort((a, b) => a.cost - b.cost);
  const unit = group === "day" ? "date" : "month";
  return (
    <div className="cost-report">
      <div className="cost-filter">
        <label>
          Group by
          <select
            value={group}
            onChange={(e) => {
              period(e.target.value);
              start("");
              end("");
            }}
          >
            <option value="day">Day</option>
            <option value="month">Month</option>
          </select>
        </label>
        <label>
          Ledger
          <select value={ledger} onChange={(e) => scope(e.target.value)}>
            <option value="all">All ledgers</option>
            <option value="primary">Primary</option>
            <option value="shadow">Shadow</option>
          </select>
        </label>
        <label>
          Project
          <select value={project} onChange={(e) => select(e.target.value)}>
            <option value="">All projects</option>
            {[...new Set(data.data.map((r) => r.project))].map((p) => (
              <option key={p}>{p}</option>
            ))}
          </select>
        </label>
        <label>
          From
          <input
            type={unit}
            value={from}
            onChange={(e) => start(e.target.value)}
          />
        </label>
        <label>
          Through
          <input
            type={unit}
            value={until}
            onChange={(e) => end(e.target.value)}
          />
        </label>
        <button
          onClick={() => {
            scope("all");
            select("");
            start("");
            end("");
          }}
        >
          Reset filters
        </button>
      </div>
      {gap > 0 && (
        <p role="status">
          {money(gap)} of lifetime spending has no archived detail and is
          excluded below.
        </p>
      )}
      {from && until && from > until ? (
        <p role="alert">Choose an end period on or after the start.</p>
      ) : !rows.length ? (
        <p>No settled attempts for this selection.</p>
      ) : (
        <>
          <div className="stats">
            <section>
              <div className="muted">
                <Coins size={16} />
                Calculated spend
              </div>
              <h2>{money(cost)}</h2>
              <sub>
                {sum(rows, (r) => r.attempts).toLocaleString()} attempts
              </sub>
            </section>
            <section>
              <div className="muted">
                <ReceiptText size={16} />
                Confirmed usage
              </div>
              <h2>{money(confirmed)}</h2>
              <sub>{money(cost - confirmed)} estimated</sub>
            </section>
            <section>
              <div className="muted">
                <Database size={16} />
                Total tokens
              </div>
              <h2>
                {sum(
                  rows,
                  (r) => r.input_tokens + r.output_tokens,
                ).toLocaleString()}
              </h2>
              <sub>
                {sum(rows, (r) => r.cached_tokens).toLocaleString()} cached
                input
              </sub>
            </section>
          </div>
          <section>
            <h3>Spend by provider</h3>
            {providers.map((p) => (
              <div className="cost-share" key={p.name}>
                <span>{p.name}</span>
                <progress
                  aria-label={p.name + " share"}
                  value={p.cost}
                  max={cost || 1}
                />
                <code>{money(p.cost)}</code>
              </div>
            ))}
          </section>
          <section>
            <h3>{group === "day" ? "Daily" : "Monthly"} usage · UTC</h3>
            <div className="scroll">
              <table>
                <thead>
                  <tr>
                    {[
                      "Period",
                      "Project",
                      "Ledger",
                      "Model",
                      "Attempts",
                      "Input",
                      "Output",
                      "Cached",
                      "Cost",
                    ].map((s) => (
                      <th key={s}>{s}</th>
                    ))}
                  </tr>
                </thead>
                <tbody>
                  {rows.map((r, i) => (
                    <tr key={i}>
                      <td>{r.period}</td>
                      <td>{r.project}</td>
                      <td>{r.ledger}</td>
                      <td>{r.model}</td>
                      <td>{r.attempts}</td>
                      <td>{r.input_tokens}</td>
                      <td>{r.output_tokens}</td>
                      <td>{r.cached_tokens}</td>
                      <td>{money(r.cost)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </section>
          <section aria-labelledby="scenarios">
            <h3 id="scenarios">Savings scenarios</h3>
            <p>
              Cost of the {(input + output).toLocaleString()} selected tokens if
              one model had served them all. They cost {money(current)} at
              current rates.
            </p>
            <div className="scroll">
              <table>
                <thead>
                  <tr>
                    {[
                      "Model",
                      "Scenario cost",
                      "Difference",
                      "Input / 1M",
                      "Output / 1M",
                      "Quality prior",
                    ].map((s) => (
                      <th key={s}>{s}</th>
                    ))}
                  </tr>
                </thead>
                <tbody>
                  {scenarios.map((m) => (
                    <tr key={m.Provider + m.ID}>
                      <td>{m.ID}</td>
                      <td>{money(m.cost)}</td>
                      <td>
                        {m.cost === current
                          ? "No change"
                          : money(Math.abs(m.cost - current)) +
                            (m.cost < current ? " saved" : " more")}
                      </td>
                      <td>${m.Input}</td>
                      <td>${m.Output}</td>
                      <td>{m.Quality || "Not set"}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
            <p className="muted">
              Estimate only. Assumes equal token counts on every model and
              ignores quality, latency and cached-input discounts.
              {priced.length < rows.length &&
                " Usage from models that are no longer configured is excluded."}
            </p>
          </section>
        </>
      )}
      <h3>Lifetime budgets</h3>
    </div>
  );
}
