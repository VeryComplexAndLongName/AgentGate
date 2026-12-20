import { useEffect, useRef, useState, type FormEvent } from "react";
import {
  Check,
  Copy,
  KeyRound,
  Plus,
  RefreshCw,
  Save,
  ServerCog,
  Trash2,
  X,
} from "lucide-react";
import { request, send, message } from "./api";
import "./settings.css";

export type DeepStatus = {
  enabled: boolean;
  saved: boolean;
  updated: number;
  unavailable: boolean;
};
type Account = {
  enabled?: boolean;
  provider: "github" | "gitea" | "deepseek";
  origin: string;
  defaultOrigin?: string;
  relayOrigin?: string;
  username: string;
  saved: boolean;
  automatic: boolean;
  unavailable: boolean;
  updated: number;
};
const endpoint = "settings/git";
const title = (a: Account) =>
  a.provider === "deepseek"
    ? "DeepSeek"
    : a.provider === "github"
      ? "GitHub"
      : "Gitea";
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
type Action = "edit" | "copy" | "delete" | "server";

function ServerFields({ account }: { account: Account }) {
  const [reset, setReset] = useState(false);
  const [, scheme, host, port] =
    account.origin.match(/^(https?):\/\/(\[[^\]]+\]|[^:]+)(?::(\d+))?$/) || [];
  const [protocol, setProtocol] = useState(scheme || "https");
  return (
    <>
      <fieldset className="gitea-fields" disabled={reset}>
        <label>
          Protocol
          <select
            name="protocol"
            value={protocol}
            onChange={(e) => setProtocol(e.target.value)}
          >
            <option value="https">HTTPS</option>
            <option value="http">HTTP</option>
          </select>
        </label>
        <label>
          Port
          <input
            name="port"
            inputMode="numeric"
            pattern="[0-9]{1,5}"
            maxLength={5}
            defaultValue={port}
            placeholder={protocol === "http" ? "80" : "443"}
          />
        </label>
        <label>
          Server address
          <input
            name="host"
            autoFocus
            required
            defaultValue={host}
            maxLength={253}
            placeholder="git.example.org"
          />
        </label>
      </fieldset>
      {account.origin !== (account.defaultOrigin ?? "") && (
        <label className="reset-origin">
          <input
            type="checkbox"
            name="reset"
            checked={reset}
            onChange={(e) => setReset(e.target.checked)}
          />
          Restore default ({account.defaultOrigin || "disabled"})
        </label>
      )}
      {!reset && protocol === "http" && (
        <p className="http-warning">
          HTTP is unencrypted. Use only on a trusted network.
        </p>
      )}
      {account.relayOrigin && (
        <p>
          The laptop relay serves only {account.relayOrigin}. Other servers
          connect directly.
        </p>
      )}
      <p>
        Changing the server or port keeps existing remotes unchanged. Saved
        tokens only work at their original address.
      </p>
    </>
  );
}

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
  const provider = title(account),
    deep = account.provider === "deepseek";
  const caption = {
    server: "Save server",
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
      path = deep ? "settings/deepseek" : endpoint + "/" + account.provider;
    setBusy(true);
    setError("");
    try {
      if (action === "server") {
        const host = String(fields.get("host") ?? "").trim();
        const port = String(fields.get("port") ?? "");
        const reset = fields.has("reset");
        if (
          !reset &&
          (!host || (host.includes(":") && !/^\[[0-9a-f:.]+\]$/i.test(host)))
        )
          throw new Error(
            "Enter a hostname or IP address and use the separate port field.",
          );
        const origin = reset
          ? ""
          : fields.get("protocol") + "://" + host + (port ? ":" + port : "");
        await send(
          "settings/gitea",
          { previous: account.origin, origin },
          "PUT",
        );
        await done("Gitea server saved.");
      } else if (action === "copy") {
        if (!navigator.clipboard?.writeText)
          throw new Error(
            "Open AgentGate on localhost and allow clipboard access.",
          );
        const password = fields.get("password");
        form.reset();
        const result = await send<{ token: string }>(
          path + "/copy",
          deep
            ? { password }
            : {
                origin: account.origin,
                password,
              },
        );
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
          deep
            ? { token: fields.get("token") }
            : {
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
        {action !== "server" && <code>{account.origin}</code>}
        {action === "server" ? (
          <ServerFields account={account} />
        ) : action === "edit" ? (
          <>
            {!deep && (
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
            )}
            <label>
              {deep
                ? "DeepSeek API key"
                : account.saved
                  ? "New access token"
                  : "Access token"}
              <input
                name="token"
                type="password"
                autoComplete="new-password"
                maxLength={1024}
                required
              />
            </label>
            {deep ? (
              <p>
                DeepSeek bills API usage separately. The agent can read project
                files, edit code and run commands.
              </p>
            ) : (
              <p>
                Grant access only to the required repositories. Push needs write
                access.
              </p>
            )}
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
            {action === "edit" || action === "server" ? (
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
      const git = await request<Account[]>(endpoint);
      setAccounts(git);
      const deep = await request<DeepStatus>("settings/deepseek");
      setAccounts([
        ...git,
        {
          ...deep,
          provider: "deepseek",
          username: "",
          automatic: false,
          origin: "https://api.deepseek.com",
        },
      ]);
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
        <h2>Settings / Credentials</h2>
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
        AgentGate encrypts credentials on the server. Git credentials apply to
        clone, pull and push. A one-time token overrides the saved account.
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
                {a.provider === "gitea" && (
                  <button
                    className="icon"
                    title="Edit Gitea server"
                    aria-label="Edit Gitea server"
                    disabled={busy}
                    onClick={() => edit("server")}
                  >
                    <ServerCog />
                  </button>
                )}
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
            {a.provider === "deepseek" && (
              <p className="note">
                {a.enabled
                  ? "For chat and coding. DeepSeek API charges apply."
                  : "DeepSeek worker is not configured on this server."}
              </p>
            )}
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
                {a.provider !== "deepseek" && (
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
                )}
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
