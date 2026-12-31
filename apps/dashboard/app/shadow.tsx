import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import {
  ArrowRightLeft,
  Braces,
  Clock3,
  FlaskConical,
  TriangleAlert,
} from "lucide-react";
type Measurement = {
  Provider: string;
  Model: string;
  MS: number;
  Input: number;
  Output: number;
  Cost: number;
  Confirmed: boolean;
  Status: string;
  Object: boolean;
};
type Pair = {
  ID: string;
  Run: string;
  Rule: string;
  Strategy: string;
  Result: string;
  At: string;
  Sample: number;
  Primary: Measurement;
  Shadow: Measurement;
};
type Summary = {
  Pairs: number;
  Successful: number;
  Failures: number;
  Checked: number;
  Passed: number;
  Regressions: number;
  Improvements: number;
  Lower: number;
  Upper: number;
  PrimaryMS: number;
  ShadowMS: number;
  PrimaryCost: number;
  ShadowCost: number;
  PrimaryTokens: number;
  ShadowTokens: number;
};
type Report = {
  Runs: string[];
  Directions: string[];
  Legacy: number;
  Summary: Summary;
  Data: Pair[];
  Next?: string;
};
const usd = (x: number) => "$" + (x / 1e6).toFixed(6);
const signed = (n: number, suffix: string, digits = 0) =>
  (n > 0 ? "+" : "") + n.toFixed(digits) + suffix;
