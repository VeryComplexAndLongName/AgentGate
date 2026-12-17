import { useEffect, useRef, useState, type FormEvent } from "react";
import { createRoot } from "react-dom/client";
import {
  ArrowRight,
  Check,
  Folder,
  FolderPlus,
  GitBranch,
  Moon,
  Plus,
  RefreshCw,
  Server,
  Sun,
  Terminal,
  Trash2,
  X,
} from "lucide-react";
import "./style.css";

type Workspace = { id: number; path: string; agent: string };
type Agent = { id: string; name: string; available: boolean };
type Health = { platform: string; arch: string };
type Catalog = { agents: Agent[]; workspaces: Workspace[]; health: Health };
type Action = { kind: "add" } | { kind: "forget"; workspace: Workspace };

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch("/api/v1/" + path, init);
  if (!res.ok)
    throw new Error((await res.json()).error || "Unexpected server response.");
  return res.status === 204 ? (undefined as T) : res.json();
}
const message = (e: unknown) =>
  e instanceof Error ? e.message : "Server unavailable.";
const label = (path: string) => path.split(/[\\/]/).pop() || path;

function WorkspaceDialog({
  action,
  catalog,
  close,
  refresh,
}: {
  action: Action;
  catalog: Catalog;
  close: () => void;
  refresh: () => Promise<void>;
}) {
  const dialog = useRef<HTMLDialogElement>(null);
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);
  const add = action.kind === "add";
  useEffect(() => {
    dialog.current?.showModal();
  }, []);
  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const fields = new FormData(e.currentTarget);
    setSaving(true);
    try {
      if (action.kind === "add")
        await request("workspaces", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify(Object.fromEntries(fields)),
        });
      else
        await request("workspaces/" + action.workspace.id, {
          method: "DELETE",
        });
      close();
      await refresh();
    } catch (e) {
      setError(message(e));
      setSaving(false);
    }
  }
  return (
    <dialog ref={dialog} onCancel={close} aria-labelledby="modal-heading">
      <form onSubmit={submit}>
        <div className="row">
          <h2 id="modal-heading">
            {add ? "Add workspace" : "Forget workspace?"}
          </h2>
          <button
            type="button"
            className="icon"
            aria-label="Close"
            title="Close"
            onClick={close}
          >
            <X />
          </button>
        </div>
        {action.kind === "add" ? (
          <>
            <label>
              Directory on the server
              <input
                required
                autoFocus
                name="path"
                autoComplete="off"
                placeholder={
                  catalog.health.platform === "windows"
                    ? "C:\\Projects\\app"
                    : "/home/user/projects/app"
                }
              />
            </label>
            <p>
              Use an existing absolute path. AgentGate keeps your files in
              place.
            </p>
            <label>
              Preferred agent
              <select name="agent">
                {catalog.agents.map((a) => (
                  <option key={a.id} value={a.id}>
                    {a.name}
                    {a.available ? "" : " (not found)"}
                  </option>
                ))}
              </select>
            </label>
          </>
        ) : (
          <p>
            Remove <strong>{action.workspace.path}</strong> from this list? All
            files will stay on disk.
          </p>
        )}
        {error && <p role="alert">{error}</p>}
        <div className="actions">
          <button type="button" onClick={close}>
            Cancel
          </button>
          <button className={add ? "primary" : "danger"} disabled={saving}>
            {add ? <Plus /> : <Trash2 />}
            {add ? "Add workspace" : "Forget"}
          </button>
        </div>
      </form>
    </dialog>
  );
}

