import { useRef, useState } from "react";
import {
  ArrowLeft,
  ArrowRight,
  GitBranch,
  ListChecks,
  MessageSquare,
  RefreshCw,
  Square,
  Terminal,
} from "lucide-react";
import { message, request, send } from "./api";
import { useVisibleRefresh } from "./useVisibleRefresh";

type Task = {
  id: number;
  actor: string;
  project: string;
  kind: "codex" | "deepseek" | "git" | "openspec";
  action: string;
  chat?: number;
  stoppable?: boolean;
  workspace?: number;
  model?: string;
  effort?: string;
  branch?: string;
  status: string;
  submitted: number;
  started?: number;
  finished?: number;
  reason?: string;
};
type Page = { items: Task[]; next: number; active: number[] };
const labels: Record<string, string> = {
  queued: "Queued",
  running: "Running",
  completed: "Completed",
  failed: "Failed",
  interrupted: "Interrupted",
  canceled: "Canceled",
};
const date = new Intl.DateTimeFormat("en-GB", {
  dateStyle: "medium",
  timeStyle: "medium",
});
function duration(task: Task, now: number) {
  if (!task.started) return "";
  const seconds = Math.max(
    0,
    Math.floor(((task.finished || now) - task.started) / 1000),
  );
  const hours = Math.floor(seconds / 3600),
    minutes = Math.floor(seconds / 60) % 60;
  return [hours && hours + "h", minutes && minutes + "m", (seconds % 60) + "s"]
    .filter(Boolean)
    .join(" ");
}

function TaskRow({
  task,
  now,
  stop,
  busy,
}: {
  task: Task;
  now: number;
  stop: () => void;
  busy: boolean;
}) {
  const agent =
    task.kind === "codex"
      ? "Codex"
      : task.kind === "deepseek"
        ? "DeepSeek"
        : task.kind === "openspec"
          ? "OpenSpec"
          : "Git";
  const name =
    task.kind === "git" || task.kind === "openspec"
      ? agent + " " + (task.action === "addRemote" ? "add remote" : task.action)
      : agent;
  const active = task.status === "running" || task.status === "queued";
  const stopLabel =
    (task.status === "queued" ? "Cancel queued task " : "Stop task ") + task.id;
  return (
    <li className="task-row">
      <span className="tile">
        {task.kind === "git" ? <GitBranch /> : <Terminal />}
      </span>
      <div className="task-info">
        <strong>
          {name} / {task.project}
        </strong>
        <p>
          #{task.id} / {task.actor}
        </p>
        <p>
          {[task.model, task.effort && task.effort + " effort", task.branch]
            .filter(Boolean)
            .join(" / ")}
        </p>
        {task.reason && <p className="task-reason">{task.reason}</p>}
      </div>
      <div className="task-time">
        <p>
          {task.started ? "Started" : "Submitted"}{" "}
          <time>{date.format(task.started || task.submitted)}</time>
        </p>
        {task.finished && (
          <p>
            Finished <time>{date.format(task.finished)}</time>
          </p>
        )}
        {task.started && <p>Duration {duration(task, now)}</p>}
      </div>
      <span className={"task-status " + task.status}>
        <span className="dot" />
        {labels[task.status]}
      </span>
      <div className="task-actions">
        {task.kind === "openspec" && task.workspace && (
          <a
            className="icon"
            title="Open project"
            aria-label={"Open project for task " + task.id}
            href={"#repository/" + task.workspace}
          >
            <ListChecks />
          </a>
        )}
        {task.chat && (
          <a
            className="icon"
            title="Open conversation"
            aria-label={"Open conversation for task " + task.id}
            href={"#chat/" + task.chat}
          >
            <MessageSquare />
          </a>
        )}
        {active && (task.chat || task.stoppable) && (
          <button
            className="icon danger"
            title={stopLabel}
            aria-label={stopLabel}
            disabled={busy}
            onClick={stop}
          >
            <Square />
          </button>
        )}
      </div>
    </li>
  );
}

