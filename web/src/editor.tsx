import { useState } from "react";
import { CodeXml, MessagesSquare } from "lucide-react";
import { label, message, RequestError, send, type Workspace } from "./api";

export function EditorButton({ workspace }: { workspace: Workspace }) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const title = "Open in VS Code: " + label(workspace.path);

  async function open(agents = false) {
    if (
      agents &&
      !window.confirm(
        "Allow this VS Code session to use your AgentGate agents? Project scripts and extensions can submit paid requests and edit this repository. Only continue for trusted code.",
      )
    )
      return;
    const tab = window.open("about:blank", "_blank");
    if (!tab) {
      setError("Allow pop-ups to open VS Code in a new tab.");
      return;
    }
    tab.opener = null;
    tab.document.title = "Opening VS Code";
    tab.document.body.textContent = "Opening VS Code...";
    setBusy(true);
    setError("");
    try {
      const { ticket } = await send<{ ticket: string }>(
        "workspaces/" + workspace.id + "/editor",
        { agents },
      );
      const form = tab.document.createElement("form");
      form.method = "post";
      form.action = "http://127.0.0.2:" + location.port + "/open";
      const field = tab.document.createElement("input");
      field.type = "hidden";
      field.name = "ticket";
      field.value = ticket;
      form.append(field);
      tab.document.body.append(form);
      form.submit();
    } catch (e) {
      tab.close();
      setError(message(e));
    } finally {
      setBusy(false);
    }
  }

  return (
    <>
      <button
        className="icon"
        title={title}
        aria-label={title}
        disabled={busy}
        onClick={() => open()}
      >
        <CodeXml />
      </button>
      {workspace.editorTrusted !== false && (
        <button
          className="icon"
          title={"Open in VS Code with agents: " + label(workspace.path)}
          aria-label={"Open in VS Code with agents: " + label(workspace.path)}
          disabled={busy}
          onClick={() => open(true)}
        >
          <MessagesSquare />
        </button>
      )}
      {error && <p role="alert">{error}</p>}
    </>
  );
}

export function EditorTrust({
  workspace,
  refresh,
}: {
  workspace: Workspace;
  refresh: () => Promise<void>;
}) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  async function save(trusted: boolean) {
    setBusy(true);
    setError("");
    const path = "workspaces/" + workspace.id + "/editor/trust";
    try {
      try {
        await send(path, { trusted }, "PUT");
      } catch (e) {
        if (!(e instanceof RequestError) || e.status !== 409) throw e;
        if (!confirm(e.message)) return;
        await send(path, { trusted, confirm: true }, "PUT");
      }
      await refresh();
    } catch (e) {
      setError(message(e));
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="editor-trust">
      <label title="Allow VS Code to run tasks and extensions from this repository.">
        <input
          type="checkbox"
          checked={workspace.editorTrusted !== false}
          disabled={busy}
          onChange={(e) => save(e.target.checked)}
        />
        Trust this repository in VS Code
      </label>
      {error && <p role="alert">{error}</p>}
    </div>
  );
}
