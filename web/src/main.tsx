import { EditorButton, EditorTrust } from "./editor";
import { Settings } from "./settings";
import { GitButton } from "./git";
import { useEffect, useRef, useState, type FormEvent } from "react";
import { createRoot } from "react-dom/client";
import {
  ArrowRight,
  Check,
  Folder,
  FolderPlus,
  LogOut,
  KeyRound,
  ListChecks,
  UsersRound,
  PanelLeftClose,
  PanelLeftOpen,
  Settings as Gear,
  MessageSquare,
  HelpCircle,
  Moon,
  Plus,
  RefreshCw,
  Sun,
  Terminal,
  Trash2,
  X,
} from "lucide-react";
import "./style.css";

import {
  request,
  message,
  label,
  send,
  type Workspace,
  type User,
} from "./api";
import { Users, Credentials } from "./access";
import { AgentAccount, Chat } from "./chat";
import "./remote.css";
import { CloneRepository } from "./clone";
import { useVisibleRefresh } from "./useVisibleRefresh";
import { Tasks } from "./tasks";
import "./tasks.css";
import { ServerList, Wizard, saved, current } from "./servers";
import {
  Health as Resources,
  Project,
  Instruction,
  ready,
  type Report,
} from "./resources";
import { Help } from "./help";
import "./workbench.css";
type Agent = { id: string; name: string; available: boolean };
type Health = {
  editor?: boolean;
  platform: string;
  arch: string;
  version: string;
  build: string;
};
type Catalog = { agents: Agent[]; workspaces: Workspace[]; health: Health };
type Action = { kind: "add" } | { kind: "forget"; workspace: Workspace };