const pct = (x: number) => (x * 100).toFixed(1) + "%";
function detail(m: Measurement, rule: string) {
  if (m.Status !== "ok") return "Provider failure";
  if (rule === "operational-v1") return "No format check";
  return m.Object ? "Valid JSON object" : "Invalid JSON object";
}
export function Shadow({
  load,
  simulate,
}: {
  load: (url: string) => Promise<Report>;
  simulate: () => Promise<Report>;
}) {
  const [run, setRun] = useState(""),
    [direction, setDirection] = useState(""),
    [trail, setTrail] = useState<string[]>([]),
    [lab, showLab] = useState<Report>(),
    [id, select] = useState(""),
    [pending, wait] = useState(false),
    [error, fail] = useState("");
  // Cursors of the older pages opened so far. The last one is on screen.
  const before = trail.at(-1) || "";
  const q = useQuery({
    queryKey: ["comparisons", run, direction, before],
    queryFn: () =>
      load(
        "evaluations/comparisons?" +
          new URLSearchParams({ run, direction, before }),
      ),
    refetchInterval: before ? false : 5000,
    retry: false,
    placeholderData: (previous) => previous,
    enabled: !lab,
  });
  const r = lab || q.data;
  async function regression() {
    wait(true);
    fail("");
    try {
      const sample = await simulate();
      if (!sample?.Summary.Regressions)
        throw Error(
          "Regression simulation did not produce the expected result",
        );
      showLab(sample);
      select("");
    } catch (e) {
      fail(String(e));
    } finally {
      wait(false);
    }
  }
  function turn(next: string[]) {
    setTrail(next);
    select("");
  }
  function reset() {
    setTrail([]);
    setRun("");
    setDirection("");
    showLab(undefined);
    select("");
    fail("");
  }
  if (!lab && q.isError)
    return (
      <p role="alert">
        Could not load comparisons.{" "}
        <button onClick={() => q.refetch()}>Retry</button>
      </p>
    );
  if (!r) return <p role="status">Loading comparisons…</p>;
  const s = r.Summary,
    pair = r.Data.find((p) => p.ID === id) || r.Data[0];
  const delta = s.ShadowMS - s.PrimaryMS;
  return (
    <div className="shadow-view">
      <div className="cost-filter">
        {lab ? (
          <>
            <strong className="lab-label">
              Isolated simulation · Invalid JSON
            </strong>
            <button className="simulate" onClick={reset}>
              Return to live results
            </button>
          </>
        ) : (
          <>
            <label>
              Sample run
              <select
                value={run}
                onChange={(e) => {
                  setRun(e.target.value);
                  turn([]);
                }}
              >
                <option value="">All runs</option>
                {[...new Set([run, ...r.Runs])].filter(Boolean).map((x) => (
                  <option key={x} value={x}>
                    {x.slice(0, 12)}
                  </option>
                ))}
              </select>
            </label>
            <label>
              Model direction
              <select
                value={direction}
                onChange={(e) => {
                  setDirection(e.target.value);
                  turn([]);
                }}
              >
                <option value="">Both directions</option>
                {[...new Set([direction, ...r.Directions])]
                  .filter(Boolean)
                  .map((x) => (
                    <option key={x}>{x}</option>
                  ))}
              </select>
            </label>
            {(run || direction) && (
              <button onClick={reset}>Reset filters</button>
            )}
            <span className="push" />
            <button
              className="simulate"
              disabled={pending}
              onClick={regression}
            >
              <FlaskConical size={15} />
              Simulate regression
            </button>
          </>
        )}
      </div>
      {!lab && (r.Next || before) && (
        <nav className="history-pages" aria-label="Comparison history pages">
          <p aria-live="polite">
            <strong>Page {trail.length + 1}</strong>
            {r.Data.length > 0 && (
              <>
                {" · "}
                {new Date(r.Data[r.Data.length - 1].At).toLocaleString()} to{" "}
                {new Date(r.Data[0].At).toLocaleString()}
              </>
            )}
            <br />
            Figures and filter choices cover this page only.
          </p>
          <button
            disabled={!before || q.isPlaceholderData}
            onClick={() => turn(trail.slice(0, -1))}
          >
            Newer
          </button>
          <button
            disabled={!r.Next || q.isPlaceholderData}
            onClick={() => turn([...trail, r.Next!])}
          >
            Older
          </button>
        </nav>
      )}
      {error && (
        <p role="alert" className="red">
          {error}
        </p>
      )}
      {!pair ? (
        <section>
          <h3>No matching pairs</h3>
          <p>
            Run a sample with shadow sampling enabled, or simulate a JSON
            regression.
          </p>
        </section>
      ) : (
        <>
          <div className="stats">
            <section>
              <div className="muted">
                <ArrowRightLeft size={16} />
                Paired requests
              </div>
              <h2>{s.Pairs}</h2>
              <sub>
                {s.Successful} completed · {s.Failures} failed
              </sub>
            </section>
            <section>
              <div className="muted">
                <Braces size={16} />
                Shadow JSON pass
              </div>
              <h2>{s.Checked ? pct(s.Passed / s.Checked) : "—"}</h2>
              <sub>
                {s.Checked
                  ? s.Passed + " / " + s.Checked + " checked"
                  : "No JSON checks"}
              </sub>
            </section>
            <section>
              <div className="muted">
                <TriangleAlert size={16} />
                Regressions
              </div>
              <h2 className={s.Regressions ? "red" : ""}>{s.Regressions}</h2>
              <sub>{s.Improvements} improvements</sub>
            </section>
            <section>
              <div className="muted">
                <Clock3 size={16} />
                Mean latency Δ
              </div>
              <h2>{s.Successful ? signed(delta, " ms", 1) : "—"}</h2>
              <sub>Shadow − primary</sub>
            </section>
          </div>
          <section className="pair-details">
            <h3>
              Selected pair <code>{pair.ID.slice(0, 12)}</code>
              <span className="push" />
              <span
                className={
                  pair.Result === "Both valid"
                    ? "green"
                    : pair.Result === "Improvement"
                      ? "green"
                      : pair.Result === "Timing only"
                        ? ""
                        : "red"
                }
              >
                {pair.Result}
              </span>
            </h3>
            <div className="pair-sides">
              {[pair.Primary, pair.Shadow].map((m, i) => (
                <div key={i}>
                  <strong>
                    {i ? "Shadow" : "Primary"} · {m.Provider}
                  </strong>
                  <code>{m.Model}</code>
                  <dl>
                    {[
                      ["Output", detail(m, pair.Rule)],
                      ["Upstream latency", m.MS.toFixed(2) + " ms"],
                      [
                        "Input / output",
                        m.Input + " / " + m.Output + " tokens",
                      ],
                      [
                        m.Confirmed ? "Calculated cost" : "Estimated cost",
                        usd(m.Cost),
                      ],
                    ].map(([label, v]) => (
                      <div key={label}>
                        <dt>{label}</dt>
                        <dd>{v}</dd>
                      </div>
                    ))}
                  </dl>
                </div>
              ))}
            </div>
            <div className="route-info">
              <span>{new Date(pair.At).toLocaleString()}</span>
              <span>{pair.Strategy}</span>
              <span>{pct(pair.Sample)} sampling</span>
              <code>{pair.Rule}</code>
            </div>
          </section>
          <section>
            <h3>
              Comparison history <span className="push" />
              <em>Shadow − primary</em>
            </h3>
            <div className="scroll">
              <table>
                <thead>
                  <tr>
                    {[
                      "Request",
                      "Primary → shadow",
                      "Outcome",
                      "Latency Δ",
                      "Tokens Δ",
                      "Cost Δ",
                    ].map((x) => (
                      <th key={x}>{x}</th>
                    ))}
                  </tr>
                </thead>
                <tbody>
                  {r.Data.map((p) => {
                    const a = p.Primary,
                      b = p.Shadow,
                      ok = b.Status === "ok";
                    return (
                      <tr
                        key={p.ID}
                        className={pair.ID === p.ID ? "selected-pair" : ""}
                        onClick={() => select(p.ID)}
                      >
                        <td>
                          <button
                            aria-pressed={pair.ID === p.ID}
                            onClick={() => select(p.ID)}
                          >
                            <code>{p.ID.slice(0, 12)}</code>
                          </button>
                        </td>
                        <td>
                          {a.Provider} → {b.Provider}
                        </td>
                        <td>{p.Result}</td>
                        <td>{ok ? signed(b.MS - a.MS, " ms", 2) : "—"}</td>
                        <td>
                          {ok
                            ? signed(
                                b.Input + b.Output - a.Input - a.Output,
                                "",
                              )
                            : "—"}
                        </td>
                        <td>{ok ? signed(b.Cost - a.Cost, " µUSD") : "—"}</td>
                      </tr>
                    );
                  })}
                </tbody>
              </table>
            </div>
          </section>
          <p>
            {s.Checked > 0 && (
              <>
                Shadow JSON pass rate · 95% Wilson interval {pct(s.Lower)}–
                {pct(s.Upper)} across {s.Checked} checks.{" "}
              </>
            )}
            Only completed pairs contribute to deltas. Shadow input is redacted.
            These checks measure output structure and operating costs, not
            answer correctness.
          </p>
        </>
      )}
      {r.Legacy > 0 && (
        <p>
          {r.Legacy} older shadow records in this window have no stored comparison and are
          excluded.
        </p>
      )}
    </div>
  );
}
