import { useEffect, useState } from "react";
import {
  Background,
  Controls,
  Position,
  ReactFlow,
  type Edge,
  type Node,
} from "@xyflow/react";
import { Activity, ArrowRightLeft, LockKeyhole } from "lucide-react";
import type { Row, Candidate, Decision } from "./page-types";

export type Snapshot = { row: Row; source: string };
const accent = "#8b9fff",
  green = "#42d6a4",
  red = "#f27489",
  gray = "#737d91",
  amber = "#f8c767";
function status(c: Candidate) {
  if (c.Excluded) return { text: c.Excluded, color: gray };
  if (!c.Outcome) return { text: "Eligible · unused", color: accent };
  if (c.Outcome === "Completed")
    return {
      text: c.Rank === 1 ? "Completed" : "Fallback completed",
      color: green,
    };
  return {
    text: c.Outcome,
    color: c.Outcome.startsWith("Unavailable") ? amber : red,
  };
}
function diagram(d: Decision, r: Row, narrow: boolean) {
  const nodes: Node[] = [],
    edges: Edge[] = [];
  function node(
    id: string,
    x: number,
    y: number,
    title: string,
    detail: string,
    color: string,
  ) {
    nodes.push({
      id,
      position: narrow ? { x: y * 1.41, y: x * 0.5 } : { x, y },
      sourcePosition: narrow ? Position.Bottom : Position.Right,
      targetPosition: narrow ? Position.Top : Position.Left,
      draggable: false,
      type:
        id === "client" ? "input" : id === "response" ? "output" : "default",
      style: {
        width: 163,
        padding: "15px 8px",
        borderRadius: 10,
        background: "#13161e",
        color: "#f3f4f7",
        border: "1px solid " + color + "90",
        boxShadow: "0 4px 16px #0002",
      },
      data: {
        label: (
          <div className="route-node">
            <strong>{title}</strong>
            <span style={{ color }}>{detail}</span>
          </div>
        ),
      },
    });
  }
  function edge(source: string, target: string, color: string, used = true) {
    edges.push({
      id: source + "-" + target,
      source,
      target,
      animated: used,
      style: {
        stroke: color,
        strokeWidth: used ? 2 : 1,
        strokeDasharray: used ? undefined : "3 5",
      },
    });
  }
  node("client", 0, 0, "Client", d.Requested, accent);
  node(
    "gateway",
    213,
    0,
    "Gateway",
    d.LocalOnly ? "Local only" : "Admitted",
    accent,
  );
  node("policy", 426, 0, "Policy engine", d.Strategy, accent);
  edge("client", "gateway", accent);
  edge("gateway", "policy", accent);
  d.Candidates.forEach((c, i) => {
    const id = "provider-" + i,
      s = status(c);
    node(
      id,
      662,
      (i - (d.Candidates.length - 1) / 2) * 125,
      c.Provider,
      c.Model,
      s.color,
    );
    edge("policy", id, c.Outcome ? s.color : gray, !!c.Outcome);
    if (c.Outcome === "Completed") edge(id, "response", green);
  });
  node(
    "response",
    905,
    0,
    r.Status === "ok" ? "Response" : "Attempt failed",
    r.Status === "ok" ? r.MS.toFixed(1) + " ms upstream" : "No completion",
    r.Status === "ok" ? green : red,
  );
  return { nodes, edges };
}
export function RouteMap({
  latest,
  pinned,
  pin,
  simulate,
  inspect,
  busy,
}: {
  latest?: Row;
  pinned?: Snapshot;
  pin: (s?: Snapshot) => void;
  simulate: () => void;
  inspect: (row: Row) => void;
  busy: boolean;
}) {
  const [narrow, setNarrow] = useState(false);
  useEffect(() => {
    const media = window.matchMedia("(max-width: 680px)");
    const sync = () => setNarrow(media.matches);
    sync();
    media.addEventListener("change", sync);
    return () => media.removeEventListener("change", sync);
  }, []);
  const row = pinned?.row ?? latest,
    d = row?.Decision;
  return (
    <>
      <section className="route-map">
        <h3>
          <Activity size={17} color={pinned ? amber : green} />
          {pinned?.source || "Latest attempt"}
          <span className="push" />
          {pinned && <button onClick={() => pin()}>Follow latest</button>}
          <button className="simulate" disabled={busy} onClick={simulate}>
            <ArrowRightLeft size={15} />
            Simulate fallback
          </button>
        </h3>
        {!row ? (
          <p>Run a sample or simulate a local fallback to see a route.</p>
        ) : !d ? (
          <p>
            This attempt predates routing snapshots. Run a new sample to inspect
            eligibility.
          </p>
        ) : (
          <>
            <div className="route-info">
              <code>{row.ID.slice(0, 12)}</code>
              <span>{new Date(row.At).toLocaleTimeString()}</span>
              <span>{d.Strategy}</span>
              {d.LocalOnly && (
                <span>
                  <LockKeyhole size={13} />
                  Local only
                </span>
              )}
              <span className="push" />
              <button onClick={() => inspect(row)}>Inspect attempt →</button>
            </div>
            <div className="route-canvas">
              <ReactFlow
                key={row.ID + row.Attempt + String(narrow)}
                {...diagram(d, row, narrow)}
                colorMode="dark"
                fitView
                fitViewOptions={{ padding: 0.08 }}
                nodesConnectable={false}
                elementsSelectable={false}
                minZoom={0.2}
                maxZoom={2}
                zoomOnScroll={false}
                preventScrolling={false}
              >
                <Controls showInteractive={false} />
                <Background color="#343946" gap={20} />
              </ReactFlow>
            </div>
            <div className="route-info">
              <span className="green">● Completed</span>
              <span className="red">● Failed</span>
              <span>┄ Unused or excluded</span>
            </div>
          </>
        )}
      </section>
      {d && (
        <section>
          <h3>
            Provider decisions
            <span className="push" />
            <em>
              {d.Candidates.filter((c) => !c.Excluded).length} of{" "}
              {d.Candidates.length} eligible
            </em>
          </h3>
          <div className="scroll">
            <table className="decisions">
              <thead>
                <tr>
                  {[
                    "Provider",
                    "Model",
                    "Circuit",
                    "Rank",
                    "Score",
                    "Estimate",
                    "Outcome",
                  ].map((label) => (
                    <th key={label}>{label}</th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {[...d.Candidates]
                  .sort((a, b) => (a.Rank ?? Infinity) - (b.Rank ?? Infinity))
                  .map((c, i) => (
                    <tr key={i}>
                      <td>{c.Provider}</td>
                      <td>
                        <code>{c.Model}</code>
                      </td>
                      <td>{c.State}</td>
                      <td>{c.Rank ?? "—"}</td>
                      <td>{c.Score?.toFixed(3) ?? "—"}</td>
                      <td>{c.Estimate.toLocaleString()} µUSD</td>
                      <td style={{ color: status(c).color }}>
                        {status(c).text}
                      </td>
                    </tr>
                  ))}
              </tbody>
            </table>
          </div>
          <p>
            {d.Strategy === "priority"
              ? "Priority follows registration order."
              : d.Strategy === "capability"
                ? "Capability matching follows registration order."
                : "Higher scores rank first."}{" "}
            Excluded providers receive no score.
          </p>
        </section>
      )}
    </>
  );
}