function WorkspaceDialog({
  developer,
  action,
  catalog,
  close,
  refresh,
}: {
  developer?: boolean;
  action: Action;
  catalog: Catalog;
  close: () => void;
  refresh: () => Promise<void>;
}) {
  const dialog = useRef<HTMLDialogElement>(null);
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);
  const [folders, setFolders] = useState<{ root: string; folders: string[] }>();
  const add = action.kind === "add";
  useEffect(() => {
    dialog.current?.showModal();
    if (add && !developer)
      request<{ root: string; folders: string[] }>("folders")
        .then(setFolders)
        .catch((e) => setError(message(e)));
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
      if (add) location.hash = "workspaces";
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
        {add && developer ? (
          <>
            <label>
              Workspace name
              <input
                name="path"
                autoFocus
                required
                autoComplete="off"
                maxLength={120}
                placeholder="my-project"
              />
            </label>
            <input type="hidden" name="agent" value="deepseek" />
            <p>Creates a private project folder for Codex and DeepSeek.</p>
          </>
        ) : action.kind === "add" ? (
          <>
            <label>
              Directory on the server
              <input
                required
                autoFocus
                name="path"
                list="folders"
                autoComplete="off"
                placeholder={folders?.root || "Absolute path"}
              />
            </label>
            <p>
              <datalist id="folders">
                {folders?.folders.map((path) => (
                  <option key={path} value={path} />
                ))}
              </datalist>
              Choose an existing folder{" "}
              {folders?.root && "under " + folders.root}.
            </p>
            <label>
              Preferred agent
              <select name="agent">
                {catalog.agents
                  .filter((a) => a.id !== "deepseek")
                  .map((a) => (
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
            Remove <strong>{action.workspace.path}</strong> and its chat
            history? All files will stay on disk.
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
  const [session, setSession] = useState<{ user?: User; setup?: boolean }>(),
    [error, setError] = useState("");
  useEffect(() => {
    const reset = () => setSession({});
    window.addEventListener("signed-out", reset);
    request<{ user?: User; setup?: boolean }>("auth/me")
      .then(setSession)
      .catch((e) => setError(message(e)));
    return () => window.removeEventListener("signed-out", reset);
  }, []);
  if (session?.user)
    return <Workbench user={session.user} logout={() => setSession({})} />;
  const mode = session?.setup ? "setup" : "login";
  return (
    <main className="welcome">
      <div>
        <div className="brand">
          <img src="/mark.svg" alt="" width="34" />
          AgentGate Workbench
        </div>
        {error ? (
          <p role="alert">{error}</p>
        ) : session ? (
          <Credentials
            mode={mode}
            done={async (fields) => {
              setSession({
                user: await send<User>(
                  "auth/" + mode,
                  Object.fromEntries(fields),
                ),
              });
            }}
          />
        ) : (
          <p>Connecting...</p>
        )}
      </div>
    </main>
  );
}
function Workbench({ user, logout }: { user: User; logout: () => void }) {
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
  const [route, setRoute] = useState(location.hash);
  const [collapsed, setCollapsed] = useState(false);
  const [page, id] = route.slice(1).split("/");

  const coding = user.owner || user.developer;
  const chatView = coding && page === "chat";
  const [list, setList] = useState(() => (user.owner ? saved() : []));
  const active = current(list);
  const [report, setReport] = useState<Report>();
  const [healthError, setHealthError] = useState("");
  const [lastChat, setLastChat] = useState("");
  const [limit, setLimit] = useState(12);
  const [destination, setDestination] = useState("");
  const [activeTasks, setActiveTasks] = useState<number>();
  const tasks = activeTasks ?? 0;
  const availableAgents = data?.agents.filter(
    (agent) => agent.available,
  ).length;
  const project = data?.workspaces.find((w) => w.id === Number(id));

  const [mobile, setMobile] = useState(false);
  const showWork =
    !page || page === "workspaces" || page === "chat" || page === "tasks";
  const chatRoute = chatView ? id || "" : lastChat;
  const panel =
    page === "tasks" && coding
      ? "tasks"
      : page === "workspaces" ||
          !coding ||
          (!data?.workspaces.some((w) => w.agent !== "claude") && !page)
        ? "workspaces"
        : "";
  const connection = {
    list,
    active,
    report,
    error: healthError || error,
    owner: user.owner,
  };
  const [checking, setChecking] = useState(false);
  async function monitor() {
    if (!user.owner || checking) return;
    setChecking(true);
    try {
      const r = await request<Report>("resources");
      if (!r?.tools) throw Error("Server monitoring unavailable.");
      setReport(r);
      setHealthError("");
    } catch (e) {
      setHealthError(message(e));
    } finally {
      setChecking(false);
    }
  }
  useVisibleRefresh(monitor, 60000);
  useVisibleRefresh(async () => {
    if (!coding) return;
    try {
      const data = await request<{ active: number[] }>("tasks?status=running");
      setActiveTasks(data.active.length);
    } catch {
      setActiveTasks(undefined);
    }
  }, 4000);
  useEffect(() => {
    if (chatView) setLastChat(id || "");
    setMobile(false);
  }, [route]);
  const { owner } = user;
  const catalogRead = useRef(0);
  async function refresh(background = false) {
    const read = ++catalogRead.current;
    if (!background) setBusy(true);
    try {
      const [health, agents, workspaces] = await Promise.all([
        request<Health>("health"),
        request<Agent[]>("agents"),
        request<Workspace[]>("workspaces"),
      ]);
      if (read !== catalogRead.current) return;
      setData({ health, agents, workspaces });
      setError("");
    } catch (e) {
      if (read === catalogRead.current && (!background || !data))
        setError(message(e));
    } finally {
      if (read === catalogRead.current) setBusy(false);
    }
  }
  useVisibleRefresh(async () => {
    if (!busy) await refresh(true);
  }, 30000);
  useEffect(() => {
    const change = () => setRoute(location.hash);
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

  return (
    <div
      className={
        "shell workbench" +
        (collapsed ? " collapsed" : "") +
        (mobile ? " mobile-open" : "")
      }
    >
      <header>
        <div className="page bar">
          <a className="brand" href="#chat">
            <img src="/mark.svg" alt="" width="30" height="30" />
            AgentGate Workbench
          </a>
          {data?.health.version && (
            <span
              className="server-build"
              title={`Server version ${data.health.version}, build ${data.health.build}`}
            >
              v{data.health.version} / build {data.health.build}
            </span>
          )}
          <div className="tools">
            <button
              className="icon"
              title={"Change password for " + user.name}
              aria-label="Change password"
              onClick={() => (location.hash = "password")}
            >
              <KeyRound />
            </button>
            <button
              className="icon"
              title="Sign out"
              aria-label="Sign out"
              onClick={() =>
                send("auth/logout")
                  .then(logout)
                  .catch((e) => setError(message(e)))
              }
            >
              <LogOut />
            </button>
            <button
              className="icon theme"
              onClick={() => setDark(!dark)}
              title={theme}
              aria-label={theme}
            >
              {dark ? <Sun /> : <Moon />}
            </button>
          </div>
        </div>
      </header>
      <nav aria-label="Main">
        <button
          className="icon collapse"
          type="button"
          aria-expanded={!collapsed}
          aria-label={collapsed ? "Expand menu" : "Collapse menu"}
          title={collapsed ? "Expand menu" : "Collapse menu"}
          onClick={() => setCollapsed(!collapsed)}
        >
          {collapsed ? <PanelLeftOpen /> : <PanelLeftClose />}
        </button>
        <button
          className="icon mobile-toggle"
          aria-label={mobile ? "Close menu" : "Open menu"}
          title={mobile ? "Close menu" : "Open menu"}
          aria-expanded={mobile}
          onClick={() => setMobile(!mobile)}
        >
          {mobile ? <X /> : <PanelLeftOpen />}
        </button>
        <ServerList {...connection} />
        <div className="nav-separator" />
        {coding && (
          <a href="#tasks" aria-label="All tasks" title="All tasks">
            <ListChecks />
            <span>
              All tasks<small>{tasks} active</small>
            </span>
          </a>
        )}
        {owner && (
          <a href="#users" aria-label="Users" title="Users">
            <UsersRound />
            <span>Users</span>
          </a>
        )}
        <a href="#agents" title="Agents" aria-label="Agents">
          <Terminal />
          <span>Agents</span>
        </a>
        {coding && (
          <a
            href="#settings"
            aria-label="Settings"
            title="Settings"
            aria-current={page === "settings" ? "page" : undefined}
          >
            <Gear />
            <span>Settings</span>
          </a>
        )}
        <a
          href="#help"
          aria-label="Help"
          title="Help"
          aria-current={page === "help" ? "page" : undefined}
        >
          <HelpCircle />
          <span>Help</span>
        </a>
      </nav>
      <div className="canvas">
        {(showWork || page === "resources" || page === "repository") && (
          <div
            className="page server-tabs"
            role="navigation"
            aria-label="Server views"
          >
            <a
              href="#chat"
              aria-current={page !== "resources" ? "page" : undefined}
            >
              Workspace
            </a>
            {owner && (
              <a
                href="#resources"
                aria-current={page === "resources" ? "page" : undefined}
              >
                Resources
              </a>
            )}
            <code>{active.host}</code>
            {owner && (
              <a
                href="#resources"
                title={healthError || "Check server health"}
                aria-label="Server health"
              >
                <span
                  className={
                    "dot " +
                    (healthError ? "offline" : report?.rootOK ? "" : "warn")
                  }
                />
              </a>
            )}
          </div>
        )}
        {page === "help" ? (
          <Help id={id} />
        ) : page === "resources" && owner ? (
          <main>
            <section className="hero">
              <div className="page intro">
                <div>
                  <div className="tag">
                    Server settings / {active.name} / {active.host}
                  </div>
                  <h1>OpenSpec Workbench readiness</h1>
                  <p>VM resources and tools available to the server worker.</p>
                  <div className="workspace-actions">
                    <button
                      className="primary"
                      onClick={monitor}
                      disabled={checking}
                    >
                      <RefreshCw />
                      Check
                    </button>
                    <a className="link" href="#deploy">
                      Deploy AgentGate server
                    </a>
                  </div>
                </div>
                <img className="art" src="/network.svg" alt="" />
              </div>
            </section>
            <Resources report={report} error={healthError} />
          </main>
        ) : owner && page === "repository" && project && ready(report) ? (
          <Project
            workspace={project}
            key={project.id}
            report={report}
            editor={data?.health.editor}
          />
        ) : owner && page === "install" ? (
          <Instruction />
        ) : owner && ["deploy", "edit", "connect"].includes(page) ? (
          <Wizard
            key={route}
            {...connection}
            edit={
              page === "deploy"
                ? undefined
                : [active, ...list].find(
                    (c) => encodeURIComponent(c.host) === id,
                  )
            }
            editor={data?.health.editor}
            onSave={setList}
          />
        ) : page === "settings" && coding ? (
          <main>
            <section className="hero">
              <div className="page intro">
                <div>
                  <div className="tag">AgentGate</div>
                  <h1>Settings</h1>
                  <p>Server connections and account preferences.</p>
                </div>
                <img className="art" src="/network.svg" alt="" />
              </div>
            </section>
            <div className="page layout">
              <div className="stack">
                <section className="card">
                  <h2>Server settings</h2>
                  <div className="row">
                    <label>
                      Server
                      <select
                        value={active.host}
                        onChange={(e) =>
                          (location.hash =
                            "connect/" + encodeURIComponent(e.target.value))
                        }
                      >
                        {[
                          active,
                          ...list.filter((c) => c.host !== active.host),
                        ].map((c) => (
                          <option key={c.host} value={c.host}>
                            {c.name} / {c.host}
                          </option>
                        ))}
                      </select>
                    </label>
                    <i
                      className={
                        "dot " +
                        (healthError ? "offline" : report?.rootOK ? "" : "warn")
                      }
                      title={healthError || "Connection status"}
                    />
                  </div>
                </section>
                <section className="card">
                  <div className="row">
                    <h2>Agents</h2>
                    <a href="#agents" className="link">
                      Manage agents
                    </a>
                  </div>
                </section>
                {owner && (
                  <>
                    <section className="card">
                      <div className="row">
                        <h2>Server connection</h2>
                        <a
                          className="link"
                          href={"#edit/" + encodeURIComponent(active.host)}
                        >
                          Edit connection
                        </a>
                      </div>
                      <p>
                        {active.auth === "key"
                          ? "SSH key"
                          : "Username and password"}{" "}
                        / Port {active.port}
                      </p>
                    </section>
                    <section className="card">
                      <div className="row">
                        <h2>code-server</h2>
                        <a
                          className="link"
                          href={"#connect/" + encodeURIComponent(active.host)}
                        >
                          Manage editor
                        </a>
                      </div>
                      <p>
                        {data?.health.editor
                          ? "Installed"
                          : data
                            ? "Unavailable"
                            : "Checking server..."}
                      </p>
                      {data?.health.editor && (
                        <p>
                          Forward 127.0.0.2:8787 to 127.0.0.1:8787 over SSH to
                          open projects in VS Code.
                        </p>
                      )}
                    </section>
                    <section className="card">
                      <div className="row">
                        <h2>Workspace storage</h2>
                        <a href="#storage" className="link">
                          Change workspace root
                        </a>
                      </div>
                      <div className="row">
                        <strong>{active.name}</strong>
                        <code>{active.host}</code>
                      </div>
                      <code>{report?.root || "Unavailable"}</code>
                      <p>{data?.workspaces.length} registered workspaces</p>
                    </section>
                  </>
                )}
                <section className="card">
                  <div className="row">
                    <h2>Appearance</h2>
                    <button onClick={() => setDark(!dark)}>Switch theme</button>
                  </div>
                </section>
                <Settings developer={user.developer} />
              </div>
              <section className="card">
                <h2>Servers</h2>
                <ServerList {...connection} settings />
              </section>
            </div>
          </main>
        ) : page === "storage" && owner ? (
          <main className="page content">
            <section className="card">
              <h2>Change workspace root</h2>
              <p>Current root</p>
              <code>{report?.root || "Unavailable"}</code>
              <label>
                New workspace root
                <input
                  value={destination}
                  placeholder="/srv/projects"
                  onChange={(e) => setDestination(e.target.value)}
                />
              </label>
              {destination &&
                (!/^\/srv\/[a-zA-Z0-9_-]+(\/[a-zA-Z0-9_-]+)*$/.test(
                  destination,
                ) ||
                destination === report?.root ||
                destination.startsWith(report?.root + "/") ||
                report?.root.startsWith(destination + "/") ? (
                  <p role="alert">Choose a separate directory under /srv.</p>
                ) : (
                  <>
                    <h3>Migration plan</h3>
                    <p>
                      Verify the target, free space and permissions before
                      copying.
                    </p>
                    <code>
                      {report?.root} / {destination}
                    </code>
                    <p>
                      Registered projects {data?.workspaces.length} / Active
                      coding tasks {tasks}
                    </p>
                  </>
                ))}
              <p>
                Stop active jobs and back up the database and projects. Check
                available space, copy hidden files and worktrees, verify
                ownership and update all worker paths together. Keep the
                previous root for rollback.
              </p>
              <a className="link" href="#settings">
                Server settings
              </a>
            </section>
          </main>
        ) : page === "password" ? (
          <main className="page content">
            <Credentials
              mode="password"
              done={async (fields) => {
                await send("auth/password", Object.fromEntries(fields));
                location.hash = "workspaces";
                logout();
              }}
            />
          </main>
        ) : page === "users" && owner ? (
          <Users />
        ) : showWork ? (
          <main className="workspace-page">
            <section className="hero">
              <div className="page intro">
                <div>
                  <div className="workspace-title">
                    <h1>Workspace</h1>
                    <span className="tag" title={active.host}>
                      {active.host}
                    </span>
                  </div>
                  <div className="workspace-actions">
                    {coding && (
                      <button
                        className="primary"
                        disabled={!data || busy || !!error}
                        onClick={() => setAction({ kind: "add" })}
                      >
                        <Plus />
                        Add workspace
                      </button>
                    )}
                    <a
                      className="link"
                      aria-current={panel === "workspaces" ? "page" : undefined}
                      href="#workspaces"
                    >
                      <Folder />
                      Workspaces
                    </a>
                    {coding && (
                      <a
                        className="link"
                        aria-label="Tasks"
                        aria-current={panel === "tasks" ? "page" : undefined}
                        href="#tasks"
                      >
                        <ListChecks />
                        Tasks {tasks > 0 && <small>{tasks}</small>}
                      </a>
                    )}
                  </div>
                </div>
                <div className="workspace-summary">
                  <a href="#workspaces" title="Show workspaces">
                    <span>Workspaces</span>
                    <span>{data?.workspaces.length ?? "-"}</span>
                  </a>
                  {coding && (
                    <a href="#tasks/running" title="Show running tasks">
                      <span>Active tasks</span>
                      <span>{activeTasks ?? "-"}</span>
                    </a>
                  )}
                  <a href="#agents" title="Show agents">
                    <span>Agents available</span>
                    <span>
                      {data ? `${availableAgents}/${data.agents.length}` : "-"}
                    </span>
                  </a>
                </div>
                <img className="art" src="/network.svg" alt="" />
              </div>
            </section>
            <div className={"page work-layout" + (panel ? " has-panel" : "")}>
              {coding &&
              data &&
              !data.agents.some((a) => a.id !== "claude" && a.available) &&
              !chatRoute.match(/^\d+$/) ? (
                <section className="card">
                  <h2>Agent chat</h2>
                  <p>No coding agents are available on this server.</p>
                  <a className="link" href="#agents">
                    Agent settings
                  </a>
                </section>
              ) : (
                coding &&
                data && (
                  <Chat
                    userID={user.id}
                    agents={data.agents
                      .filter((a) => a.available)
                      .map((a) => a.id)}
                    developer={user.developer}
                    route={chatRoute}
                    editor={data.health.editor}
                    panel={!!panel}
                    workspaces={data.workspaces.filter(
                      (w) => w.agent === "codex" || w.agent === "deepseek",
                    )}
                  />
                )
              )}
              {panel === "tasks" ? (
                <Tasks key={id} filter={id} />
              ) : panel === "workspaces" ? (
                <section className="card workspace-list">
                  <div className="row">
                    <h2>Workspaces</h2>
                    {owner && <CloneRepository refresh={refresh} />}
                  </div>
                  {error ? (
                    <p role="alert">{error} Refresh to retry.</p>
                  ) : !data ? (
                    <p role="status">Reading catalog...</p>
                  ) : data.workspaces.length ? (
                    <ul>
                      {data.workspaces.slice(0, limit).map((w) => (
                        <li key={w.id}>
                          <span className="tile">
                            <Folder />
                          </span>
                          <div className="grow">
                            <strong>{label(w.path)}</strong>
                            {!user.developer && <code>{w.path}</code>}
                          </div>
                          <span className="agent">
                            {user.developer
                              ? "Codex / DeepSeek"
                              : data.agents.find((a) => a.id === w.agent)?.name}
                          </span>
                          {coding && data.health.editor && (
                            <EditorButton workspace={w} />
                          )}
                          {owner && <GitButton workspace={w} />}
                          {owner && ready(report) && (
                            <a className="link" href={"#repository/" + w.id}>
                              OpenSpec
                            </a>
                          )}
                          {coding && w.agent !== "claude" && (
                            <a
                              href={"#chat/new-" + w.id}
                              className="link"
                              title="Start conversation"
                              aria-label={"Chat in " + label(w.path)}
                            >
                              <MessageSquare /> Use in chat
                            </a>
                          )}
                          {owner && (
                            <button
                              className="icon"
                              title="Forget workspace"
                              aria-label={"Forget " + label(w.path)}
                              disabled={busy}
                              onClick={() =>
                                setAction({ kind: "forget", workspace: w })
                              }
                            >
                              <Trash2 />
                            </button>
                          )}
                          {coding && data.health.editor && (
                            <EditorTrust workspace={w} refresh={refresh} />
                          )}
                        </li>
                      ))}
                    </ul>
                  ) : (
                    <div className="empty">
                      <FolderPlus />
                      <h3>No workspaces yet</h3>
                      <p>
                        Add a folder to keep its path and agent preference here.
                      </p>
                    </div>
                  )}
                  {data && data.workspaces.length > limit && (
                    <button onClick={() => setLimit(limit + 12)}>
                      Load more
                    </button>
                  )}
                </section>
              ) : null}
            </div>
          </main>
        ) : (
          <main className="page content">
            <div className="row">
              <h2>Agents</h2>
              <button
                className="icon"
                title="Refresh catalog"
                aria-label="Refresh catalog"
                onClick={() => refresh()}
              >
                <RefreshCw />
              </button>
            </div>
            {data ? (
              <>
                {coding && (
                  <>
                    <AgentAccount />
                    <a className="link" href="#settings">
                      <Gear />{" "}
                      {user.developer ? "DeepSeek settings" : "Agent keys"}
                    </a>
                  </>
                )}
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
                            Configured
                          </>
                        ) : (
                          "Not found"
                        )}
                      </span>
                    </li>
                  ))}
                </ul>
                <p className="note">
                  {user.developer
                    ? "Connect your own ChatGPT account for Codex. DeepSeek uses the shared server connection."
                    : "Codex and DeepSeek support chat. Claude Code is listed for discovery."}
                </p>
              </>
            ) : (
              <p>Loading agents...</p>
            )}
          </main>
        )}
      </div>
      {action && data && (
        <WorkspaceDialog
          developer={user.developer}
          action={action}
          catalog={data}
          close={() => setAction(undefined)}
          refresh={refresh}
        />
      )}
    </div>
  );
}
createRoot(document.getElementById("root")!).render(<App />);
