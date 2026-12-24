import { useGitAccount, AccountHint } from "./settings";
import { useEffect, useRef, useState } from "react";
import {
  ArrowDown,
  ArrowUp,
  Check,
  GitBranch,
  GitCommitHorizontal,
  Plus,
  RefreshCw,
  X,
} from "lucide-react";
import { label, message, send, type Workspace } from "./api";
import "./git.css";

type Remote = {
  name: string;
  url: string;
  known: boolean;
  ahead: number;
  behind: number;
};
type Snapshot = {
  branches?: string[];
  branch: string;
  head: string;
  files: { path: string; code: string }[];
  remotes: Remote[];
  notice?: string;
};
type Page = "Changes" | "Sync" | "Branches";
export function GitButton({
  workspace,
  chat = false,
}: {
  workspace: Workspace;
  chat?: boolean;
}) {
  const [open, setOpen] = useState(false);
  return (
    <>
      <button
        type="button"
        className="git-button"
        aria-label={
          chat ? "Git for active chat" : "Git in " + label(workspace.path)
        }
        title="Review changes, commit, pull or push"
        onClick={() => setOpen(true)}
      >
        <GitBranch />
        Git
      </button>
      {open && <GitDialog workspace={workspace} close={() => setOpen(false)} />}
    </>
  );
}

