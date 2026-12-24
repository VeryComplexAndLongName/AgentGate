import { useEffect, useRef, useState } from "react";
import { Check, Play, X } from "lucide-react";
import { message, request, send } from "./api";
import { useVisibleRefresh } from "./useVisibleRefresh";
import "./stages.css";

export type StageResult = {
  head: string;
  branch: string;
  task: number;
  notice?: string;
  tests?: {
    status: "passed" | "failed" | "inspection";
    package?: string;
    durationMs: number;
    output?: string;
  };
  error?: string;
  preview?: {
    stage: string;
    change: string;
    applied: boolean;
    edits:
      { path: string; before: string | null; after: string | null }[] | null;
  };
};

const stages = [
  ["propose", "Propose"],
  ["review", "Review"],
  ["update", "Update plan"],
  ["apply", "Apply"],
  ["verify", "Verify"],
  ["archive", "Archive"],
];

type Props = {
  path: string;
  branch: string;
  head: string;
  change: string;
  agents: string[];
  author?: string;
  latest?: number;
  refresh: () => Promise<void>;
  onError: (text: string) => void;
};

export function Stages({
  path,
  branch,
  head,
  change,
  agents,
  author,
  latest,
  refresh,
  onError,
}: Props) {
  const dialog = useRef<HTMLDialogElement>(null);
  const [stage, setStage] = useState("review");
  const [agent, setAgent] = useState(agents[0]);
  const [files, setFiles] = useState("");
  const [note, setNote] = useState("");
  const [reviewed, setReviewed] = useState(false);
  const [id, setID] = useState<number>();
  const [busy, setBusy] = useState(false);
  const [result, setResult] = useState<StageResult>();
  const [error, setError] = useState("");
  const paths = files
    .split("\n")
    .map((x) => x.trim())
    .filter(Boolean);
  const archive = stage === "archive";
  const needsReview = archive || stage === "apply";
  const withFiles = stage === "apply" || stage === "verify";
  const provider = agents.includes(agent) ? agent : agents[0];
  const preview = result?.preview;
  const edits = preview?.edits ?? [];
  const running = !!id && !result;
  const sameRevision = result?.branch === branch && result?.head === head;
  useEffect(() => {
    if (latest && !id && !result) {
      setID(latest);
    }
  }, [latest, id, result]);
  useVisibleRefresh(
    async () => {
      if (!id || result) return;
      try {
        const data = await request<{ status: string; result?: StageResult }>(
          path + "/stages/" + id,
        );
        if (data.status === "running") return;
        setResult(
          data.result || {
            task: id,
            branch,
            head,
            error: "Stage " + data.status,
          },
        );
      } catch (e) {
        setError(message(e));
      }
    },
    1200,
    String(id),
  );
  async function launch() {
    if (!archive && !provider) return;
    setBusy(true);
    setError("");
    try {
      const next = await send<{ task: number }>(path, {
        action: stage,
        branch,
        head,
        confirm: true,
        change,
        reviewed,
        ...(archive
          ? {}
          : { agent: provider, note, paths: withFiles ? paths : [] }),
      });
      setID(next.task);
      setResult(undefined);
      setReviewed(false);
      dialog.current?.close();
    } catch (e) {
      setError(message(e));
    } finally {
      setBusy(false);
    }
  }
  async function apply() {
    if (
      !preview ||
      !result ||
      !sameRevision ||
      preview.applied ||
      !edits.length
    )
      return;
    if (
      !confirm(
        "Apply these reviewed files to " +
          branch +
          "?\n" +
          edits.map((e) => e.path).join("\n"),
      )
    )
      return;
    setBusy(true);
    try {
      await send(path, {
        action: "write",
        branch,
        head,
        confirm: true,
        reviewed: true,
        task: result.task,
      });
      setResult({ ...result, preview: { ...preview, applied: true } });
      await refresh();
    } catch (e) {
      onError(message(e));
    } finally {
      setBusy(false);
    }
  }
  return (
    <section className="card stage-panel">
      <h2>Workbench runs</h2>
      <div className="row">
        <button
          disabled={!change || !author || busy || running}
          onClick={() => {
            setReviewed(false);
            setError("");
            dialog.current?.showModal();
          }}
        >
          <Play />
          Prepare run
        </button>
        <a href="#tasks" className="link">
          Server tasks
        </a>
      </div>
      {!change && <p>Select an active change to prepare a run.</p>}
      {!author && <p>Set the local Git author first.</p>}
      {running && (
        <p role="status">Task #{id} is running. You can leave this page.</p>
      )}
      {error && !dialog.current?.open && <p role="alert">{error}</p>}
      {result && (
        <div className="stage-output">
          <p>
            Task #{result.task}{" "}
            {preview && " / " + preview.change + " / " + preview.stage}
          </p>
          {result.error && <p role="alert">{result.error}</p>}
          {result.tests && (
            <details open={result.tests.status === "failed"}>
              <summary>
                {result.tests.status === "inspection"
                  ? "Inspection only. No project tests ran."
                  : `Go tests ${result.tests.status} / ${result.tests.package || "Setup"} / ${(result.tests.durationMs / 1000).toFixed(1)} s`}
              </summary>
              {result.tests.output && <pre>{result.tests.output}</pre>}
            </details>
          )}
          {result.notice && <pre>{result.notice}</pre>}
          {edits.map((e) => (
            <details key={e.path} open>
              <summary>{e.path}</summary>
              <div className="stage-comparison">
                <div>
                  <strong>Before</strong>
                  <pre>{e.before ?? "New file"}</pre>
                </div>
                <div>
                  <strong>After</strong>
                  <pre>{e.after ?? "Removed"}</pre>
                </div>
              </div>
            </details>
          ))}
          {!!edits.length &&
            preview &&
            (preview.applied ? (
              <p>Applied to the working tree.</p>
            ) : (
              <button disabled={busy || !sameRevision} onClick={apply}>
                <Check />
                Apply reviewed changes
              </button>
            ))}
          {!sameRevision && (
            <p>Refresh the project before running this stage again.</p>
          )}
        </div>
      )}
      <dialog
        ref={dialog}
        className="stage-dialog"
        aria-label="Prepare Workbench run"
      >
        <div className="row">
          <h2>Prepare run</h2>
          <button
            className="icon"
            aria-label="Close"
            title="Close"
            onClick={() => dialog.current?.close()}
          >
            <X />
          </button>
        </div>
        <p>
          {change} / {branch}
        </p>
        <label>
          Stage
          <select
            value={stage}
            onChange={(e) => {
              setStage(e.target.value);
              setReviewed(false);
            }}
          >
            {stages.map(([value, label]) => (
              <option key={value} value={value}>
                {label}
              </option>
            ))}
          </select>
        </label>
        {archive ? (
          <p>
            OpenSpec will prepare an archive and synchronize the specifications
            in a temporary copy. Finish all tasks first.
          </p>
        ) : (
          <>
            <label>
              Agent
              <select
                value={provider || ""}
                onChange={(e) => setAgent(e.target.value)}
              >
                {agents.map((a) => (
                  <option key={a} value={a}>
                    {a === "codex" ? "Codex" : "DeepSeek"}
                  </option>
                ))}
              </select>
            </label>
            {!provider && <a href="#agents">Configure an agent</a>}
            {withFiles && (
              <label>
                Project files, one path per line
                <textarea
                  value={files}
                  onChange={(e) => setFiles(e.target.value)}
                  placeholder="src/example.ts"
                />
              </label>
            )}
            {stage === "verify" && (
              <p>
                Selecting Go files runs all tests in that package offline before
                agent review. Use one package at a time in a trusted project.
                Other files receive inspection only.
              </p>
            )}
            <label>
              Stage note
              <textarea
                value={note}
                maxLength={4000}
                onChange={(e) => setNote(e.target.value)}
              />
            </label>
            <p>
              Paid inference sends the selected change, note and listed files to
              the agent. Review the preview before writing.
            </p>
          </>
        )}
        {needsReview && (
          <label className="stage-check">
            <input
              type="checkbox"
              checked={reviewed}
              onChange={(e) => setReviewed(e.target.checked)}
            />
            I reviewed the{" "}
            {archive ? "implementation and verification" : "plan"}.
          </label>
        )}
        {error && <p role="alert">{error}</p>}
        <button
          className="primary"
          disabled={
            busy ||
            (!archive && !provider) ||
            (needsReview && !reviewed) ||
            (withFiles && (!paths.length || paths.length > 12)) ||
            (!archive && new TextEncoder().encode(note).length > 4000)
          }
          onClick={launch}
        >
          <Play />
          Run stage
        </button>
      </dialog>
    </section>
  );
}
