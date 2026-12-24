import { useState } from "react";
import { RefreshCw, X } from "lucide-react";
import { request, message, send, type Workspace } from "./api";
import { useVisibleRefresh } from "./useVisibleRefresh";

export type Report = {
  platform: string;
  arch: string;
  os: string;
  root: string;
  rootOK: boolean;
  cores: number;
  load: number | null;
  available: number;
  memory: number;
  free: number;
  checked: number;
  tools: Record<string, boolean>;
};
export const ready = (r?: Report) =>
  !!(
    r?.tools["OpenSpec CLI"] &&
    r.tools["Workbench CLI"] &&
    r.tools["Node.js"] &&
    r.tools["Bubblewrap"]
  );
export const size = (n: number) =>
  n ? (n / 2 ** 30).toFixed(2) + " GiB" : "Unavailable";
export const profiles = [
  {
    name: "CLI and diagnostics",
    cores: 1,
    ram: 2,
    free: 0.5,
    load: 90,
    reserve: 0.4,
  },
  {
    name: "One agent run",
    cores: 2,
    ram: 4,
    free: 2.5,
    load: 85,
    reserve: 1.8,
  },
  {
    name: "Two concurrent runs",
    cores: 4,
    ram: 8,
    free: 5,
    load: 80,
    reserve: 3.6,
  },
];
const missing = (r: Report) =>
  ["OpenSpec CLI", "Workbench CLI", "Node.js", "npm"].filter(
    (n) => !r.tools[n],
  );
