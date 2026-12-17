import { useEffect, useState, type FormEvent } from "react";
import { LogIn, KeyRound, UserPlus, Trash2, Lock, Unlock } from "lucide-react";
import { send, request, message, type User } from "./api";
export function Credentials({
  mode,
  done,
}: {
  mode: "setup" | "login" | "password" | "create" | "reset";
  done: (fields: FormData) => Promise<void>;
}) {
  const [error, setError] = useState(""),
    [busy, setBusy] = useState(false);
  const title = {
    setup: "Create owner account",
    login: "Sign in",
    password: "Change password",
    create: "Add viewer",
    reset: "Reset password",
  }[mode];
  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const form = e.currentTarget;
    setBusy(true);
    try {
      await done(new FormData(form));
      form.reset();
      setError("");
    } catch (e) {
      setError(message(e));
    } finally {
      setBusy(false);
    }
  }
  return (
    <form onSubmit={submit} className="card">
      <h2>{title}</h2>
      {mode === "setup" && (
        <label>
          Setup code
          <input type="password" autoComplete="off" name="code" required />
        </label>
      )}
      {mode === "password" && (
        <label>
          Current password
          <input
            type="password"
            autoComplete="current-password"
            name="current"
            required
          />
        </label>
      )}
      {mode !== "password" && mode !== "reset" && (
        <label>
          Username
          <input name="name" autoComplete="username" required />
        </label>
      )}
      <label>
        {mode === "login" ? "Password" : "New password"}
        <input
          name="password"
          type="password"
          autoComplete={mode === "login" ? "current-password" : "new-password"}
          minLength={12}
          required
          placeholder="At least 12 characters"
        />
      </label>
      {error && <p role="alert">{error}</p>}
      <div className="actions">
        <button disabled={busy} className="primary">
          {mode === "login" ? (
            <LogIn />
          ) : mode === "create" ? (
            <UserPlus />
          ) : (
            <KeyRound />
          )}
          {title}
        </button>
      </div>
    </form>
  );
}

export function Users() {
  const [users, setUsers] = useState<User[]>([]),
    [reset, setReset] = useState<User>(),
    [error, setError] = useState("");
  async function refresh() {
    setUsers(await request<User[]>("users"));
    setError("");
  }
  useEffect(() => {
    refresh().catch((e) => setError(message(e)));
  }, []);
  async function change(user: User, remove = false) {
    if (remove && !confirm("Remove viewer " + user.name + "?")) return;
    try {
      await send(
        "users/" + user.id,
        remove ? {} : { disabled: !user.disabled },
        remove ? "DELETE" : "PATCH",
      );
      setReset(undefined);
      await refresh();
    } catch (e) {
      setError(message(e));
    }
  }
  return (
    <main className="page content">
      <h2>Users</h2>
      <p>
        Viewers can see the workspace catalog and agent list. Only the owner can
        use ChatGPT and read conversations.
      </p>
      {error && <p role="alert">{error}</p>}
      <ul>
        {users.map((u) => (
          <li className="member" key={u.id}>
            <div className="grow">
              <strong>{u.name}</strong>
              <code>
                {u.owner ? "Owner" : u.disabled ? "Disabled" : "Viewer"}
              </code>
            </div>
            {!u.owner && (
              <>
                <button
                  className="icon"
                  title="Reset password"
                  aria-label={"Reset password for " + u.name}
                  onClick={() => setReset(reset?.id === u.id ? undefined : u)}
                >
                  <KeyRound />
                </button>
                <button
                  className="icon"
                  title={u.disabled ? "Enable" : "Disable"}
                  aria-label={(u.disabled ? "Enable " : "Disable ") + u.name}
                  onClick={() => change(u)}
                >
                  {u.disabled ? <Unlock /> : <Lock />}
                </button>
                <button
                  className="icon"
                  title="Remove viewer"
                  aria-label={"Remove " + u.name}
                  onClick={() => change(u, true)}
                >
                  <Trash2 />
                </button>
              </>
            )}
          </li>
        ))}
      </ul>
      {reset && <p className="note">Changing password for {reset.name}</p>}
      <Credentials
        key={reset?.id || 0}
        mode={reset ? "reset" : "create"}
        done={async (fields) => {
          await send(
            reset ? "users/" + reset.id : "users",
            Object.fromEntries(fields),
            reset ? "PATCH" : "POST",
          );
          setReset(undefined);
          await refresh();
        }}
      />
    </main>
  );
}
