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
type Agent = { id: string; name: string; available: boolean };
type Health = {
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
            <p>Creates a private project folder for DeepSeek on this server.</p>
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
  const agentsView = page === "agents";
  const coding = user.owner || user.developer;
  const chatView = coding && page === "chat";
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
    if (
      !busy &&
      (!data || chatView || agentsView || !page || page === "workspaces")
    )
      await refresh(true);
  });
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
  const count = data?.agents.filter((a) => a.available).length;
  return (
    <div className={collapsed ? "shell collapsed" : "shell"}>
      <header>
        <div className="page bar">
          <a className="brand" href="#workspaces">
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
        {[
          { name: "Workspaces", icon: Folder, visible: true },
          { name: "Chat", icon: MessageSquare, visible: coding },
          { name: "Tasks", icon: ListChecks, visible: coding },
          { name: "Agents", icon: Terminal, visible: true },
          { name: "Users", icon: UsersRound, visible: owner },
          { name: "Settings", icon: Gear, visible: coding },
        ]
          .filter((item) => item.visible)
          .map(({ name, icon: Icon }) => (
            <a
              key={name}
              title={name}
              aria-label={name}
              aria-current={
                (page || "workspaces") === name.toLowerCase()
                  ? "page"
                  : undefined
              }
              href={"#" + name.toLowerCase()}
            >
              <Icon />
              <span>{name}</span>
            </a>
          ))}
      </nav>
      {page === "settings" && coding ? (
        <Settings developer={user.developer} />
      ) : page === "tasks" && coding ? (
        <Tasks />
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
      ) : chatView && data ? (
        <Chat
          userID={user.id}
          developer={user.developer}
          route={id || ""}
          workspaces={data.workspaces.filter(
            (w) => w.agent === "codex" || w.agent === "deepseek",
          )}
        />
      ) : (
        <main>
          <section className="hero">
            <div className="page intro">
              <div>
                <div className="tag">
                  <Server />
                  AgentGate Server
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
                    ? "Manage your coding connection on the server."
                    : user.developer
                      ? "Create a private project folder and work on it with DeepSeek."
                      : "Register a project directory and choose its preferred coding agent."}
                </p>
                {agentsView ? (
                  <a className="link" href="#workspaces">
                    View workspaces <ArrowRight />
                  </a>
                ) : (
                  coding && (
                    <div className="workspace-actions">
                      <button
                        className="primary"
                        disabled={!data || busy || !!error}
                        onClick={() => setAction({ kind: "add" })}
                      >
                        <Plus />
                        Add workspace
                      </button>
                      {owner && <CloneRepository refresh={refresh} />}
                    </div>
                  )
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
                onClick={() => refresh()}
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
                {coding && (
                  <>
                    {owner && <AgentAccount />}
                    <a className="link" href="#settings">
                      <Gear /> DeepSeek API key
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
                    ? "Use your own DeepSeek key with a private workspace."
                    : "Codex and DeepSeek support chat. Claude Code is listed for discovery."}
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
                      {!user.developer && <code>{w.path}</code>}
                    </div>
                    <span className="agent">
                      {data.agents.find((a) => a.id === w.agent)?.name}
                    </span>
                    {owner && <GitButton workspace={w} />}
                    {coding && w.agent !== "claude" && (
                      <a
                        href={"#chat/new-" + w.id}
                        className="link"
                        title="Start conversation"
                        aria-label={"Chat in " + label(w.path)}
                      >
                        <MessageSquare /> Chat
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
      )}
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