export function Tasks({ filter }: { filter?: string }) {
  const status = filter && Object.hasOwn(labels, filter) ? filter : "";
  const [cursors, setCursors] = useState<number[]>([]);
  const [data, setData] = useState<Page>();
  const [error, setError] = useState("");
  const [stopping, setStopping] = useState<number>();
  const read = useRef(0);
  const query = new URLSearchParams();
  if (status) query.set("status", status);
  if (cursors.length) query.set("before", String(cursors.at(-1)));
  async function refresh() {
    const id = ++read.current;
    try {
      const result = await request<Page>("tasks?" + query);
      if (id === read.current) {
        setData(result);
        setError("");
      }
    } catch (e) {
      if (id === read.current) setError(message(e));
    }
  }
  useVisibleRefresh(refresh, 2500, query.toString());
  function show(next: number[]) {
    setCursors(next);
    setData(undefined);
    read.current++;
  }
  async function stop(task?: Task) {
    const ids = task ? [task.id] : data?.active;
    if (!ids?.length) return;
    const prompt = task
      ? (task.status === "queued" ? "Cancel" : "Stop") +
        " task #" +
        task.id +
        " in " +
        task.project +
        "?"
      : "Stop all " + ids.length + " active and queued coding tasks?";
    if (!confirm(prompt)) return;
    setStopping(task?.id ?? 0);
    try {
      if (task) await send("tasks/" + task.id + "/stop");
      else await send("tasks/stop", { ids });
      await refresh();
    } catch (e) {
      setError(message(e));
    } finally {
      setStopping(undefined);
    }
  }
  return (
    <section className="task-page card">
      <div className="page content">
        <div className="row task-toolbar">
          <h2>Run history</h2>
          <div className="row">
            {data && data.active.length > 1 && (
              <button
                className="danger"
                disabled={stopping !== undefined}
                onClick={() => stop()}
              >
                <Square />
                Stop all ({data.active.length})
              </button>
            )}
            <select
              aria-label="Task status"
              value={status}
              onChange={(e) => {
                location.hash = e.target.value
                  ? "tasks/" + e.target.value
                  : "tasks";
              }}
            >
              <option value="">All statuses</option>
              {Object.entries(labels).map(([id, label]) => (
                <option key={id} value={id}>
                  {label}
                </option>
              ))}
            </select>
            <button
              type="button"
              className="icon"
              title="Refresh tasks"
              aria-label="Refresh tasks"
              onClick={refresh}
            >
              <RefreshCw />
            </button>
          </div>
        </div>
        {error && <p role="alert">{error}</p>}
        {!data && !error && <p role="status">Loading tasks...</p>}
        {data &&
          (data.items.length ? (
            <ul className="task-list">
              {data.items.map((task) => (
                <TaskRow
                  key={task.id}
                  task={task}
                  now={Date.now()}
                  stop={() => stop(task)}
                  busy={stopping === task.id}
                />
              ))}
            </ul>
          ) : (
            <div className="empty">
              <ListChecks />
              <h3>{status ? "No matching tasks" : "No tasks yet"}</h3>
              <p>
                {status
                  ? "Select a different status."
                  : "New runs will appear here after you start a task."}
              </p>
            </div>
          ))}
        {(!!cursors.length || !!data?.next) && (
          <div className="actions">
            <button
              className="icon"
              disabled={!cursors.length}
              title="Newer tasks"
              aria-label="Newer tasks"
              onClick={() => show(cursors.slice(0, -1))}
            >
              <ArrowLeft />
            </button>
            <span>Page {cursors.length + 1}</span>
            <button
              className="icon"
              disabled={!data?.next}
              title="Older tasks"
              aria-label="Older tasks"
              onClick={() => show([...cursors, data!.next])}
            >
              <ArrowRight />
            </button>
          </div>
        )}
      </div>
    </section>
  );
}