function GitDialog({
  workspace,
  close,
}: {
  workspace: Workspace;
  close: () => void;
}) {
  const ref = useRef<HTMLDialogElement>(null);
  const [page, setPage] = useState<Page>("Changes"),
    [busy, setBusy] = useState(""),
    [error, setError] = useState("");
  const [state, setState] = useState<Snapshot>(),
    [notice, setNotice] = useState("");
  const [files, setFiles] = useState<string[]>([]),
    [preview, setPreview] = useState<{ path: string; diff: string }>();
  const [name, setName] = useState(""),
    [email, setEmail] = useState(""),
    [summary, setSummary] = useState("");
  const [remote, setRemote] = useState("origin"),
    [username, setUsername] = useState(""),
    [token, setToken] = useState("");
  const [branch, setBranch] = useState(""),
    [alias, setAlias] = useState(""),
    [url, setUrl] = useState("");
  const current =
    state?.remotes.find((r) => r.name === remote) || state?.remotes[0];
  const saved = useGitAccount(current?.url || "");
  const path = "workspaces/" + workspace.id + "/git";
  const base = { head: state?.head, branch: state?.branch };
  async function run(action: string, params: object = {}) {
    if (busy) return;
    setError("");
    setNotice("");
    setBusy(action);
    try {
      if (action === "diff") {
        const result = await send<{ diff: string }>(path, {
          ...base,
          action,
          ...params,
        });
        setPreview({
          path: (params as { paths: string[] }).paths[0],
          diff: result.diff,
        });
        return;
      }
      const next = await send<Snapshot>(path, { ...base, action, ...params });
      setState(next);
      setNotice(next.notice || "");
      setPreview(undefined);
      setFiles([]);
      if (action === "commit") {
        setSummary("");
        setPage("Sync");
      }
      if (action === "branch") {
        setBranch("");
        setPage("Changes");
      }
      if (action === "addRemote") {
        setRemote(alias);
        setUrl("");
        setAlias("");
        setUsername("");
      }
    } catch (e) {
      setError(message(e));
    } finally {
      setBusy("");
      if (["pull", "push", "addRemote", "status"].includes(action))
        setToken("");
    }
  }
  useEffect(() => {
    ref.current?.showModal();
    void run("status");
  }, []);
  function sync(action: "pull" | "push") {
    if (!current || !state) return;
    const push = action === "push";
    if (
      push &&
      !confirm(
        "Push committed changes through " +
          state.head.slice(0, 12) +
          " to " +
          current.url +
          " on branch " +
          state.branch +
          "?",
      )
    )
      return;
    void run(action, {
      remote: current.name,
      url: current.url,
      ...(token ? { username, token } : {}),
      confirm: push,
    });
  }
  const changes = state?.files || [];
  return (
    <dialog
      className="git-dialog"
      aria-label="Workspace Git"
      ref={ref}
      onCancel={(e) => {
        if (busy) e.preventDefault();
        else close();
      }}
    >
      <div className="row">
        <h2>Git / {label(workspace.path)}</h2>
        <button
          type="button"
          className="icon"
          title="Refresh Git status"
          aria-label="Refresh Git status"
          disabled={!!busy}
          onClick={() => run("status")}
        >
          <RefreshCw />
        </button>
        <button
          type="button"
          className="icon"
          title="Close"
          aria-label="Close"
          disabled={!!busy}
          onClick={close}
        >
          <X />
        </button>
      </div>
      {state && (
        <>
          <div className="git-meta">
            <GitBranch />
            <strong>{state.branch}</strong>
            <code>{state.head.slice(0, 12) || "Initial commit"}</code>
          </div>
          <div className="git-tabs">
            {(["Changes", "Sync", "Branches"] as const).map((t) => (
              <button
                type="button"
                key={t}
                aria-pressed={page === t}
                disabled={!!busy}
                onClick={() => {
                  setPage(t);
                  setError("");
                  setNotice("");
                  setToken("");
                }}
              >
                {t}
                {t === "Changes" ? " (" + changes.length + ")" : ""}
              </button>
            ))}
          </div>
        </>
      )}
      {busy && <p role="status">Running Git {busy}...</p>}
      {error && <p role="alert">{error}</p>}
      {notice && (
        <p role="status" className="ready">
          <Check />
          {notice}
        </p>
      )}
      {state && (
        <fieldset disabled={!!busy}>
          {page === "Changes" &&
            (!changes.length ? (
              <p className="ready">
                <Check />
                Working tree clean
              </p>
            ) : (
              <>
                <p>
                  Select whole files to commit their current contents, including
                  unstaged edits.
                </p>
                <div className="git-files">
                  {changes.map((f) => (
                    <div key={f.path}>
                      <input
                        type="checkbox"
                        aria-label={"Include " + f.path}
                        checked={files.includes(f.path)}
                        onChange={(e) =>
                          setFiles(
                            e.target.checked
                              ? [...files, f.path]
                              : files.filter((p) => p !== f.path),
                          )
                        }
                      />
                      <code>{f.code}</code>
                      <button
                        type="button"
                        title="View diff"
                        onClick={() => run("diff", { paths: [f.path] })}
                      >
                        {f.path}
                      </button>
                    </div>
                  ))}
                </div>
                {preview && (
                  <>
                    <strong>{preview.path}</strong>
                    <pre className="git-diff">{preview.diff}</pre>
                  </>
                )}
                <form
                  onSubmit={(e) => {
                    e.preventDefault();
                    void run("commit", {
                      name,
                      email,
                      message: summary,
                      paths: files,
                    });
                  }}
                >
                  <div className="git-pair">
                    <label>
                      Author name
                      <input
                        autoComplete="name"
                        value={name}
                        onChange={(e) => setName(e.target.value)}
                        required
                      />
                    </label>
                    <label>
                      Author email
                      <input
                        type="email"
                        autoComplete="email"
                        value={email}
                        onChange={(e) => setEmail(e.target.value)}
                        required
                      />
                    </label>
                  </div>
                  <label>
                    Commit message
                    <textarea
                      rows={2}
                      maxLength={8000}
                      value={summary}
                      onChange={(e) => setSummary(e.target.value)}
                      required
                    />
                  </label>
                  <div className="actions">
                    <button
                      className="primary"
                      disabled={!files.length || !summary.trim()}
                    >
                      <GitCommitHorizontal />
                      Commit selected ({files.length})
                    </button>
                  </div>
                </form>
              </>
            ))}
          {page === "Sync" && (
            <>
              {current ? (
                <>
                  <label>
                    Remote
                    <select
                      value={current.name}
                      onChange={(e) => {
                        setRemote(e.target.value);
                        setToken("");
                        setUsername("");
                      }}
                    >
                      {state.remotes.map((r) => (
                        <option key={r.name}>{r.name}</option>
                      ))}
                    </select>
                  </label>
                  <code>
                    {current.url || "Unsupported or unsafe remote URL"}
                  </code>
                  <p className="note">
                    {current.known
                      ? current.ahead +
                        " ahead / " +
                        current.behind +
                        " behind the last known remote branch."
                      : "No tracking information yet."}
                  </p>
                  {current.url && (
                    <>
                      {saved && <AccountHint account={saved} />}
                      <details
                        key={current.name}
                        open={!saved}
                        onToggle={(e) => {
                          if (!e.currentTarget.open) {
                            setToken("");
                            setUsername("");
                          }
                        }}
                      >
                        <summary>
                          {saved
                            ? "Use a different token once"
                            : "One-time credentials"}
                        </summary>
                        <div className="git-pair">
                          <label>
                            Git username
                            <input
                              autoComplete="off"
                              placeholder="Required for Gitea tokens"
                              value={username}
                              onChange={(e) => setUsername(e.target.value)}
                            />
                          </label>
                          <label>
                            Access token
                            <input
                              type="password"
                              autoComplete="new-password"
                              value={token}
                              onChange={(e) => setToken(e.target.value)}
                            />
                          </label>
                        </div>
                      </details>
                      <p className="note">
                        Push needs a write token. Only commits on {state.branch}{" "}
                        will be sent.
                      </p>
                      {!!changes.length && (
                        <p>Commit or move local changes before pulling.</p>
                      )}
                      <div className="actions">
                        <button
                          disabled={!!changes.length}
                          title="Fast-forward only"
                          onClick={() => sync("pull")}
                        >
                          <ArrowDown />
                          Pull
                        </button>
                        <button
                          className="primary"
                          disabled={!state.head || (!token && !saved)}
                          onClick={() => sync("push")}
                        >
                          <ArrowUp />
                          Push
                        </button>
                      </div>
                    </>
                  )}
                </>
              ) : (
                <p>
                  Add a GitHub, GitLab or Gitea remote to synchronize this
                  branch.
                </p>
              )}
              <details open={!current}>
                <summary>Add remote</summary>
                <form
                  onSubmit={(e) => {
                    e.preventDefault();
                    void run("addRemote", { remote: alias, url });
                  }}
                >
                  <label>
                    Remote name
                    <input
                      required
                      value={alias}
                      placeholder="origin"
                      onChange={(e) => setAlias(e.target.value)}
                    />
                  </label>
                  <label>
                    Repository URL
                    <input
                      required
                      type="url"
                      value={url}
                      placeholder="https://github.com/owner/project.git"
                      onChange={(e) => setUrl(e.target.value)}
                    />
                  </label>
                  <div className="actions">
                    <button>
                      <Plus />
                      Add remote
                    </button>
                  </div>
                </form>
              </details>
            </>
          )}
          {page === "Branches" && (
            <>
              <label>
                Local branch
                <select
                  disabled={changes.length > 0}
                  value={state.branch}
                  onChange={(e) => run("switch", { name: e.target.value })}
                >
                  {(state.branches?.length
                    ? state.branches
                    : [state.branch]
                  ).map((b) => (
                    <option key={b}>{b}</option>
                  ))}
                </select>
              </label>
              {changes.length > 0 && (
                <p>
                  Commit or move changes before switching to an existing branch.
                </p>
              )}
              <form
                onSubmit={(e) => {
                  e.preventDefault();
                  void run("branch", { name: branch });
                }}
              >
                <p>
                  Create a branch from the current revision and switch to it
                  with your changes. Use this before pushing to a protected
                  repository.
                </p>
                <label>
                  New branch name
                  <input
                    required
                    placeholder="feature/my-change"
                    value={branch}
                    onChange={(e) => setBranch(e.target.value)}
                  />
                </label>
                <div className="actions">
                  <button className="primary" disabled={!branch || !state.head}>
                    <GitBranch />
                    Create and switch
                  </button>
                </div>
              </form>
            </>
          )}
        </fieldset>
      )}
    </dialog>
  );
}
