import { useEffect, useRef, useState, type FormEvent } from "react";
import {
  Check,
  Copy,
  KeyRound,
  Plus,
  RefreshCw,
  Save,
  Trash2,
  X,
} from "lucide-react";
import { request, send, message } from "./api";
import "./settings.css";

type Account = {
  provider: "github" | "gitea";
  origin: string;
  username: string;
  saved: boolean;
  automatic: boolean;
  unavailable: boolean;
  updated: number;
};
const endpoint = "settings/git";
const title = (a: Account) => (a.provider === "github" ? "GitHub" : "Gitea");
export function useGitAccount(url: string) {
  const [accounts, setAccounts] = useState<Account[]>([]);
  useEffect(() => {
    let closed = false;
    function read() {
      request<Account[]>(endpoint)
        .then((data) => {
          if (!closed) setAccounts(data);
        })
        .catch(() => {
          if (!closed) setAccounts([]);
        });
    }
    read();
    window.addEventListener("focus", read);
    return () => {
      closed = true;
      window.removeEventListener("focus", read);
    };
  }, []);
  return accounts.find(
    (a) =>
      a.origin &&
      a.saved &&
      a.automatic &&
      !a.unavailable &&
      (url === a.origin || url.startsWith(a.origin + "/")),
  );
}
export function AccountHint({ account }: { account: Account }) {
  return (
    <p className="account-hint">
      <KeyRound />
      Using saved {title(account)} credentials
      {account.username ? " for " + account.username : ""}
    </p>
  );
}
type Action = "edit" | "copy" | "delete";

function Editor({
  account,
  action,
  close,
  done,
}: {
  account: Account;
  action: Action;
  close: () => void;
  done: (s: string) => Promise<void>;
}) {
  const ref = useRef<HTMLDialogElement>(null);
  const [busy, setBusy] = useState(false),
    [error, setError] = useState("");
  const provider = title(account);
  const caption = {
    edit: account.saved ? "Replace token" : "Save credentials",
    copy: "Copy token",
    delete: "Delete credentials",
  }[action];
  useEffect(() => {
    ref.current?.showModal();
  }, []);
  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    if (busy) return;
    const form = e.currentTarget,
      fields = new FormData(form),
      path = endpoint + "/" + account.provider;
    setBusy(true);
    setError("");
    try {
      if (action === "copy") {
        if (!navigator.clipboard?.writeText)
          throw new Error(
            "Open AgentGate on localhost and allow clipboard access.",
          );
        const password = fields.get("password");
        form.reset();
        const result = await send<{ token: string }>(path + "/copy", {
          origin: account.origin,
          password,
        });
        try {
          await navigator.clipboard.writeText(result.token);
        } catch {
          throw new Error(
            "Clipboard access denied. Allow it in your browser and retry.",
          );
        }
        await done(provider + " token copied to the clipboard.");
      } else if (action === "delete") {
        await send(path, {}, "DELETE");
        await done(provider + " credentials deleted.");
      } else {
        await send(
          path,
          {
            origin: account.origin,
            username: fields.get("username"),
            token: fields.get("token"),
            automatic: account.saved ? account.automatic : true,
          },
          "PUT",
        );
        form.reset();
        await done(provider + " credentials saved.");
      }
    } catch (e) {
      setError(message(e));
      setBusy(false);
    }
  }
  return (
    <dialog
      className="credentials-dialog"
      ref={ref}
      aria-labelledby="credential-title"
      onCancel={(e) => (busy ? e.preventDefault() : close())}
    >
      <form onSubmit={submit} autoComplete="off">
        <div className="row">
          <h2 id="credential-title">
            {provider} / {caption}
          </h2>
          <button
            className="icon"
            title="Close"
            aria-label="Close"
            type="button"
            disabled={busy}
            onClick={close}
          >
            <X />
          </button>
        </div>
        <code>{account.origin}</code>
        {action === "edit" ? (
          <>
            <label>
              Git username
              <input
                name="username"
                required={account.provider === "gitea"}
                defaultValue={account.username}
                placeholder={
                  account.provider === "github"
                    ? "Optional for GitHub"
                    : "Required for Gitea"
                }
                maxLength={120}
                autoComplete="off"
              />
            </label>
            <label>
              {account.saved ? "New access token" : "Access token"}
              <input
                name="token"
                type="password"
                autoComplete="new-password"
                maxLength={1024}
                required
              />
            </label>
            <p>
              Grant access only to the required repositories. Push needs write
              access.
            </p>
            {account.origin.startsWith("http://") && (
              <p className="http-warning">
                The final connection to Gitea uses unencrypted HTTP. Use only on
                a trusted network.
              </p>
            )}
          </>
        ) : action === "copy" ? (
          <>
            <label>
              AgentGate owner password
              <input
                name="password"
                type="password"
                autoComplete="current-password"
                autoFocus
                required
              />
            </label>
            <p>The token may remain in your system clipboard history.</p>
          </>
        ) : (
          <p>
            Remove the saved token from AgentGate? This does not revoke the
            token on {provider}.
          </p>
        )}
        {error && <p role="alert">{error}</p>}
        <div className="actions">
          <button type="button" onClick={close} disabled={busy}>
            Cancel
          </button>
          <button
            className={action === "delete" ? "danger" : "primary"}
            disabled={busy}
          >
            {action === "edit" ? (
              <Save />
            ) : action === "copy" ? (
              <Copy />
            ) : (
              <Trash2 />
            )}
            {caption}
          </button>
        </div>
      </form>
    </dialog>
  );
}

