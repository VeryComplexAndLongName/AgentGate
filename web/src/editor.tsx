import { useState } from "react";
import { CodeXml } from "lucide-react";
import { label, message, send, type Workspace } from "./api";

export function EditorButton({ workspace }: { workspace: Workspace }) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const title = "Open in VS Code: " + label(workspace.path);

  async function open() {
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
        onClick={open}
      >
        <CodeXml />
      </button>
      {error && <p role="alert">{error}</p>}
    </>
  );
}
