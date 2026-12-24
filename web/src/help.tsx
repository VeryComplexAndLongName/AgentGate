import { ExternalLink } from "lucide-react";
const docs =
  "https://github.com/VeryComplexAndLongName/AgentGate/blob/main/docs/";
const entries = [
  [
    "AG-SRV-001",
    "Server health",
    "Resources",
    "During monitoring",
    "No readings were available. Check the SSH tunnel and server session.",
    "linux.md",
  ],
  [
    "AG-SRV-002",
    "Insufficient resources",
    "Resources",
    "During the profile check",
    "A measured value is below the target or unavailable. Review the highlighted values.",
    "workflows.md#tasks-and-queue",
  ],
  [
    "AG-SRV-003",
    "Workbench detected",
    "Resources",
    "After checking the runtime",
    "The required executables are present. Check the chosen project.",
    "linux.md",
  ],
  [
    "AG-SRV-004",
    "Software missing",
    "Resources",
    "Before installation",
    "The runtime is incomplete. Verify paths and available space.",
    "linux.md",
  ],
  [
    "AG-OSP-001",
    "OpenSpec has not been initialized",
    "Workspace / OpenSpec",
    "During project inspection",
    "The project has no openspec directory. Review the current branch before initialization.",
    "workflows.md#develop-from-an-openspec-change",
  ],
  [
    "AG-OSP-002",
    "Configuration check failed",
    "Workspace / OpenSpec",
    "During project inspection",
    "Check the project path, OpenSpec directories, Git author, permissions and harness. For a planning failure, check the selected agent in Settings.",
    "workflows.md#develop-from-an-openspec-change",
  ],
  [
    "AG-OSP-003",
    "Project structure detected",
    "Workspace / OpenSpec",
    "After checking the project",
    "The expected directories exist. Validate the specifications before running a change.",
    "workflows.md#develop-from-an-openspec-change",
  ],
  [
    "AG-CHAT-001",
    "Chat",
    "Workspace",
    "Before sending",
    "Choose a project, a configured agent, a model and an effort level. Enter sends and Shift+Enter adds a line.",
    "workflows.md#workspaces-and-coding-agents",
  ],
  [
    "AG-TASK-001",
    "Queue",
    "Tasks",
    "When a turn waits",
    "The server checks capacity and rotates accounts. Stop a queued turn from Tasks.",
    "workflows.md#tasks-and-queue",
  ],
  [
    "AG-GIT-001",
    "Git",
    "Workspaces",
    "Before a Git operation",
    "Review the branch, remote and changes. Confirm writes explicitly.",
    "git.md",
  ],
];
export function Help({ id }: { id?: string }) {
  return (
    <main className="page content stack">
      <h1>Help</h1>
      <div className="row">
        <a href={docs + "workflows.md"} target="_blank" rel="noreferrer">
          Feature guide <ExternalLink />
        </a>
        <a href={docs + "linux.md"} target="_blank" rel="noreferrer">
          Linux deployment <ExternalLink />
        </a>
      </div>
      {entries
        .filter((e) => !id || e[0] === id)
        .map(([code, title, where, when, why, path]) => (
          <section className="card" key={code}>
            <h2>
              {title}{" "}
              <a
                className="message-id"
                href={docs + path}
                target="_blank"
                rel="noreferrer"
              >
                {code}
              </a>
            </h2>
            <p>
              {where} / {when}
            </p>
            <p>{why}</p>
          </section>
        ))}
      {id && (
        <a href="#help" className="link">
          All messages
        </a>
      )}
    </main>
  );
}
