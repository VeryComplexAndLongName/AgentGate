import { useEffect, useRef, useState, type FormEvent } from "react";
import {
  Check,
  Copy,
  KeyRound,
  Plus,
  PlugZap,
  RefreshCw,
  Save,
  ServerCog,
  Trash2,
  X,
} from "lucide-react";
import { request, send, message } from "./api";
import "./settings.css";

export type DeepStatus = {
  invalid?: boolean;
  enabled: boolean;
  saved: boolean;
  updated: number;
  unavailable: boolean;
};
type Policy = { pulls: boolean; comments: boolean; reruns: boolean };
const policies = {
  pulls: "Create, edit and close PRs",
  comments: "Post comments and review notes",
  reruns: "Rerun CI",
};
type Account = {
  policy?: Policy;
  enabled?: boolean;
  invalid?: boolean;
  provider: "github" | "gitlab" | "gitea" | "deepseek";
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
    : a.provider === "gitlab"
      ? "GitLab"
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
type Action = "edit" | "copy" | "delete" | "server" | "check";
type Access = "allowed" | "denied" | "unknown";
const groups = {
  pulls: "Pull requests",
  reviews: "Comments / reviews",
  actions: "Actions CI",
  branches: "Branches",
  merge: "Merge",
};
type Connection = {
  groups?: Record<
    keyof typeof groups,
    { read: Access; write: Access | "blocked" }
  >;
  token: "valid" | "invalid" | "unknown";
  read: Access;
  write: Access | "blocked";
};

function ConnectionResult({
  result,
  repository,
  gitlab,
}: {
  gitlab: boolean;
  result: Connection;
  repository: boolean;
}) {
  const labels = {
    valid: "Valid",
    invalid: "Invalid",
    unknown: "Unverified",
    allowed: "Allowed",
    denied: "Unavailable",
    blocked: "Blocked by relay",
  };
  const skipped = !repository || result.token === "invalid";
  return (
    <>
      <dl className="connection-result">
        <dt>Token</dt>
        <dd data-state={result.token}>{labels[result.token]}</dd>
        <dt>Read</dt>
        <dd data-state={result.read}>
          {skipped ? "Not checked" : labels[result.read]}
        </dd>
        <dt>Write</dt>
        <dd data-state={result.write}>
          {skipped ? "Not checked" : labels[result.write]}
        </dd>
      </dl>
      {!skipped && result.groups && (
        <>
          <table className="permission-table">
            <caption>Repository API permissions</caption>
            <thead>
              <tr>
                <th>Operation</th>
                <th>Read</th>
                <th>Write</th>
              </tr>
            </thead>
            <tbody>
              {(Object.keys(groups) as (keyof typeof groups)[]).map((key) => {
                const info = result.groups?.[key];
                return (
                  <tr key={key}>
                    <th scope="row">
                      {gitlab && key === "pulls"
                        ? "Merge requests"
                        : gitlab && key === "actions"
                          ? "Pipelines"
                          : groups[key]}
                    </th>
                    <td>{labels[info?.read ?? "unknown"]}</td>
                    <td>{labels[info?.write ?? "unknown"]}</td>
                  </tr>
                );
              })}
            </tbody>
          </table>
          <p>
            Write estimates use reported scopes and repository roles. No writes
            were attempted. Branch and review rules still apply.
          </p>
        </>
      )}
      {result.token === "invalid" ? (
        <p>Replace the token and try again.</p>
      ) : (
        <>
          {(result.token === "unknown" ||
            (repository &&
              (result.read === "unknown" || result.write === "unknown"))) && (
            <p>
              Check connectivity, token scopes and the relay version if
              applicable.
            </p>
          )}
          {(result.read === "denied" || result.write === "denied") && (
            <p>Check the repository name, account and token permissions.</p>
          )}
        </>
      )}
    </>
  );
}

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
  const [repository, setRepository] = useState("");
  const [probe, setProbe] = useState("");
  async function checkDeep(token: string) {
    setBusy(true);
    setProbe("");
    try {
      const status = await send<{ valid: boolean; available: boolean }>(
        "settings/deepseek/check",
        { token },
      );
      setProbe(
        !status.valid
          ? "DeepSeek rejected this key."
          : status.available
            ? "Key valid. Balance available."
            : "Key valid. Check your balance.",
      );
    } catch (e) {
      setProbe(message(e));
    } finally {
      setBusy(false);
    }
  }
  const [result, setResult] = useState<Connection>();
  const [busy, setBusy] = useState(false),
    [error, setError] = useState("");
  const provider = title(account),
    deep = account.provider === "deepseek";
  const caption = {
    check: "Test connection",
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
      if (action === "check") {
        setResult(undefined);
        setResult(
          await send<Connection>(path + "/check", {
            origin: account.origin,
            repository: repository.trim(),
          }),
        );
        setBusy(false);
      } else if (action === "server") {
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
        {action === "check" ? (
          <>
            <label>
              Repository (optional)
              <input
                autoFocus
                placeholder={
                  account.provider === "gitlab"
                    ? "group/subgroup/project or URL"
                    : "owner/repository or URL"
                }
                value={repository}
                disabled={busy}
                onChange={(e) => {
                  setRepository(e.target.value);
                  setResult(undefined);
                  setError("");
                }}
              />
            </label>
            <p>
              Leave blank to test the saved token only. Enter a repository to
              check read and write access without pushing. Branch rules still
              apply.
            </p>
            {account.origin.startsWith("http://") && (
              <p className="http-warning">
                The final connection to Gitea uses unencrypted HTTP.
              </p>
            )}
            <div role="status" aria-live="polite">
              {busy
                ? "Checking connection..."
                : result && (
                    <ConnectionResult
                      gitlab={account.provider === "gitlab"}
                      result={result}
                      repository={!!repository.trim()}
                    />
                  )}
            </div>
          </>
        ) : action === "server" ? (
          <ServerFields account={account} />
        ) : action === "edit" ? (
          <>
            {account.provider === "gitlab" && (
              <p>
                Use a GitLab.com access token with the <code>api</code> scope
                for merge requests, pipelines and Git access.
              </p>
            )}
            {!deep && (
              <label>
                Git username
                <input
                  name="username"
                  required={account.provider === "gitea"}
                  defaultValue={account.username}
                  placeholder={
                    account.provider !== "gitea"
                      ? "Optional for " + provider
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
                onChange={() => setProbe("")}
                type="password"
                autoComplete="new-password"
                maxLength={1024}
                required
              />
            </label>
            {deep && (
              <div className="row">
                <button
                  type="button"
                  disabled={busy}
                  onClick={(e) => {
                    const field =
                      e.currentTarget.form?.elements.namedItem("token");
                    if (
                      field instanceof HTMLInputElement &&
                      field.reportValidity()
                    )
                      void checkDeep(field.value);
                  }}
                >
                  <PlugZap />
                  Test token
                </button>
                <span role="status">{probe}</span>
              </div>
            )}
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
            {action === "check" ? "Done" : "Cancel"}
          </button>
          <button
            className={action === "delete" ? "danger" : "primary"}
            disabled={busy}
          >
            {action === "check" ? (
              <PlugZap />
            ) : action === "edit" || action === "server" ? (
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

function ProjectKey({ developer }: { developer: boolean }) {
  const [status, setStatus] = useState<DeepStatus>();
  const [edit, setEdit] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  async function load() {
    try {
      setStatus(await request<DeepStatus>("settings/openai"));
      setError("");
    } catch (e) {
      setError(message(e));
    }
  }
  useEffect(() => {
    void load();
  }, []);
  async function save(token?: string) {
    setBusy(true);
    try {
      await send(
        "settings/openai",
        token ? { token } : {},
        token ? "PUT" : "DELETE",
      );
      setEdit(false);
      await load();
    } catch (e) {
      setError(message(e));
    } finally {
      setBusy(false);
    }
  }
  return (
    <section className="card account" aria-label="OpenAI project">
      <div className="row">
        <div className="grow">
          <h3>Codex</h3>
          <code>OpenAI project API</code>
        </div>
        {!developer && status && !edit && (
          <>
            <button
              className="icon"
              title="Set OpenAI project key"
              aria-label="Set OpenAI project key"
              disabled={busy}
              onClick={() => setEdit(true)}
            >
              <KeyRound />
            </button>
            {status.saved && (
              <button
                className="icon"
                title="Delete OpenAI project key"
                aria-label="Delete OpenAI project key"
                disabled={busy}
                onClick={() => {
                  if (
                    window.confirm(
                      "Remove the shared OpenAI key? New project requests will stop.",
                    )
                  )
                    void save();
                }}
              >
                <Trash2 />
              </button>
            )}
          </>
        )}
      </div>
      <p className="note">
        {status?.unavailable
          ? "Cannot open the saved project key."
          : status?.saved
            ? "Shared project key saved."
            : "No project key configured."}{" "}
        {status && !status.enabled && "Codex project worker unavailable."}
      </p>
      {!developer && (
        <p className="note">
          New owner Codex chats in the browser use this key. VS Code defaults to
          ChatGPT and lets you select the project key for a new chat. Developers
          use their own ChatGPT accounts. API usage is billed separately.
          Existing subscription chats keep their connection.
        </p>
      )}
      {edit && (
        <form
          className="row"
          onSubmit={(e) => {
            e.preventDefault();
            void save(String(new FormData(e.currentTarget).get("token")));
          }}
        >
          <input
            name="token"
            className="grow"
            type="password"
            autoComplete="new-password"
            aria-label="OpenAI project key"
            required
            maxLength={1024}
          />
          <button
            className="icon"
            title="Save project key"
            aria-label="Save project key"
            disabled={busy}
          >
            <Save />
          </button>
          <button
            type="button"
            className="icon"
            title="Cancel"
            aria-label="Cancel"
            disabled={busy}
            onClick={() => setEdit(false)}
          >
            <X />
          </button>
        </form>
      )}
      {error && <p role="alert">{error}</p>}
    </section>
  );
}

export function Settings({ developer = false }: { developer?: boolean }) {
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
      const git = developer ? [] : await request<Account[]>(endpoint);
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
  async function toggle(account: Account, key?: keyof Policy) {
    setBusy(true);
    setNotice("");
    try {
      await send(
        endpoint + "/" + account.provider,
        {
          automatic: key ? account.automatic : !account.automatic,
          origin: account.origin,
          policy:
            key && account.policy
              ? { ...account.policy, [key]: !account.policy[key] }
              : undefined,
        },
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
    <section className="settings">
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
        {developer
          ? "The owner manages DeepSeek. Connect your ChatGPT account under Agents."
          : "AgentGate encrypts credentials on the server. Git credentials apply to Git transfers and repository tools in chat. One-time tokens only apply to manual transfers."}
      </p>
      {error && <p role="alert">{error}</p>}
      {notice && (
        <p className="ready" role="status">
          <Check />
          {notice}
        </p>
      )}
      {!developer && <ProjectKey developer={false} />}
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
                {!developer &&
                  a.provider === "deepseek" &&
                  a.saved &&
                  !a.unavailable && (
                    <button
                      title="Test DeepSeek token"
                      aria-label="Test DeepSeek token"
                      className="icon"
                      disabled={busy}
                      onClick={async () => {
                        setBusy(true);
                        setError("");
                        setNotice("");
                        try {
                          const v = await send<{
                            valid: boolean;
                            available: boolean;
                          }>("settings/deepseek/check");
                          await load();
                          if (!v.valid)
                            setError(
                              "DeepSeek rejected the saved key. Replace it in Settings.",
                            );
                          else if (!v.available)
                            setError("Key valid. Check your DeepSeek balance.");
                          else
                            setNotice("DeepSeek key valid. Balance available.");
                        } catch (e) {
                          setError(message(e));
                        } finally {
                          setBusy(false);
                        }
                      }}
                    >
                      <PlugZap />
                    </button>
                  )}
                {a.provider !== "deepseek" && a.saved && !a.unavailable && (
                  <button
                    className="icon"
                    title={"Test " + name + " connection"}
                    aria-label={"Test " + name + " connection"}
                    disabled={busy}
                    onClick={() => edit("check")}
                  >
                    <PlugZap />
                  </button>
                )}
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
                {!developer && a.saved && !a.unavailable && (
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
                {!developer &&
                  a.origin &&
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
                {!developer && a.saved && (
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
                  ? "Shared by the owner and developers. DeepSeek API charges apply."
                  : "DeepSeek worker is not configured on this server."}
              </p>
            )}
            {a.invalid && (
              <p role="alert">
                DeepSeek rejected this key. Replace it or test the saved token
                again.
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
                {a.provider !== "deepseek" && a.policy && (
                  <details className="chat-policy">
                    <summary>Chat permissions</summary>
                    <p>Allow without asking when automatic use is on</p>
                    {(Object.keys(policies) as (keyof Policy)[]).map((key) => (
                      <label key={key}>
                        <input
                          type="checkbox"
                          checked={a.policy?.[key] ?? false}
                          disabled={busy || !a.automatic}
                          onChange={() => toggle(a, key)}
                        />
                        {a.provider === "gitlab" && key === "pulls"
                          ? "Create, edit and close MRs"
                          : policies[key]}
                      </label>
                    ))}
                    <small>
                      Approvals, merges and branch changes always require
                      confirmation. Replacing the token resets these
                      permissions.
                    </small>
                  </details>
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
    </section>
  );
}
