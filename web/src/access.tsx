import { useRef, useState, type FormEvent } from "react";
import { useVisibleRefresh } from "./useVisibleRefresh";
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
  const [role, setRole] = useState("viewer");
  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const form = e.currentTarget;
    setBusy(true);
    try {
      await done(new FormData(form));
      form.reset();
      setRole("viewer");
      setError("");
    } catch (e) {
      setError(message(e));
    } finally {
      setBusy(false);
    }
  }
  return (
    <form onSubmit={submit} className="card">
      <h2>{mode === "create" ? "Add account" : title}</h2>
      {mode === "create" && (
        <label>
          Role
          <select
            name="role"
            value={role}
            onChange={(e) => setRole(e.target.value)}
          >
            <option value="viewer">Viewer</option>
            <option value="developer">Developer</option>
          </select>
        </label>
      )}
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
          {mode === "create" && role === "developer" ? "Add developer" : title}
        </button>
      </div>
    </form>
  );
}

export function Users() {
  const [users, setUsers] = useState<User[]>([]),
    [reset, setReset] = useState<User>(),
    [error, setError] = useState("");
  const userRead = useRef(0);
  async function refresh() {
    const read = ++userRead.current;
    const list = await request<User[]>("users");
    if (read !== userRead.current) return;
    setUsers(list);
    setReset((target) =>
      list.some((u) => u.id === target?.id) ? target : undefined,
    );
    setError("");
  }
  useVisibleRefresh(async () => {
    await refresh().catch((e) => setError(message(e)));
  });
  async function change(user: User, remove = false) {
    if (remove && !confirm("Remove account " + user.name + "?")) return;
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
        The first account created with the setup code is the sole owner. Only
        the owner can manage users and see every task. Developers run Codex and
        DeepSeek in private workspaces with personal ChatGPT accounts and shared
        DeepSeek. Viewers can see the owner's workspace catalog and agent list.
      </p>
      {error && <p role="alert">{error}</p>}
      <ul>
        {users.map((u) => (
          <li className="member" key={u.id}>
            <div className="grow">
              <strong>{u.name}</strong>
              <code>
                {u.owner ? "Owner" : u.developer ? "Developer" : "Viewer"}
                {u.disabled && (
                  <span>
                    {" "}
                    / <span>Disabled</span>
                  </span>
                )}
              </code>
            </div>
            {!u.owner && (
              <>
                <select
                  aria-label={"Role for " + u.name}
                  value={u.developer ? "developer" : "viewer"}
                  onChange={async (event) => {
                    const role = event.target.value;
                    if (
                      !confirm(
                        "Change " +
                          u.name +
                          " to " +
                          role +
                          " and revoke existing sessions?",
                      )
                    )
                      return;
                    try {
                      await send("users/" + u.id, { role }, "PATCH");
                      await refresh();
                    } catch (e) {
                      setError(message(e));
                    }
                  }}
                >
                  <option value="viewer">Viewer</option>
                  <option value="developer">Developer</option>
                </select>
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
                  title="Remove account"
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
