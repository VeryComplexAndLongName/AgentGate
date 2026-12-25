import { useState } from "react";
import {
  Check,
  ChevronDown,
  Copy,
  Pencil,
  Plus,
  Server,
  Terminal,
  X,
} from "lucide-react";
import { checks, size, type Report } from "./resources";

export type Connection = {
  name: string;
  host: string;
  port: number;
  username: string;
  root: string;
  auth: string;
  current?: boolean;
};
const fallback: Connection = {
  name: "AgentGate",
  host: location.hostname,
  port: 22,
  username: "",
  root: "",
  auth: "key",
};
const key = "agentgate:connections";
export function saved() {
  try {
    const list = JSON.parse(localStorage.getItem(key) || "[]");
    return Array.isArray(list) &&
      list.every(
        (c) => typeof c.name === "string" && typeof c.host === "string",
      )
      ? (list as Connection[])
      : [];
  } catch {
    return [] as Connection[];
  }
}
export const current = (list: Connection[]) =>
  list.find((c) => c.current) || fallback;
export function ServerList({
  list,
  active,
  report,
  error,
  owner,
  expanded = true,
  settings = false,
}: {
  list: Connection[];
  active: Connection;
  report?: Report;
  error: string;
  owner: boolean;
  expanded?: boolean;
  settings?: boolean;
}) {
  const [show, setShow] = useState(expanded);
  const status = error
    ? "Unavailable"
    : !report
      ? "Connected"
      : checks(report).some((row) => !row[3])
        ? "Review resources"
        : "Healthy";
  const items = [active, ...list.filter((c) => c.host !== active.host)];
  return (
    <div className="servers">
      {!settings && (
        <button
          className="nav-control"
          aria-expanded={show}
          title="Servers"
          aria-label="Servers"
          onClick={() => setShow(!show)}
        >
          <Server />
          <span>Servers</span>
          <ChevronDown />
        </button>
      )}
      {show &&
        items.map((c) => (
          <div key={c.host} className="entry">
            <a
              href={
                c === active
                  ? "#chat"
                  : "#connect/" + encodeURIComponent(c.host)
              }
              aria-current={c === active ? "true" : undefined}
              aria-label={c.name}
              title={c.name + " / " + c.host}
            >
              <Terminal />
              <span>
                {c.name}
                <small>{c.host}</small>
                {c === active && report && !settings && (
                  <small>
                    CPU{" "}
                    {report.load === null
                      ? "N/A"
                      : ((100 * report.load) / report.cores).toFixed(0) +
                        "%"}{" "}
                    / RAM {size(report.available)}
                    <br />
                    Disk {size(report.free)} / Root{" "}
                    {report.rootOK ? "OK" : "Error"}
                  </small>
                )}
              </span>
            </a>
            {c === active && owner && (
              <a
                href="#resources"
                className="indicator"
                aria-label={status}
                title={status}
              >
                <i
                  className={
                    "dot " +
                    (error
                      ? "offline"
                      : status === "Review resources"
                        ? "warn"
                        : "")
                  }
                />
              </a>
            )}
            {settings && c === active && (
              <span title="Selected server" aria-label="Selected server">
                <Check />
              </span>
            )}
            {settings && owner && (
              <a
                className="icon"
                title={"Edit " + c.name}
                aria-label={"Edit " + c.name}
                href={"#edit/" + encodeURIComponent(c.host)}
              >
                <Pencil />
              </a>
            )}
          </div>
        ))}
      {show && owner && (
        <a href="#deploy" title="Add server" aria-label="Add server">
          <Plus />
          <span>Add server</span>
        </a>
      )}
    </div>
  );
}

function EditorCommand({ command }: { command: string }) {
  const [status, setStatus] = useState("");
  return (
    <div className="row">
      <code className="grow">{command}</code>
      <button
        type="button"
        className="icon"
        title="Copy command"
        aria-label={"Copy " + command}
        onClick={async () => {
          try {
            await navigator.clipboard.writeText(command);
            setStatus("Copied");
          } catch {
            setStatus("Select the command and copy it manually.");
          }
        }}
      >
        <Copy />
      </button>
      {status && <small role="status">{status}</small>}
    </div>
  );
}

