import type { DeepStatus } from "./settings";
import { ChatMarkdown } from "./ChatMarkdown";
import { GitButton } from "./git";
import { useEffect, useRef, useState, type FormEvent } from "react";
import {
  ArrowUp,
  Square,
  Plus,
  MessageSquare,
  RefreshCw,
  LogIn,
  LogOut,
  Check,
  X,
  Terminal,
  GitBranch,
  FilePenLine,
  ListChecks,
  FileDiff,
  Wrench,
  ChevronRight,
  FileOutput,
  ShieldCheck,
  Copy,
  ChevronDown,
} from "lucide-react";
import { EditorButton } from "./editor";
import { request, message, label, send, type Workspace } from "./api";
type Model = {
  model: string;
  displayName: string;
  isDefault: boolean;
  defaultReasoningEffort: string;
  supportedReasoningEfforts: { reasoningEffort: string }[];
};
type Choice = { model: string; effort: string };
type Agent = "codex" | "deepseek";
type Preferences = Partial<Record<Agent, Choice>> & { agent?: Agent };
type Provider = {
  account?: { type: string; planType: string };
  models?: Model[];
  device?: { verificationUrl: string; userCode: string };
};
export function AgentAccount({
  onReady,
}: { onReady?: (v: Provider) => void } = {}) {
  const [state, setState] = useState<Provider>(),
    [error, setError] = useState(""),
    [busy, setBusy] = useState(false);
  async function load(action = "") {
    setBusy(true);
    try {
      const value = action
        ? await send<Provider>("codex/" + action)
        : await request<Provider>("codex");
      const next = value || (await request<Provider>("codex"));
      setState(next);
      if (next.models?.length) onReady?.(next);
      setError("");
    } catch (e) {
      setError(message(e));
    } finally {
      setBusy(false);
    }
  }
  useEffect(() => {
    void load(onReady ? "login" : "");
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
            private. If OpenAI blocks device codes, enable device code sign-in
            under ChatGPT Settings / Security. Then cancel here and start again.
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
              confirm("Disconnect your ChatGPT account from this server?") &&
              load("logout")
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
  projectAPI?: boolean;
  actor?: number;
  project?: string;
  provider?: "codex" | "deepseek";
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
  task?: number;
  reason?: string;
  preview?: string;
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
const activities = {
  command: [Terminal, "Command"],
  output: [FileOutput, "Result"],
  files: [FilePenLine, "Files"],
  diff: [FileDiff, "Changes"],
  plan: [ListChecks, "Plan"],
  git: [GitBranch, "Git"],
  request: [ShieldCheck, "Approval"],
  decision: [ShieldCheck, "Decision"],
  tool: [Wrench, "Tool"],
} as const;
function Activity({ entry }: { entry: Entry }) {
  const { kind, body } = entry;
  const [Icon, label] = Object.hasOwn(activities, kind)
    ? activities[kind as keyof typeof activities]
    : activities.tool;
  const [first, second] = body.split("\n", 2);
  const failed = kind === "output" && /^(failed|error|declined)/i.test(first);
  const open =
    kind === "plan" ||
    kind === "git" ||
    failed ||
    (kind === "output" && body.length < 350 && !!second);
  return (
    <details className={"activity" + (failed ? " failed" : "")} open={open}>
      <summary>
        <ChevronRight className="expand" />
        <Icon />
        <strong>{label}</strong>
        <span>{first.slice(0, 160)}</span>
      </summary>
      {kind === "diff" ? (
        <pre className="activity-diff">
          {body.split("\n").map((line, i) => (
            <span
              key={i}
              className={
                line.startsWith("+")
                  ? "added"
                  : line.startsWith("-")
                    ? "removed"
                    : ""
              }
            >
              {line}
              {"\n"}
            </span>
          ))}
        </pre>
      ) : (
        <pre>{body}</pre>
      )}
    </details>
  );
}
function Transcript({
  entries,
  agent,
  preview,
  model,
}: {
  model?: string;
  entries: Entry[];
  agent: string;
  preview: string;
}) {
  const view = useRef<HTMLDivElement>(null),
    follow = useRef(true);
  useEffect(() => {
    const el = view.current;
    if (el && follow.current) el.scrollTop = el.scrollHeight;
  }, [entries, preview]);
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
              <strong>{e.kind === "user" ? "You" : agent}</strong>
              {e.kind !== "user" && model && <small>{model}</small>}
              <time>{new Date(e.created * 1000).toLocaleTimeString()}</time>
              <a
                className="message-id"
                href="https://github.com/VeryComplexAndLongName/AgentGate/blob/main/docs/workflows.md#workspaces-and-coding-agents"
                target="_blank"
                rel="noreferrer"
                title="Chat message help"
              >
                AG-CHAT-{e.id}
              </a>
              <button
                title="Copy message"
                aria-label="Copy message"
                className="icon"
                onClick={() => navigator.clipboard.writeText(e.body)}
              >
                <Copy />
              </button>
            </div>
            <ChatMarkdown body={e.body} />
          </article>
        ) : e.kind === "error" ? (
          <p role="alert" key={e.id}>
            {e.body}
          </p>
        ) : (
          <Activity key={e.id} entry={e} />
        ),
      )}
      {preview && (
        <article aria-busy="true">
          <div className="row">
            <strong>{agent}</strong>
            <span>Writing...</span>
          </div>
          <ChatMarkdown body={preview} />
        </article>
      )}
    </div>
  );
}
function Picker({
  name,
  options,
  value,
  choose,
}: {
  name: string;
  options: { label: string; value: string }[];
  value: string;
  choose: (id: string) => void;
}) {
  const ref = useRef<HTMLDialogElement>(null);
  const current = options.find((o) => o.value === value)?.label || value;
  return (
    <>
      <button
        type="button"
        className="picker"
        title={name + " - " + current}
        aria-label={name + " - " + current}
        aria-haspopup="dialog"
        onClick={() => ref.current?.showModal()}
      >
        <span>{current}</span>
        <ChevronDown />
      </button>
      <dialog className="options" ref={ref} aria-label={name}>
        <div className="row">
          <h2>{name}</h2>
          <button
            type="button"
            className="icon"
            title="Close"
            aria-label="Close"
            onClick={() => ref.current?.close()}
          >
            <X />
          </button>
        </div>
        {options.map((o) => (
          <button
            type="button"
            key={o.value}
            aria-pressed={value === o.value}
            onClick={() => {
              choose(o.value);
              ref.current?.close();
            }}
          >
            {o.label}
            {value === o.value && <Check />}
          </button>
        ))}
      </dialog>
    </>
  );
}