function App() {
  const [dark, setDark] = useState(() => {
    try {
      return localStorage.getItem("theme") === "dark";
    } catch {
      return false;
    }
  });
  const [data, setData] = useState<Catalog>();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [action, setAction] = useState<Action>();
  const [agentsView, setAgentsView] = useState(location.hash === "#agents");
  async function refresh() {
    setBusy(true);
    try {
      const [health, agents, workspaces] = await Promise.all([
        request<Health>("health"),
        request<Agent[]>("agents"),
        request<Workspace[]>("workspaces"),
      ]);
      setData({ health, agents, workspaces });
      setError("");
    } catch (e) {
      setError(message(e));
    } finally {
      setBusy(false);
    }
  }
  useEffect(() => {
    void refresh();
    const change = () => setAgentsView(location.hash === "#agents");
    window.addEventListener("hashchange", change);
    return () => window.removeEventListener("hashchange", change);
  }, []);
  useEffect(() => {
    document.documentElement.classList.toggle("dark-side", dark);
    try {
      localStorage.setItem("theme", dark ? "dark" : "light");
    } catch {
      /* Private browsing */
    }
  }, [dark]);
  const theme = dark ? "Use light theme" : "Use dark theme";
  const count = data?.agents.filter((a) => a.available).length;
  return (
    <>
      <header>
        <div className="page bar">
          <a className="brand" href="#workspaces">
            <img src="/mark.svg" alt="" width="30" height="30" />
            AgentGate Workbench
          </a>
          <nav aria-label="Main">
            <a
              aria-current={!agentsView ? "page" : undefined}
              href="#workspaces"
            >
              Workspaces
            </a>
            <a aria-current={agentsView ? "page" : undefined} href="#agents">
              Agents
            </a>
          </nav>
          <a
            className="github"
            href="https://github.com/VeryComplexAndLongName/AgentGate"
          >
            <GitBranch />
            GitHub
          </a>
          <button
            className="icon theme"
            onClick={() => setDark(!dark)}
            title={theme}
            aria-label={theme}
          >
            {dark ? <Sun /> : <Moon />}
          </button>
        </div>
      </header>
      <main>
        <section className="hero">
          <div className="page intro">
            <div>
              <div className="tag">
                <Server />
                Local server
              </div>
              <h1>
                {agentsView ? (
                  <>
                    Coding <strong>agents</strong>
                  </>
                ) : (
                  <>
                    Project <strong>workspaces</strong>
                  </>
                )}
              </h1>
              <p>
                {agentsView
                  ? "Check which command line tools the server can find."
                  : "Register a project directory and choose its preferred coding agent."}
              </p>
              {agentsView ? (
                <a className="link" href="#workspaces">
                  View workspaces <ArrowRight />
                </a>
              ) : (
                <button
                  className="primary"
                  disabled={!data || busy || !!error}
                  onClick={() => setAction({ kind: "add" })}
                >
                  <Plus />
                  Add workspace
                </button>
              )}
            </div>
            <img className="art" src="/network.svg" alt="" />
          </div>
        </section>
        <div className="page content">
          <div className="row">
            <h2>
              {agentsView ? "Agent discovery" : "Registered folders"}{" "}
              <span className="number">
                {data &&
                  (agentsView ? data.agents.length : data.workspaces.length)}
              </span>
            </h2>
            <button
              className="icon"
              title="Refresh catalog"
              aria-label="Refresh catalog"
              disabled={busy}
              onClick={refresh}
            >
              <RefreshCw />
            </button>
          </div>
          {error ? (
            <p role="alert">{error} Refresh to retry.</p>
          ) : !data ? (
            <p role="status">Reading catalog...</p>
          ) : agentsView ? (
            <>
              <ul>
                {data.agents.map((a) => (
                  <li key={a.id}>
                    <span className="tile">
                      <Terminal />
                    </span>
                    <div className="grow">
                      <strong>{a.name}</strong>
                      <code>{a.id}</code>
                    </div>
                    <span className={a.available ? "ready" : "muted"}>
                      {a.available ? (
                        <>
                          <Check />
                          On PATH
                        </>
                      ) : (
                        "Not found"
                      )}
                    </span>
                  </li>
                ))}
              </ul>
              <p className="note">
                Discovery checks the server PATH only. It never launches a CLI
                or reads your account. Restart the server after changing its
                PATH.
              </p>
            </>
          ) : data.workspaces.length ? (
            <ul>
              {data.workspaces.map((w) => (
                <li key={w.id}>
                  <span className="tile">
                    <Folder />
                  </span>
                  <div className="grow">
                    <strong>{label(w.path)}</strong>
                    <code>{w.path}</code>
                  </div>
                  <span className="agent">
                    {data.agents.find((a) => a.id === w.agent)?.name}
                  </span>
                  <button
                    className="icon"
                    title="Forget workspace"
                    aria-label={"Forget " + label(w.path)}
                    disabled={busy}
                    onClick={() => setAction({ kind: "forget", workspace: w })}
                  >
                    <Trash2 />
                  </button>
                </li>
              ))}
            </ul>
          ) : (
            <div className="empty">
              <FolderPlus />
              <h3>No workspaces yet</h3>
              <p>Add a folder to keep its path and agent preference here.</p>
            </div>
          )}
          {data && !error && (
            <div className="meta">
              <span>
                <span className="dot" />
                Connected to {data.health.platform} / {data.health.arch}
              </span>
              <a href="#agents">
                {count} of {data.agents.length} agents found <ArrowRight />
              </a>
            </div>
          )}
        </div>
      </main>
      {action && data && (
        <WorkspaceDialog
          action={action}
          catalog={data}
          close={() => setAction(undefined)}
          refresh={refresh}
        />
      )}
    </>
  );
}
createRoot(document.getElementById("root")!).render(<App />);
