import { useEffect, useRef, useState, type FormEvent } from "react";
import {
  ArrowUp,
  Square,
  Plus,
  RefreshCw,
  LogIn,
  LogOut,
  Check,
  X,
  Terminal,
  Copy,
} from "lucide-react";
import { request, message, label, send, type Workspace } from "./api";
type Model = {
  model: string;
  displayName: string;
  isDefault: boolean;
  defaultReasoningEffort: string;
  supportedReasoningEfforts: { reasoningEffort: string }[];
};
type Provider = {
  account?: { type: string; planType: string };
  models?: Model[];
  device?: { verificationUrl: string; userCode: string };
};
export function AgentAccount() {
  const [state, setState] = useState<Provider>(),
    [error, setError] = useState(""),
    [busy, setBusy] = useState(false);
  async function load(action = "") {
    setBusy(true);
    try {
      const value = action
        ? await send<Provider>("codex/" + action)
        : await request<Provider>("codex");
      setState(value || (await request<Provider>("codex")));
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
  useEffect(() => {
    if (state?.device && !busy) {
      const t = setTimeout(() => load(), 3500);
      return () => clearTimeout(t);
    }
  }, [state, busy]);
  const signed = state?.account?.type === "chatgpt";
  return (
    <div className="card provider">
      <div className="row">
        <h3>Codex with ChatGPT</h3>
        <button
          className="icon"
          title="Check connection"
          aria-label="Check connection"
          disabled={busy}
          onClick={() => load()}
        >
          <RefreshCw />
        </button>
      </div>
      {state?.device ? (
        <>
          <p>
            Enter this one-time code on the official sign-in page. Keep it
            private.
          </p>
          <code className="device">{state.device.userCode}</code>
          <div className="row">
            <a
              className="link"
              target="_blank"
              rel="noreferrer"
              href={state.device.verificationUrl}
            >
              Open OpenAI sign-in
            </a>
            <button disabled={busy} onClick={() => load("logout")}>
              Cancel
            </button>
          </div>
        </>
      ) : signed ? (
        <div className="row">
          <span className="ready">
            <Check />
            Connected / {state?.account?.planType} / {state?.models?.length}{" "}
            models
          </span>
          <button
            title="Disconnect ChatGPT"
            aria-label="Disconnect ChatGPT"
            className="icon"
            onClick={() =>
              confirm("Sign out of ChatGPT on the server?") && load("logout")
            }
            disabled={busy}
          >
            <LogOut />
          </button>
        </div>
      ) : state ? (
        <>
          <p className="note">
            Connect your own subscription on this server. Usage counts toward
            your ChatGPT limits.
          </p>
          <button
            disabled={busy}
            onClick={() => load("login")}
            className="primary"
          >
            <LogIn />
            Sign in with ChatGPT
          </button>
        </>
      ) : (
        busy && <p>Checking connection...</p>
      )}
      {error && <p role="alert">{error}</p>}
    </div>
  );
}
type Thread = {
  id: number;
  workspace: number;
  title: string;
  status: string;
  model: string;
  effort: string;
};
type Entry = { id: number; kind: string; body: string; created: number };
type Prompt = { id: string; kind: string; detail: string };
type Feed = {
  events: Entry[];
  more: boolean;
  pending: Prompt | null;
  status: string;
};
function append(previous: Entry[], next: Entry[]) {
  const result = previous.slice();
  for (const event of next) {
    const last = result.at(-1);
    if (last?.kind === "delta" && event.kind === "delta")
      result[result.length - 1] = { ...last, body: last.body + event.body };
    else if (last?.kind === "delta" && event.kind === "assistant")
      result[result.length - 1] = event;
    else result.push(event);
  }
  return result;
}
function Transcript({ entries }: { entries: Entry[] }) {
  const view = useRef<HTMLDivElement>(null),
    follow = useRef(true);
  useEffect(() => {
    const el = view.current;
    if (el && follow.current) el.scrollTop = el.scrollHeight;
  }, [entries]);
  return (
    <div
      className="transcript"
      ref={view}
      onScroll={(e) => {
        const el = e.currentTarget;
        follow.current = el.scrollHeight - el.scrollTop - el.clientHeight < 80;
      }}
    >
      {entries.map((e) =>
        ["assistant", "user", "delta"].includes(e.kind) ? (
          <article className={e.kind === "user" ? "mine" : ""} key={e.id}>
            <div className="row">
              <strong>{e.kind === "user" ? "You" : "Codex"}</strong>
              <time>{new Date(e.created * 1000).toLocaleTimeString()}</time>
              <button
                title="Copy message"
                aria-label="Copy message"
                className="icon"
                onClick={() => navigator.clipboard.writeText(e.body)}
              >
                <Copy />
              </button>
            </div>
            {e.body
              .split("\x60\x60\x60")
              .map((part, i) =>
                i % 2 ? <pre key={i}>{part}</pre> : <span key={i}>{part}</span>,
              )}
          </article>
        ) : e.kind === "error" ? (
          <p role="alert" key={e.id}>
            {e.body}
          </p>
        ) : (
          <details key={e.id}>
            <summary>
              {e.kind} / {e.body.slice(0, 95).split("\n")[0]}
            </summary>
            <pre>{e.body}</pre>
          </details>
        ),
      )}
    </div>
  );
}
export function Chat({
  route,
  workspaces,
}: {
  route: string;
  workspaces: Workspace[];
}) {
  const [threads, setThreads] = useState<Thread[]>([]),
    [provider, setProvider] = useState<Provider>(),
    [error, setError] = useState("");
  const [observed, setObserved] = useState<{ id: number; status: string }>();
  const id = Number(route) || 0;
  const active = threads.find((t) => t.id === id);
  const selected =
    active?.workspace || Number(route.split("-")[1]) || workspaces[0]?.id;
  useEffect(() => {
    let stopped = false;
    let timer: number;
    async function refresh() {
      try {
        const data = await request<Thread[]>("chats");
        if (!stopped) {
          setThreads(data);
          setError("");
        }
      } catch (e) {
        if (!stopped) setError(message(e));
      }
      if (!stopped) timer = window.setTimeout(refresh, 4000);
    }
    void refresh();
    return () => {
      stopped = true;
      clearTimeout(timer);
    };
  }, [route]);
  const [connectionError, setConnectionError] = useState("");
  useEffect(() => {
    request<Provider>("codex")
      .then(setProvider)
      .catch((e) => setConnectionError(message(e)));
  }, []);
  return (
    <main className="page chat">
      <aside>
        <div className="row">
          <h2>Conversations</h2>
          <button
            className="icon"
            aria-label="New chat"
            title="New chat"
            onClick={() => (location.hash = "chat/new-" + (selected || 0))}
          >
            <Plus />
          </button>
        </div>
        {error && <p role="alert">{error}</p>}
        {threads.map((t) => (
          <a
            key={t.id}
            title={t.title}
            aria-current={t.id === id ? "page" : undefined}
            href={"#chat/" + t.id}
          >
            <b>{t.title}</b>
            <small>
              {label(workspaces.find((w) => w.id === t.workspace)?.path || "")}{" "}
              /{" "}
              {observed?.id === t.id && id === t.id
                ? observed.status
                : t.status}
            </small>
          </a>
        ))}
      </aside>
      {!workspaces.length ? (
        <a href="#workspaces" className="link">
          Add a Codex workspace first
        </a>
      ) : id && !active ? (
        <p>Looking up conversation...</p>
      ) : (
        <Conversation
          key={route}
          thread={active}
          onStatus={setObserved}
          workspace={selected}
          workspaces={workspaces}
          models={provider?.models}
          connectionError={
            connectionError ||
            (provider && !provider.models?.length
              ? "Connect ChatGPT to send messages."
              : "")
          }
        />
      )}
    </main>
  );
}
function Conversation({
  onStatus,
  thread,
  workspace,
  workspaces,
  models,
  connectionError,
}: {
  thread?: Thread;
  onStatus: (value: { id: number; status: string }) => void;
  workspace: number;
  workspaces: Workspace[];
  models?: Model[];
  connectionError: string;
}) {
  const [model, setModel] = useState(thread?.model || ""),
    [effort, setEffort] = useState(thread?.effort || "");
  const selected =
    models?.find((m) => m.model === model) ||
    models?.find((m) => m.isDefault) ||
    models?.[0];
  const levels = selected?.supportedReasoningEfforts || [];
  const level = levels.some((e) => e.reasoningEffort === effort)
    ? effort
    : selected?.defaultReasoningEffort || "";
  const [entries, setEntries] = useState<Entry[]>([]),
    [pending, setPending] = useState<Prompt | null>(null),
    [status, setStatus] = useState(thread?.status || "");
  const [error, setError] = useState(""),
    [retry, setRetry] = useState(""),
    [busy, setBusy] = useState(false),
    [draft, setDraft] = useState("");
  const id = thread?.id,
    running = status === "running",
    cursor = useRef(0);
  const [reload, recheck] = useState(0);
  useEffect(() => {
    if (!id) return;
    let stopped = false,
      timer: number;
    async function poll() {
      let delay = 2500;
      try {
        const feed = await request<Feed>(
          "chats/" + id + "/events?after=" + cursor.current,
        );
        if (stopped) return;
        if (feed.events.length) {
          cursor.current = feed.events[feed.events.length - 1].id;
          setEntries((old) => append(old, feed.events));
        }
        setStatus(feed.status);
        onStatus({ id: id!, status: feed.status });
        setPending(feed.pending);
        setRetry("");
        delay = feed.more ? 0 : feed.status === "running" ? 450 : 3500;
      } catch (e) {
        if (!stopped) setRetry(message(e) + " Reconnecting...");
      }
      if (!stopped) timer = window.setTimeout(poll, delay);
    }
    void poll();
    return () => {
      stopped = true;
      clearTimeout(timer);
    };
  }, [id, reload]);
  async function act(action: string, body: unknown = {}) {
    setError("");
    setBusy(true);
    try {
      const result = await send<{ id: number }>(
        id ? "chats/" + id + "/" + action : "chats",
        body,
      );
      if (action === "messages") {
        setDraft("");
        setStatus("running");
        location.hash = "chat/" + result.id;
      }
      if (action === "decision") setPending(null);
      recheck((n) => n + 1);
    } catch (e) {
      setError(message(e));
    } finally {
      setBusy(false);
    }
  }
  function submit(e: FormEvent) {
    e.preventDefault();
    if (!selected || !draft.trim() || busy || running) return;
    void act("messages", {
      message: draft,
      workspace,
      model: selected.model,
      effort: levels.length ? level : "",
    });
  }
  return (
    <section className="conversation">
      <div className="row">
        <select
          aria-label="Workspace"
          disabled={!!id}
          value={workspace}
          onChange={(e) => (location.hash = "chat/new-" + e.target.value)}
        >
          {workspaces.map((w) => (
            <option key={w.id} value={w.id}>
              {w.path}
            </option>
          ))}
        </select>
        <span role="status" className={running ? "ready" : ""}>
          {pending ? "Waiting for you" : status || "New chat"}
        </span>
      </div>
      {!id ? (
        <div className="start">
          <Terminal />
          <h2>What should Codex work on?</h2>
          <p>
            Work runs on the server. You can close this tab and return later.
          </p>
        </div>
      ) : (
        <Transcript entries={entries} />
      )}
      {(error || retry) && <p role="alert">{error || retry}</p>}
      {pending && (
        <div className="approval" key={pending.id}>
          <strong>Codex requests your input / {pending.kind}</strong>
          <pre>{pending.detail}</pre>
          {pending.kind === "question" ? (
            <form
              onSubmit={(e) => {
                e.preventDefault();
                void act("decision", {
                  id: pending.id,
                  answer: new FormData(e.currentTarget).get("answer"),
                });
              }}
            >
              <input
                autoComplete="off"
                name="answer"
                required
                aria-label="Answer"
              />
              <button disabled={busy}>Reply</button>
            </form>
          ) : (
            <div className="actions">
              <button
                disabled={busy}
                onClick={() =>
                  act("decision", { id: pending.id, accept: false })
                }
              >
                <X />
                Decline
              </button>
              <button
                disabled={busy}
                onClick={() =>
                  act("decision", { id: pending.id, accept: true })
                }
              >
                <Check />
                Allow once
              </button>
            </div>
          )}
        </div>
      )}
      {connectionError && (
        <a href="#agents" className="link">
          {connectionError} Open Agents
        </a>
      )}
      <form className="compose" onSubmit={submit}>
        <textarea
          rows={3}
          placeholder="Ask Codex to edit files or run tests..."
          aria-label="Message"
          value={draft}
          onChange={(e) => setDraft(e.target.value)}
          onKeyDown={(e) => {
            if (
              e.key === "Enter" &&
              !e.shiftKey &&
              !e.nativeEvent.isComposing
            ) {
              e.preventDefault();
              e.currentTarget.form?.requestSubmit();
            }
          }}
        />
        <div className="row">
          <select
            aria-label="Model"
            value={selected?.model || ""}
            onChange={(e) => {
              setModel(e.target.value);
              setEffort("");
            }}
          >
            {models?.map((m) => (
              <option key={m.model} value={m.model}>
                {m.displayName || m.model}
              </option>
            ))}
          </select>
          {levels.length > 0 && (
            <select
              aria-label="Reasoning effort"
              value={level}
              onChange={(e) => setEffort(e.target.value)}
            >
              {levels.map((l) => (
                <option key={l.reasoningEffort}>{l.reasoningEffort}</option>
              ))}
            </select>
          )}
          {running ? (
            <button
              type="button"
              className="icon danger"
              title="Stop task"
              aria-label="Stop task"
              disabled={busy}
              onClick={() => act("interrupt")}
            >
              <Square />
            </button>
          ) : (
            <button
              className="icon primary"
              title="Send message"
              aria-label="Send message"
              disabled={busy || !selected || !draft.trim()}
            >
              <ArrowUp />
            </button>
          )}
        </div>
      </form>
    </section>
  );
}