export function Settings() {
  const [accounts, setAccounts] = useState<Account[]>([]),
    [error, setError] = useState(""),
    [notice, setNotice] = useState(""),
    [busy, setBusy] = useState(false);
  const [editing, setEditing] = useState<{
    account: Account;
    action: Action;
  }>();
  async function load() {
    setBusy(true);
    try {
      setAccounts(await request<Account[]>(endpoint));
      setError("");
    } catch (e) {
      setError(message(e));
    } finally {
      setBusy(false);
    }
  }
  useEffect(() => {
    void load();
  }, []);
  async function toggle(account: Account) {
    setBusy(true);
    setNotice("");
    try {
      await send(
        endpoint + "/" + account.provider,
        { automatic: !account.automatic, origin: account.origin },
        "PATCH",
      );
      await load();
    } catch (e) {
      setError(message(e));
    } finally {
      setBusy(false);
    }
  }
  return (
    <main className="page content settings">
      <div className="row">
        <h2>Settings / Git credentials</h2>
        <button
          className="icon"
          title="Refresh settings"
          aria-label="Refresh settings"
          disabled={busy}
          onClick={load}
        >
          <RefreshCw />
        </button>
      </div>
      <p className="note">
        Save one account per service. AgentGate encrypts tokens on the server
        and uses them for clone, pull and push. A one-time token overrides the
        saved account.
      </p>
      {error && <p role="alert">{error}</p>}
      {notice && (
        <p className="ready" role="status">
          <Check />
          {notice}
        </p>
      )}
      {accounts.map((a) => {
        const name = title(a);
        function edit(action: Action) {
          setNotice("");
          setEditing({ account: a, action });
        }
        return (
          <section className="card account" key={a.provider} aria-label={name}>
            <div className="row">
              <div className="grow">
                <h3>{name}</h3>
                <code>{a.origin || "No Gitea server configured"}</code>
              </div>
              <div className="account-tools">
                {a.saved && !a.unavailable && (
                  <button
                    className="icon"
                    title="Copy token"
                    aria-label={"Copy " + name + " token"}
                    disabled={busy}
                    onClick={() => edit("copy")}
                  >
                    <Copy />
                  </button>
                )}
                {a.origin &&
                  (a.saved ? (
                    <button
                      className="icon"
                      title="Replace token"
                      aria-label={"Replace " + name + " token"}
                      disabled={busy}
                      onClick={() => edit("edit")}
                    >
                      <RefreshCw />
                    </button>
                  ) : (
                    <button
                      aria-label={"Add " + name + " credentials"}
                      disabled={busy}
                      onClick={() => edit("edit")}
                    >
                      <Plus />
                      Add
                    </button>
                  ))}
                {a.saved && (
                  <button
                    className="icon"
                    aria-label={"Delete " + name + " credentials"}
                    title="Delete credentials"
                    disabled={busy}
                    onClick={() => edit("delete")}
                  >
                    <Trash2 />
                  </button>
                )}
              </div>
            </div>
            {a.unavailable ? (
              <p role="alert">
                Origin or encryption key changed. Replace or delete this
                credential.
              </p>
            ) : a.saved ? (
              <div className="row saved-account">
                <span>
                  <strong>{a.username || name + " token"}</strong>
                  <small>
                    Updated {new Date(a.updated * 1000).toLocaleString()}
                  </small>
                </span>
                <label>
                  <input
                    type="checkbox"
                    checked={a.automatic}
                    disabled={busy}
                    aria-label={"Automatically use " + name + " credentials"}
                    onChange={() => toggle(a)}
                  />
                  Use automatically
                </label>
              </div>
            ) : (
              a.origin && <p className="note">No token saved</p>
            )}
          </section>
        );
      })}
      {editing && (
        <Editor
          {...editing}
          close={() => setEditing(undefined)}
          done={async (text) => {
            setEditing(undefined);
            setNotice(text);
            await load();
          }}
        />
      )}
    </main>
  );
}