export function checks(r: Report, profile = 1) {
  const p = profiles[profile];
  const disk = p.reserve + missing(r).length * 0.35;
  const cpu = r.load === null ? null : (100 * r.load) / r.cores;
  return [
    ["Workspace root", "Accessible", r.root || "Not configured", r.rootOK],
    [
      "CPU",
      p.cores + " cores / < " + p.load + "% load",
      r.cores +
        " cores / " +
        (cpu === null ? "Unavailable" : cpu.toFixed(0) + "%"),
      cpu !== null && cpu < p.load && r.cores >= p.cores,
    ],
    [
      "RAM",
      p.ram + " GiB / " + p.free + " GiB available",
      size(r.memory) + " / " + size(r.available),
      r.memory >= p.ram * 2 ** 30 && r.available >= p.free * 2 ** 30,
    ],
    [
      "Disk",
      disk.toFixed(2) + " GiB free",
      size(r.free),
      r.free >= disk * 2 ** 30,
    ],
  ] as const;
}
export function Notice({
  id,
  title,
  children,
}: {
  id: string;
  title: string;
  children: React.ReactNode;
}) {
  return (
    <section className="card notice">
      <h3>
        {title}{" "}
        <a className="message-id" href={"#help/" + id}>
          {id}
        </a>
      </h3>
      {children}
    </section>
  );
}
export function Health({ report, error }: { report?: Report; error: string }) {
  const [profile, setProfile] = useState(0);
  if (error || !report)
    return (
      <Notice id="AG-SRV-001" title="Server health">
        <p>{error || "Checking server..."}</p>
      </Notice>
    );
  const rows = checks(report, profile);
  const ok = rows.every((row) => row[3]);
  const p = profiles[profile];
  return (
    <div className="layout page">
      <div className="stack">
        <section className="card">
          <h2>Server health</h2>
          <p className="note">
            Checked {new Date(report.checked).toLocaleTimeString()} / Automatic
            refresh every 60 seconds
          </p>
          <label>
            Profile
            <select
              value={profile}
              onChange={(e) => setProfile(Number(e.target.value))}
            >
              {profiles.map((p, i) => (
                <option value={i} key={p.name}>
                  {p.name}
                </option>
              ))}
            </select>
          </label>
          <div className="metrics">
            <table>
              <thead>
                <tr>
                  <th>Resource</th>
                  <th>Required</th>
                  <th>Detected</th>
                  <th>Status</th>
                </tr>
              </thead>
              <tbody>
                {rows.map(([name, need, current, ok]) => (
                  <tr key={name}>
                    <th scope="row">{name}</th>
                    <td>{need}</td>
                    <td>{current}</td>
                    <td className={ok ? "ready" : "warning"}>
                      {ok ? "Ready" : "Check"}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          {profile === 2 && (
            <p className="note">
              Planning estimate only. This server runs one coding turn at a
              time.
            </p>
          )}
        </section>
        {!ok ? (
          <Notice
            id="AG-SRV-002"
            title="Insufficient resources or missing readings"
          >
            Review the highlighted rows and check again.
          </Notice>
        ) : ready(report) ? (
          <Notice id="AG-SRV-003" title="OpenSpec Workbench detected">
            Select a project in Workspaces to check its configuration.
          </Notice>
        ) : (
          <Notice id="AG-SRV-004" title="Software missing">
            <a className="link" href="#install">
              Install OpenSpec Workbench
            </a>
          </Notice>
        )}
        <section className="card">
          <h2>Software</h2>
          {Object.entries(report.tools).map(([name, value]) => (
            <div key={name} className="row line">
              <span>{name}</span>
              <span className={value ? "ready" : "warning"}>
                {value ? "Detected" : "Missing"}
              </span>
            </div>
          ))}
        </section>
      </div>
      <div className="stack">
        <section className="card">
          <h2>Disk estimate</h2>
          <p>Reserve {p.reserve} GiB</p>
          <p>
            Missing packages {missing(report).length} /{" "}
            {(missing(report).length * 0.35).toFixed(2)} GiB including archives
            and extraction
          </p>
          <p className="note">
            Approximate figures. Versions, builds and repositories can require
            more space.
          </p>
        </section>
        <section className="card">
          <h2>Platform</h2>
          <p>
            {report.os} / {report.arch}
          </p>
          <p>1-minute load / logical CPUs</p>
          <a className="link" href="#agents">
            Installed agents
          </a>
        </section>
        <section className="card">
          <h2>Connection</h2>
          <p>Private loopback / SSH forwarding</p>
          <a className="link" href="#settings">
            Server settings
          </a>
        </section>
      </div>
    </div>
  );
}

type Check = {
  state: "missing" | "invalid" | "ready";
  changes: string[];
  harness: boolean;
  author?: string;
  agents?: string[];
};
type Result = {
  project: Check;
  branch: string;
  head: string;
  notice?: string;
  error?: string;
};
export function Project({ workspace: w }: { workspace: Workspace }) {
  const [result, setResult] = useState<Result>(),
    [error, setError] = useState(""),
    [busy, setBusy] = useState(false),
    [agent, setAgent] = useState("codex"),
    [change, setChange] = useState(""),
    [note, setNote] = useState("");
  const path = "workspaces/" + w.id + "/openspec";
  const project = result?.project;
  async function refresh() {
    if (busy) return;
    try {
      const data = await request<Result>(path);
      setResult(data);
      setError("");
    } catch (e) {
      setError(message(e));
    }
  }
  useVisibleRefresh(
    () => (result?.notice ? Promise.resolve() : refresh()),
    60000,
  );
  const agents = project?.agents || [];
  const provider = agents.includes(agent) ? agent : agents[0];
  const selected = project?.changes.includes(change)
    ? change
    : project?.changes[0];
  async function execute(action: string) {
    if (!result || busy) return;
    if (
      !confirm(
        action +
          " / " +
          w.path +
          " / " +
          result.branch +
          "\n" +
          (action === "init"
            ? "Create OpenSpec files in this checkout?"
            : action === "plan"
              ? "Send the planning documents and your note for " +
                selected +
                " to " +
                provider +
                " for a paid plan preview? The checkout stays read-only."
              : "Run the isolated project check?"),
      )
    )
      return;
    setBusy(true);
    try {
      const next = await send<Result>(path, {
        action,
        ...(action === "plan"
          ? { agent: provider, change: selected, note }
          : {}),
        confirm: true,
        branch: result.branch,
        head: result.head,
      });
      setResult(next);
      setError(next.error || "");
    } catch (e) {
      setError(message(e));
    } finally {
      setBusy(false);
    }
  }
  return (
    <main>
      <section className="hero">
        <div className="page intro">
          <div>
            <div className="tag">Workspaces / {w.path.split("/").pop()}</div>
            <h1>OpenSpec</h1>
            <p>
              Specifications, changes and tasks for the selected repository.
            </p>
            <a className="link" href="#workspaces">
              Workspaces
            </a>
          </div>
          <img className="art" src="/network.svg" alt="" />
        </div>
      </section>
      <div className="page layout">
        <div className="stack">
          <section className="card">
            <div className="row">
              <h2>OpenSpec</h2>
              <button
                className="icon"
                aria-label="Refresh project"
                title="Refresh project"
                disabled={busy}
                onClick={refresh}
              >
                <RefreshCw />
              </button>
            </div>
            <code>{w.path}</code>
          </section>
          {error && (
            <Notice id="AG-OSP-002" title="Diagnostics">
              {error}
            </Notice>
          )}
          {!project ? (
            <p>Checking project...</p>
          ) : project.state === "missing" ? (
            <Notice id="AG-OSP-001" title="OpenSpec has not been initialized">
              <button
                className="primary"
                disabled={busy}
                onClick={() => execute("init")}
              >
                Initialize OpenSpec
              </button>
            </Notice>
          ) : project.state === "invalid" ? (
            <Notice id="AG-OSP-002" title="Configuration check failed">
              Check the project directories and harness file.
            </Notice>
          ) : (
            <Notice id="AG-OSP-003" title="Project structure detected">
              <button disabled={busy} onClick={() => execute("validate")}>
                Validate specifications
              </button>
            </Notice>
          )}
          {busy && <p role="status">Running project check...</p>}
          {result?.notice && <pre>{result.notice}</pre>}
          {project?.state === "ready" && (
            <section className="card">
              <h2>Active changes</h2>
              {project.changes.length ? (
                project.changes.map((c) => (
                  <div className="row line" key={c}>
                    <code>{c}</code>
                    <a className="link" href={"#chat/new-" + w.id}>
                      Open in chat
                    </a>
                  </div>
                ))
              ) : (
                <p>No active changes.</p>
              )}
            </section>
          )}
        </div>
        <div className="stack">
          <section className="card">
            <h2>Repository</h2>
            <code>{w.path}</code>
            <p>Branch {result?.branch}</p>
            <p>Git author {project?.author || "Not configured"}</p>
            <p>
              {project?.harness ? "Harness detected" : "No harness detected"}
            </p>
          </section>
          <section className="card">
            <h2>Worker access</h2>
            <p>Isolated project mount /project</p>
            <p>Sibling projects and host credentials are outside the worker.</p>
          </section>
          <section className="card">
            <h2>Workbench</h2>
            {project?.state === "ready" && selected && (
              <div className="stack">
                <label>
                  Change
                  <select
                    value={selected}
                    disabled={busy}
                    onChange={(e) => setChange(e.target.value)}
                  >
                    {project.changes.map((name) => (
                      <option key={name}>{name}</option>
                    ))}
                  </select>
                </label>
                <label>
                  Planning agent
                  <select
                    value={provider || ""}
                    disabled={busy || !provider}
                    onChange={(e) => setAgent(e.target.value)}
                  >
                    {!provider && <option value="">No configured agent</option>}
                    {agents.includes("codex") && (
                      <option value="codex">Codex</option>
                    )}
                    {agents.includes("deepseek") && (
                      <option value="deepseek">DeepSeek</option>
                    )}
                  </select>
                </label>
                <label>
                  Plan note
                  <textarea
                    value={note}
                    maxLength={4000}
                    disabled={busy}
                    onChange={(e) => setNote(e.target.value)}
                  />
                </label>
                {!provider && <a href="#agents">Configure a planning agent</a>}
                {!project.author && (
                  <p>Set the local Git name and email first.</p>
                )}
                <button
                  disabled={
                    busy ||
                    !provider ||
                    !project.author ||
                    !note.trim() ||
                    new TextEncoder().encode(note).length > 4000
                  }
                  onClick={() => execute("plan")}
                >
                  Preview plan update
                </button>
              </div>
            )}
            <button
              disabled={busy || project?.state !== "ready"}
              onClick={() => execute("diagnose")}
            >
              Diagnostics
            </button>
            {project?.harness && (
              <button disabled={busy} onClick={() => execute("prepare")}>
                Prepare run
              </button>
            )}
            <a href="#tasks" className="link">
              Server tasks
            </a>
          </section>
        </div>
      </div>
    </main>
  );
}

export function Instruction() {
  const command = "bash install-workbench.sh --check";
  return (
    <main className="page content">
      <section className="card">
        <div className="row">
          <h2>Install OpenSpec Workbench</h2>
          <a
            href="#resources"
            title="Close"
            aria-label="Close"
            className="icon"
          >
            <X />
          </a>
        </div>
        <p>
          Use the administrator terminal on the server. Verify the package
          versions, storage, permissions and Node.js first.
        </p>
        <code>{command}</code>
        <p>
          After successful preflight, install from the verified Linux release
          package.
        </p>
        <code>sudo bash install-workbench.sh --install</code>
        <p className="note">
          Return and check the server or project after running the command.
        </p>
        <a href="#resources" className="link">
          Resources
        </a>
      </section>
    </main>
  );
}
