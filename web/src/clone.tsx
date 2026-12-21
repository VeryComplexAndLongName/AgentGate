import { useGitAccount, AccountHint } from "./settings";
import { useEffect, useRef, useState, type FormEvent } from "react";
import { GitFork, MessageSquare, X } from "lucide-react";
import { request, send, message, type Workspace } from "./api";
type Job = {
  state: string;
  folder?: string;
  error?: string;
  workspace?: Workspace;
};
type Info = { enabled: boolean; gitea: string; relay: boolean; job: Job };
const gitlab = "https://gitlab.com";
const github = "https://github.com";
export function CloneRepository({ refresh }: { refresh: () => Promise<void> }) {
  const [info, setInfo] = useState<Info>(),
    [error, setError] = useState(""),
    [open, setOpen] = useState(false);
  const [result, setResult] = useState<Job>();
  const refreshRef = useRef(refresh);
  refreshRef.current = refresh;
  const running = info?.job.state === "running";
  useEffect(() => {
    let closed = false,
      timer: number;
    async function read() {
      try {
        const value = await request<Info>("clone");
        if (closed) return;
        setInfo(value);
        setError("");
        if (value.job.state !== "running") {
          if (running) {
            setResult(value.job);
            await refreshRef.current();
          }
          return;
        }
      } catch (e) {
        if (closed) return;
        setError(message(e));
      }
      if (!closed) timer = window.setTimeout(read, 1800);
    }
    void read();
    return () => {
      closed = true;
      clearTimeout(timer);
    };
  }, [running]);
  return (
    <>
      <button
        disabled={running || !info?.enabled}
        onClick={() => {
          setResult(undefined);
          setOpen(true);
        }}
        title={
          info?.enabled
            ? "Clone into a new server folder"
            : "Configure the server workspace root to clone"
        }
      >
        <GitFork />
        Clone repository
      </button>
      {running && (
        <span role="status">Cloning {info?.job.folder} on the server...</span>
      )}
      {error && <span role="alert">{error}</span>}
      {!running && result?.error && <span role="alert">{result.error}</span>}
      {!running && result?.workspace && (
        <a className="link" href={"#chat/new-" + result.workspace.id}>
          <MessageSquare />
          Open {result.folder}
        </a>
      )}
      {open && info && (
        <CloneDialog
          info={info}
          close={() => setOpen(false)}
          started={(job) => {
            setInfo({ ...info, job });
            setOpen(false);
          }}
        />
      )}
    </>
  );
}

function CloneDialog({
  info,
  close,
  started,
}: {
  info: Info;
  close: () => void;
  started: (job: Job) => void;
}) {
  const dialog = useRef<HTMLDialogElement>(null);
  const [provider, setProvider] = useState(github),
    [path, setPath] = useState(""),
    [busy, setBusy] = useState(false),
    [error, setError] = useState("");
  const saved = useGitAccount(provider);
  useEffect(() => {
    dialog.current?.showModal();
  }, []);
  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    if (busy) return;
    const fields = Object.fromEntries(new FormData(e.currentTarget));
    const source = path.trim().includes("://")
      ? path.trim()
      : provider + "/" + path.trim();
    if (!source.startsWith(provider + "/")) {
      setError("Use the selected provider URL or owner/repository.");
      return;
    }
    setBusy(true);
    setError("");
    try {
      started(await send<Job>("clone", { ...fields, source }));
    } catch (e) {
      setError(message(e));
      setBusy(false);
    }
  }
  return (
    <dialog
      className="clone"
      ref={dialog}
      aria-labelledby="clone-title"
      onCancel={close}
    >
      <form onSubmit={submit} autoComplete="off">
        <div className="row">
          <h2 id="clone-title">Clone repository</h2>
          <button
            className="icon"
            title="Close"
            type="button"
            aria-label="Close"
            onClick={close}
          >
            <X />
          </button>
        </div>
        <label>
          Provider
          <select
            value={provider}
            onChange={(e) => {
              setProvider(e.target.value);
              setPath("");
            }}
          >
            <option value={github}>GitHub</option>
            <option value={gitlab}>GitLab</option>
            {info.gitea && <option value={info.gitea}>Gitea</option>}
          </select>
        </label>
        <label>
          Repository URL or owner/repository
          <input
            autoFocus
            required
            value={path}
            placeholder={
              provider +
              (provider === gitlab
                ? "/group/subgroup/project.git"
                : "/owner/project.git")
            }
            onChange={(e) => {
              const value = e.target.value;
              setPath(value);
              if (info.gitea && value.trim().startsWith(info.gitea + "/"))
                setProvider(info.gitea);
              else if (value.trim().startsWith(gitlab + "/"))
                setProvider(gitlab);
              else if (value.trim().startsWith(github + "/"))
                setProvider(github);
            }}
          />
        </label>
        <label>
          Server folder (optional)
          <input
            name="folder"
            maxLength={120}
            placeholder={
              path
                .trim()
                .split("/")
                .pop()
                ?.replace(/\.git$/, "") || "Repository name"
            }
          />
        </label>
        {provider === info.gitea && info.relay && (
          <p className="note">
            Keep the laptop connected to the Gitea network until the transfer
            finishes.
          </p>
        )}
        {saved && <AccountHint account={saved} />}
        <details
          key={provider}
          onToggle={(e) => {
            if (!e.currentTarget.open) {
              for (const field of e.currentTarget.querySelectorAll("input"))
                field.value = "";
            }
          }}
        >
          <summary>
            {saved ? "Use a different token once" : "Private repository"}
          </summary>
          <label>
            Git username
            <input
              name="username"
              autoComplete="off"
              placeholder={
                provider !== info.gitea
                  ? "Optional for " +
                    (provider === gitlab ? "GitLab" : "GitHub")
                  : "Required with a Gitea token"
              }
            />
          </label>
          <label>
            Read access token
            <input
              type="password"
              autoComplete="new-password"
              name="token"
              maxLength={1024}
            />
          </label>
          <p>Used only for this clone. Keep tokens out of the URL.</p>
        </details>
        {error && <p role="alert">{error}</p>}
        <div className="actions">
          <button type="button" onClick={close}>
            Cancel
          </button>
          <button className="primary" disabled={busy}>
            <GitFork />
            Clone
          </button>
        </div>
      </form>
    </dialog>
  );
}