export function Wizard({
  list,
  active,
  edit,
  report,
  editor,
  onSave,
}: {
  list: Connection[];
  active: Connection;
  edit?: Connection;
  report?: Report;
  editor?: boolean;
  onSave: (list: Connection[]) => void;
}) {
  const [stage, setStage] = useState(0),
    [error, setError] = useState("");
  const [data, setData] = useState<Connection>(
    edit
      ? {
          ...edit,
          root: edit.root || report?.root || "/srv/agentgate/projects",
        }
      : {
          ...fallback,
          name: "",
          host: "",
          root: "/srv/agentgate/projects",
        },
  );
  const [agents, setAgents] = useState(["Codex"]);
  const [includeEditor, setIncludeEditor] = useState(false);
  const [confirmed, setConfirmed] = useState(false);
  const local = edit === active;
  const editorRoot = local
    ? report?.root || data.root
    : edit?.root || data.root;
  const validRoot = /^\/srv\/[a-zA-Z0-9_-]+(\/[a-zA-Z0-9_-]+)*$/.test(
    editorRoot,
  );
  const extra = includeEditor ? " --with-code-server" : "";
  const forward = "-L 127.0.0.2:8787:127.0.0.1:8787";
  function update(field: keyof Connection, value: string | number) {
    setData({ ...data, [field]: value });
    setError("");
  }
  function check(e: React.FormEvent) {
    e.preventDefault();
    const name = data.name.trim(),
      host = data.host.trim().toLowerCase();
    if (
      !name ||
      (edit !== active && active.name.toLowerCase() === name.toLowerCase()) ||
      list.some(
        (c) =>
          c.host !== edit?.host && c.name.toLowerCase() === name.toLowerCase(),
      )
    )
      return setError("Choose a unique server name.");
    if (
      !/^[a-z0-9][a-z0-9.-]*$/.test(host) ||
      !/^([a-z_][a-z0-9_-]*)$/i.test(data.username) ||
      !/^\/srv\/[a-zA-Z0-9_-]+(\/[a-zA-Z0-9_-]+)*$/.test(data.root) ||
      data.root.split("/").some((part) => part === ".." || part === ".")
    )
      return setError(
        "Check the VM address, SSH username and absolute workspace root.",
      );
    if (
      (edit !== active && host === active.host) ||
      list.some((c) => c.host !== edit?.host && c.host === host)
    )
      return setError("This server is already registered.");
    setData({ ...data, host, name, current: local });
    setStage(1);
  }
  const ssh =
    "ssh -p " +
    data.port +
    " -o PreferredAuthentications=" +
    (data.auth === "key" ? "publickey" : "password") +
    " " +
    data.username +
    "@" +
    data.host;
  return (
    <main className="page content wizard">
      <section className="card">
        <div className="row">
          <h2>{edit ? "Server connection" : "Deploy AgentGate server"}</h2>
          <a href="#settings" className="icon" title="Close" aria-label="Close">
            <X />
          </a>
        </div>
        <ol className="steps">
          {["Connection", "Check", "Plan", "Install", "Result"].map(
            (item, i) => (
              <li key={item} aria-current={stage === i ? "step" : undefined}>
                {item}
              </li>
            ),
          )}
        </ol>
        {stage === 0 ? (
          <>
            {edit && (
              <section>
                <h3>code-server / {edit.name}</h3>
                <p>
                  Target {edit.host} / SSH port {edit.port}
                </p>
                {local && <p>{editor ? "Installed" : "Unavailable"}</p>}
                <p>
                  Run the commands over SSH on this host from the verified
                  AgentGate release directory.
                </p>
                {(!local || !editor) && (
                  <>
                    <h4>Install</h4>
                    <p>
                      Allow 1 GiB free and HTTPS access to GitHub. Use the
                      server's actual workspace root.
                    </p>
                    {validRoot ? (
                      <>
                        <EditorCommand
                          command={
                            "bash install-code-server.sh --check " + editorRoot
                          }
                        />
                        <EditorCommand
                          command={
                            "sudo bash install-code-server.sh --install " +
                            editorRoot
                          }
                        />
                      </>
                    ) : (
                      <p role="alert">
                        Check the workspace root before installation.
                      </p>
                    )}
                  </>
                )}
                {(!local || editor) && (
                  <>
                    <h4>Remove</h4>
                    <p>
                      Save your changes first. Removal stops all editor sessions
                      on this host.
                    </p>
                    <EditorCommand command="sudo bash install-code-server.sh --remove" />
                  </>
                )}
                <p>
                  For VS Code, add this forward to your SSH tunnel and refresh
                  AgentGate.
                </p>
                <EditorCommand command={forward} />
              </section>
            )}
            <form onSubmit={check}>
              <label>
                Server name
                <input
                  value={data.name}
                  maxLength={48}
                  required
                  onChange={(e) => update("name", e.target.value)}
                />
              </label>
              <label>
                Workspace root
                <input
                  value={data.root}
                  required
                  onChange={(e) => update("root", e.target.value)}
                />
              </label>
              <label>
                VM address
                <input
                  value={data.host}
                  required
                  onChange={(e) => update("host", e.target.value)}
                />
              </label>
              <div className="fields">
                <label>
                  SSH port
                  <input
                    type="number"
                    min={1}
                    max={65535}
                    value={data.port}
                    required
                    onChange={(e) => update("port", Number(e.target.value))}
                  />
                </label>
                <label>
                  SSH username
                  <input
                    value={data.username}
                    required
                    onChange={(e) => update("username", e.target.value)}
                  />
                </label>
              </div>
              <label>
                Authentication
                <select
                  value={data.auth}
                  onChange={(e) => update("auth", e.target.value)}
                >
                  <option value="key">SSH key</option>
                  <option value="password">Username and password</option>
                </select>
              </label>
              <p className="note">
                Authenticate in your SSH client. The browser stores connection
                details on this device.
              </p>
              <fieldset>
                <legend>Agents</legend>
                {["Codex", "DeepSeek", "Claude Code"].map((a) => (
                  <label key={a}>
                    <input
                      type="checkbox"
                      checked={agents.includes(a)}
                      onChange={(e) =>
                        setAgents(
                          e.target.checked
                            ? [...agents, a]
                            : agents.filter((v) => v !== a),
                        )
                      }
                    />
                    {a}
                    {a === "Claude Code" ? " / CLI only" : ""}
                  </label>
                ))}
              </fieldset>
              {!edit && (
                <label>
                  <input
                    type="checkbox"
                    checked={includeEditor}
                    onChange={(e) => setIncludeEditor(e.target.checked)}
                  />
                  Install code-server (VS Code in a separate tab)
                </label>
              )}
              <div className="actions">
                <button className="primary">Check</button>
              </div>
            </form>
          </>
        ) : (
          <>
            <p>
              {data.name} / {data.host}
            </p>
            <code>{ssh}</code>
            {stage === 1 && (
              <>
                <h3>Preflight</h3>
                <p>Target {data.host}</p>
                <p>
                  Review the following checks on the target. No SSH commands
                  have run.
                </p>
                <p>
                  Check the target over SSH before installation. Verify its OS,
                  available storage, CPU, RAM and current version.
                </p>
                <code>
                  cat /etc/os-release; uname -m; nproc; free -h; df -h /; test !
                  -x /opt/agentgate/agentgate || /opt/agentgate/agentgate
                  --version
                </code>
                {local && report && <p>Current workspace root {report.root}</p>}
              </>
            )}
            {stage === 2 && (
              <>
                <h3>Installation plan</h3>
                <p>Linux amd64 / systemd / Git / Bubblewrap</p>
                <p>Workspace root {data.root}</p>
                <p>Agents {agents.join(", ") || "None"}</p>
                {includeEditor && (
                  <p>
                    code-server downloads from GitHub on the server. Allow 1 GiB
                    for download and extraction.
                  </p>
                )}
                <p>
                  Codex is a prerequisite for the standard package. DeepSeek and
                  Claude Code require separate installation.
                </p>
                <p>
                  Allow space for the archive, unpacked files, dependencies and
                  rollback. Check the release manifest and SHA-256 files.
                </p>
                <a
                  href="https://github.com/VeryComplexAndLongName/AgentGate/blob/main/docs/linux.md"
                  target="_blank"
                  rel="noreferrer"
                >
                  Linux deployment guide
                </a>
              </>
            )}
            {stage === 3 && (
              <>
                <h3>Administrator steps</h3>
                <progress
                  aria-label="Deployment checklist"
                  value={confirmed ? 3 : 2}
                  max={3}
                />
                <p>Complete these steps in your SSH terminal.</p>
                <p>
                  Transfer the checked Linux package and verify its checksum.
                  Extract it and run the preflight from the package directory.
                </p>
                <code>
                  bash install-linux.sh --check {data.root}
                  {extra}
                </code>
                <p>
                  For a fresh deployment, review the paths and install as
                  administrator. For an existing installation, stop jobs, back
                  up data and use the upgrade procedure.
                </p>
                <code>
                  sudo bash install-linux.sh --install {data.root}
                  {extra}
                </code>
                <p>Verify the server before saving the connection.</p>
                <code>curl -fsS http://127.0.0.1:8787/api/v1/health</code>
                <label>
                  <input
                    type="checkbox"
                    checked={confirmed}
                    onChange={(e) => setConfirmed(e.target.checked)}
                  />
                  I checked the target and verified the server response.
                </label>
              </>
            )}
            {stage === 4 && (
              <>
                <h3>Connection saved</h3>
                <code>
                  {ssh.replace(
                    "ssh ",
                    "ssh -N -L 127.0.0.1:8787:127.0.0.1:8787 " +
                      (includeEditor ? forward + " " : ""),
                  )}
                </code>
                <p>
                  Forward the server to a dedicated loopback address in your SSH
                  client. Sign in on that server.
                </p>
                <a href="#settings">Server settings</a>
              </>
            )}
            {stage < 4 && (
              <div className="actions">
                <button onClick={() => setStage(stage - 1)}>Back</button>
                <button
                  className="primary"
                  disabled={stage === 3 && !confirmed}
                  onClick={() => {
                    if (stage === 3 || (edit && stage === 1)) {
                      const next = [
                        ...list.filter((c) => c.host !== edit?.host),
                        data,
                      ];
                      try {
                        localStorage.setItem(key, JSON.stringify(next));
                        onSave(next);
                        setStage(4);
                      } catch {
                        setError("Cannot save this connection on this device.");
                      }
                    } else setStage(stage + 1);
                  }}
                >
                  {stage === 3 || (edit && stage === 1)
                    ? "Save connection"
                    : "Continue"}
                </button>
              </div>
            )}
          </>
        )}
        {error && <p role="alert">{error}</p>}
      </section>
    </main>
  );
}