function SignIn({
  ready,
  close,
}: {
  ready: (v: Provider) => void;
  close: () => void;
}) {
  const ref = useRef<HTMLDialogElement>(null);
  useEffect(() => {
    ref.current?.showModal();
  }, []);
  return (
    <dialog
      ref={ref}
      className="connect"
      aria-label="Connect ChatGPT"
      onCancel={close}
    >
      <div className="row">
        <span>Your draft will stay here while you sign in.</span>
        <button
          type="button"
          title="Close"
          aria-label="Close"
          className="icon"
          onClick={close}
        >
          <X />
        </button>
      </div>
      <AgentAccount onReady={ready} />
    </dialog>
  );
}

export function Chat({
  agents,
  panel,
  userID,
  developer,
  route,
  editor,
  workspaces,
}: {
  developer?: boolean;
  userID: number;
  agents: string[];
  panel?: boolean;
  route: string;
  editor?: boolean;
  workspaces: Workspace[];
}) {
  const [history, setHistory] = useState(false);
  const [preferences, setPreferences] = useState<Preferences>({});
  const [preferenceError, setPreferenceError] = useState("");
  const writes = useRef(Promise.resolve());
  const revision = useRef(0);
  const [newChat, setNewChat] = useState(0);
  const [threads, setThreads] = useState<Thread[]>([]),
    [provider, setProvider] = useState<Provider>(),
    [error, setError] = useState("");
  const [observed, setObserved] = useState<{ id: number; status: string }>();
  const id = Number(route) || 0;
  const active = threads.find((t) => t.id === id);
  useEffect(() => {
    if (id) return;
    let disposed = false;
    async function refresh() {
      const current = revision.current;
      await writes.current;
      try {
        const saved = await request<Preferences>("preferences/models");
        if (!disposed && current === revision.current) {
          setPreferences(saved);
          setPreferenceError("");
        }
      } catch {
        if (!disposed && current === revision.current)
          setPreferenceError("Could not load chat preferences.");
      }
    }
    void refresh();
    window.addEventListener("focus", refresh);
    return () => {
      disposed = true;
      window.removeEventListener("focus", refresh);
    };
  }, [id, newChat, userID]);
  function saveAgent(agent: Agent) {
    setPreferences((current) => ({ ...current, agent }));
    persist("preferences/agent", { agent });
  }
  function saveChoice(agent: Agent, choice: Choice) {
    setPreferences((current) => ({ ...current, [agent]: choice }));
    persist("preferences/models", { provider: agent, ...choice });
  }
  function persist(path: string, body: object) {
    revision.current++;
    writes.current = writes.current.then(async () => {
      try {
        await send(path, body, "PUT");
        setPreferenceError("");
      } catch {
        setPreferenceError("Could not save chat preferences.");
      }
    });
  }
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
  const [project, setProject] = useState<DeepStatus>();
  const [projectError, setProjectError] = useState("");
  const [useProject, setUseProject] = useState(false);
  const shared = id ? active?.projectAPI : !developer && useProject;
  const projectAvailable =
    !!project?.enabled &&
    project.saved &&
    !project.unavailable &&
    !projectError;
  useEffect(() => {
    setUseProject(false);
  }, [route, selected, userID]);
  useEffect(() => {
    if (!agents.includes("codex") || (developer && !shared)) return;
    let stopped = false;
    const load = () =>
      request<DeepStatus>("settings/openai")
        .then((value) => {
          if (!stopped) {
            setProject(value);
            setProjectError("");
          }
        })
        .catch((e) => {
          if (!stopped) setProjectError(message(e));
        });
    void load();
    window.addEventListener("focus", load);
    return () => {
      stopped = true;
      window.removeEventListener("focus", load);
    };
  }, [route, agents.includes("codex"), developer, shared]);
  const [connectionError, setConnectionError] = useState("");
  const [connecting, setConnecting] = useState(false);
  const [lookup, refreshProvider] = useState(0);
  useEffect(() => {
    if (connecting || shared || !agents.includes("codex")) return;
    let stopped = false;
    function read() {
      request<Provider>("codex")
        .then((next) => {
          if (!stopped) {
            setProvider(next);
            setConnectionError("");
          }
        })
        .catch((e) => {
          if (!stopped) setConnectionError(message(e));
        });
    }
    read();
    window.addEventListener("focus", read);
    return () => {
      stopped = true;
      window.removeEventListener("focus", read);
    };
  }, [connecting, lookup, shared, route, agents.includes("codex")]);
  return (
    <section className="chat card">
      <div className="row chat-heading">
        <div className="grow">
          <h2>Agent chat</h2>
          <p className="note">
            {active?.project ||
              workspaces.find((w) => w.id === selected)?.path ||
              "Select or add a workspace"}
          </p>
        </div>
        {editor &&
          workspaces
            .filter((w) => w.id === selected)
            .map((w) => <EditorButton key={w.id} workspace={w} />)}
        <button
          className="icon"
          aria-label="New chat"
          title="New chat"
          onClick={() => {
            setHistory(false);
            setUseProject(false);
            setNewChat((n) => n + 1);
            location.hash = "chat/new-" + (selected || 0);
          }}
        >
          <Plus />
        </button>
        <button
          className="icon"
          aria-expanded={history}
          aria-label="Conversations"
          title="Conversations"
          onClick={() => setHistory(!history)}
        >
          <MessageSquare />
        </button>
      </div>
      {connecting && (
        <SignIn
          ready={(value) => {
            setProvider(value);
            setConnectionError("");
            setConnecting(false);
          }}
          close={() => setConnecting(false)}
        />
      )}
      {history && (
        <aside>
          <div className="row">
            <h2>Conversations</h2>
          </div>
          {error && <p role="alert">{error}</p>}
          {threads.map((t) => (
            <a
              key={t.id}
              title={t.title}
              aria-current={t.id === id ? "page" : undefined}
              href={"#chat/" + t.id}
              onClick={() => setHistory(false)}
            >
              <b>{t.title}</b>
              <small>
                {t.provider === "deepseek" ? "DeepSeek / " : ""}
                {label(
                  t.project ||
                    workspaces.find((w) => w.id === t.workspace)?.path ||
                    "",
                )}{" "}
                /{" "}
                {observed?.id === t.id && id === t.id
                  ? observed.status
                  : t.status}
              </small>
            </a>
          ))}
        </aside>
      )}
      {!workspaces.length && !id ? (
        <p className="note">Add a coding workspace first.</p>
      ) : id && !active ? (
        <p>Looking up conversation...</p>
      ) : (
        <Conversation
          key={route + "/" + selected + "/" + newChat}
          draftKey={
            "agentgate:draft:" +
            userID +
            ":" +
            (id ? "chat:" + id : "new:" + selected)
          }
          developer={developer}
          agents={agents}
          panel={panel}
          readOnly={!!active?.actor && active.actor !== userID}
          thread={active}
          onStatus={setObserved}
          workspace={selected}
          workspaces={workspaces}
          preferences={preferences}
          saveAgent={saveAgent}
          saveChoice={saveChoice}
          preferenceError={preferenceError}
          shared={!!shared}
          projectAvailable={projectAvailable}
          chooseProject={setUseProject}
          models={
            shared
              ? projectAvailable
                ? [
                    {
                      model: "",
                      displayName: "Codex default",
                      isDefault: true,
                      supportedReasoningEfforts: [],
                      defaultReasoningEffort: "",
                    },
                  ]
                : undefined
              : provider?.models
          }
          connectionError={
            shared
              ? projectError ||
                (project &&
                (!project.enabled || !project.saved || project.unavailable)
                  ? "This conversation requires its original project connection."
                  : "")
              : connectionError ||
                (provider?.account?.type === "chatgpt" &&
                !provider.models?.length
                  ? "No models available for this account."
                  : "")
          }
          checking={
            shared ? !project && !projectError : !provider && !connectionError
          }
          connect={() => setConnecting(true)}
          retryConnection={() => refreshProvider((n) => n + 1)}
        />
      )}
    </section>
  );
}
const deepModels: Model[] = [
  ["deepseek-flash", "DeepSeek V4.1 Flash"],
  ["deepseek-v4-pro", "DeepSeek V4 Pro"],
].map(([model, displayName], i) => ({
  model,
  displayName,
  isDefault: i === 0,
  defaultReasoningEffort: "high",
  supportedReasoningEfforts: ["off", "low", "high", "max"].map(
    (reasoningEffort) => ({ reasoningEffort }),
  ),
}));
function Conversation({
  preferences,
  saveAgent,
  saveChoice,
  preferenceError,
  shared,
  projectAvailable,
  chooseProject,
  agents,
  panel,
  draftKey,
  developer,
  readOnly,
  checking: codexChecking,
  connect,
  retryConnection,
  onStatus,
  thread,
  workspace,
  workspaces,
  models: codexModels,
  connectionError: codexError,
}: {
  draftKey: string;
  preferences: Preferences;
  saveAgent: (agent: Agent) => void;
  saveChoice: (agent: Agent, choice: Choice) => void;
  preferenceError: string;
  shared: boolean;
  projectAvailable: boolean;
  chooseProject: (value: boolean) => void;
  developer?: boolean;
  readOnly: boolean;
  agents: string[];
  panel?: boolean;
  thread?: Thread;
  onStatus: (value: { id: number; status: string }) => void;
  workspace: number;
  workspaces: Workspace[];
  models?: Model[];
  connectionError: string;
  checking: boolean;
  connect: () => void;
  retryConnection: () => void;
}) {
  const agent: Agent = thread
    ? thread.provider || "codex"
    : preferences.agent && agents.includes(preferences.agent)
      ? preferences.agent
      : agents.includes("deepseek")
        ? "deepseek"
        : "codex";
  const deep = agent === "deepseek",
    agentName = deep ? "DeepSeek" : "Codex";
  const [state, setState] = useState<DeepStatus>();
  const [deepError, setDeepError] = useState("");
  useEffect(() => {
    if (!deep || readOnly) return;
    let disposed = false;
    function load() {
      request<DeepStatus>("settings/deepseek")
        .then((value) => {
          if (!disposed) {
            setState(value);
            setDeepError("");
          }
        })
        .catch((e) => {
          if (!disposed) setDeepError(message(e));
        });
    }
    load();
    window.addEventListener("focus", load);
    return () => {
      disposed = true;
      window.removeEventListener("focus", load);
    };
  }, [deep, readOnly]);
  const checking = deep ? !state && !deepError : codexChecking;
  const connectionError = deep
    ? deepError ||
      (state && !state.enabled
        ? "DeepSeek worker unavailable."
        : state?.invalid
          ? "DeepSeek rejected this key. Replace it in Settings."
          : state?.unavailable
            ? "Cannot open the saved DeepSeek key."
            : "")
    : codexError;
  const models = deep
    ? state?.enabled &&
      state.saved &&
      !state.invalid &&
      !state.unavailable &&
      !deepError
      ? deepModels
      : undefined
    : codexModels;
  const [override, setOverride] = useState<Choice>();
  const choice = override || thread || preferences[agent];
  const selected =
    models?.find((m) => m.model === choice?.model) ||
    models?.find((m) => m.isDefault) ||
    models?.[0];
  const levels = selected?.supportedReasoningEfforts || [];
  const level =
    selected?.model === choice?.model &&
    levels.some((e) => e.reasoningEffort === choice?.effort)
      ? choice?.effort || ""
      : selected?.defaultReasoningEffort || levels[0]?.reasoningEffort || "";
  function choose(model: string, effort: string) {
    const next = { model, effort };
    if (thread) setOverride(next);
    saveChoice(agent, next);
  }
  const [entries, setEntries] = useState<Entry[]>([]),
    [pending, setPending] = useState<Prompt | null>(null),
    [status, setStatus] = useState(thread?.status || "");
  const [error, setError] = useState(""),
    [retry, setRetry] = useState(""),
    [busy, setBusy] = useState(false),
    [draft, setDraft] = useState(() => {
      try {
        return sessionStorage.getItem(draftKey) || "";
      } catch {
        return "";
      }
    });
  function updateDraft(text: string) {
    setDraft(text);
    try {
      if (text) sessionStorage.setItem(draftKey, text);
      else sessionStorage.removeItem(draftKey);
    } catch {
      /* Storage is optional in private sessions. */
    }
  }
  const id = thread?.id,
    running = status === "running" || status === "queued",
    cursor = useRef(0);
  const [task, setTask] = useState<number>();
  const [reason, setReason] = useState("");
  const [preview, setPreview] = useState("");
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
        setPreview(
          !feed.more && feed.status === "running" ? feed.preview || "" : "",
        );
        setStatus(feed.status);
        setTask(feed.task);
        setReason(feed.reason || "");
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
      const result = await send<{ id: number; task?: number; status?: string }>(
        action === "interrupt" && task
          ? "tasks/" + task + "/stop"
          : id
            ? "chats/" + id + "/" + action
            : "chats",
        body,
      );
      if (action === "messages") {
        updateDraft("");
        setStatus(result.status || "running");
        setTask(result.task);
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
    if (busy || running || checking || !agents.includes(agent)) return;
    if (!selected) {
      if (deep || shared) return;
      if (connectionError) retryConnection();
      else connect();
      return;
    }
    if (!draft.trim()) return;
    void act("messages", {
      provider: agent,
      connection:
        !id && !deep && !developer
          ? shared
            ? "project"
            : "subscription"
          : undefined,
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
          className="agent-choice"
          aria-label="Coding agent"
          title={id ? "Use New chat to switch agents" : "Choose a coding agent"}
          value={agent}
          disabled={!!id || busy}
          onChange={(e) => {
            saveAgent(e.target.value === "deepseek" ? "deepseek" : "codex");
            chooseProject(false);
            setError("");
          }}
        >
          {(agents.includes("codex") || (id && agent === "codex")) && (
            <option value="codex">
              {id && !developer && !readOnly
                ? shared
                  ? "Codex / Project key"
                  : "Codex / ChatGPT"
                : "Codex"}
            </option>
          )}
          {(agents.includes("deepseek") || (id && agent === "deepseek")) && (
            <option value="deepseek">DeepSeek</option>
          )}
        </select>
        {!id && !developer && !readOnly && !deep && (
          <select
            aria-label="Codex connection"
            disabled={busy}
            value={shared ? "project" : "subscription"}
            onChange={(e) => {
              chooseProject(e.target.value === "project");

              setError("");
            }}
          >
            <option value="subscription">ChatGPT subscription</option>
            <option value="project" disabled={!projectAvailable}>
              Project key (paid API)
            </option>
          </select>
        )}
        {readOnly ? (
          <span>{thread?.project} / Read only</span>
        ) : (
          <select
            aria-label="Workspace"
            disabled={!!id}
            value={workspace}
            onChange={(e) => (location.hash = "chat/new-" + e.target.value)}
          >
            {workspaces.map((w) => (
              <option key={w.id} value={w.id} title={w.path}>
                {label(w.path)}
              </option>
            ))}
          </select>
        )}
        {!developer &&
          !readOnly &&
          workspaces
            .filter((w) => w.id === workspace)
            .map((w) => <GitButton key={w.id} workspace={w} chat={panel} />)}
        <span role="status" className={running ? "ready" : ""}>
          {pending ? "Waiting for you" : status || "New chat"}
        </span>
      </div>
      {!id ? (
        <div className="start">
          <Terminal />
          <h2>What should {agentName} work on?</h2>
          <p>
            {deep
              ? "DeepSeek API usage is billed separately. "
              : shared
                ? "Codex uses the shared OpenAI project. "
                : ""}
            Work runs on the server. You can close this tab and return later.
          </p>
        </div>
      ) : (
        <Transcript
          entries={entries}
          agent={agentName}
          preview={preview}
          model={[thread?.model, thread?.effort].filter(Boolean).join(" / ")}
        />
      )}
      {(error || retry) && <p role="alert">{error || retry}</p>}
      {status === "queued" && (
        <p role="status">
          {reason || "Waiting for a worker."}{" "}
          <a className="link" href="#tasks">
            View tasks
          </a>
        </p>
      )}
      {pending && (
        <div className="approval" key={pending.id}>
          <strong>
            {agentName} requests your input / {pending.kind}
          </strong>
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
      {readOnly ? (
        running && (
          <button
            type="button"
            className="danger"
            disabled={busy}
            onClick={() => act("interrupt")}
          >
            Stop task
          </button>
        )
      ) : (
        <>
          {connectionError && <p role="alert">{connectionError}</p>}
          {preferenceError && <p role="alert">{preferenceError}</p>}
          <form className="compose" onSubmit={submit}>
            <textarea
              rows={3}
              placeholder={
                "Ask " + agentName + " to edit files or run tests..."
              }
              aria-label="Message"
              aria-describedby="send-hint"
              value={draft}
              onChange={(e) => updateDraft(e.target.value)}
              disabled={
                ((deep || shared) && !selected) || !agents.includes(agent)
              }
              onKeyDown={(e) => {
                if (
                  e.key === "Enter" &&
                  !e.shiftKey &&
                  !e.nativeEvent.isComposing &&
                  !e.repeat &&
                  !e.ctrlKey &&
                  !e.altKey &&
                  !e.metaKey
                ) {
                  e.preventDefault();
                  e.currentTarget.form?.requestSubmit();
                }
              }}
            />
            <div className="row">
              {selected && !shared && (
                <Picker
                  name="Model"
                  value={selected.model}
                  options={models!.map((m) => ({
                    value: m.model,
                    label: m.displayName || m.model,
                  }))}
                  choose={(id) => {
                    const next = models!.find((item) => item.model === id)!;
                    const levels = next.supportedReasoningEfforts || [];
                    choose(
                      id,
                      levels.length
                        ? next.defaultReasoningEffort ||
                            levels[0].reasoningEffort
                        : "",
                    );
                  }}
                />
              )}
              {levels.length > 0 && (
                <Picker
                  name="Reasoning effort"
                  value={level || levels[0].reasoningEffort}
                  options={levels.map((l) => ({
                    label: l.reasoningEffort,
                    value: l.reasoningEffort,
                  }))}
                  choose={(effort) => choose(selected!.model, effort)}
                />
              )}
              {deep && !selected && !running && developer && (
                <span>Ask the owner to configure DeepSeek.</span>
              )}
              {deep && !selected && !running && !developer && (
                <a className="link" href="#settings">
                  {checking
                    ? "Checking DeepSeek..."
                    : "Set up DeepSeek in Settings"}
                </a>
              )}
              {!deep && !shared && !selected && !running && (
                <button
                  type="button"
                  className="primary"
                  disabled={checking}
                  onClick={connectionError ? retryConnection : connect}
                >
                  {connectionError ? <RefreshCw /> : <LogIn />}
                  {checking
                    ? "Checking ChatGPT..."
                    : connectionError
                      ? "Retry connection"
                      : "Sign in with ChatGPT"}
                </button>
              )}
              {running ? (
                <button
                  type="button"
                  className="icon danger"
                  title={
                    status === "queued" ? "Cancel queued task" : "Stop task"
                  }
                  aria-label={
                    status === "queued" ? "Cancel queued task" : "Stop task"
                  }
                  disabled={busy}
                  onClick={() => act("interrupt")}
                >
                  <Square />
                </button>
              ) : (
                selected && (
                  <button
                    className="icon primary"
                    title="Send message (Enter)"
                    aria-label="Send message"
                    disabled={busy || !draft.trim() || !agents.includes(agent)}
                  >
                    <ArrowUp />
                  </button>
                )
              )}
            </div>
            <small id="send-hint">
              {!selected &&
              !running &&
              !checking &&
              !connectionError &&
              !deep &&
              !shared
                ? "Connect to choose a model and send your draft."
                : id && !running && agents.length > 1
                  ? "Use New chat to switch agents."
                  : "Enter to send / Shift+Enter for a new line"}
            </small>
          </form>
        </>
      )}
    </section>
  );
}
