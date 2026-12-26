const vscode = require("vscode");
const http = require("node:http");
const crypto = require("node:crypto");

function request(data) {
  return new Promise((resolve, reject) => {
    const req = http.request(
      {
        socketPath: "/agents.sock",
        method: "POST",
        path: "/",
        headers: { "Content-Type": "application/json" },
      },
      (res) => {
        let body = "";
        res.setEncoding("utf8");
        res.on("data", (chunk) => (body += chunk));
        res.on("error", reject);
        res.on("end", () => {
          if (res.statusCode !== 200)
            return reject(new Error("Agent service unavailable."));
          try {
            resolve(JSON.parse(body));
          } catch (e) {
            reject(e);
          }
        });
      },
    );
    req.setTimeout(data.action === "models" ? 150000 : 15000, () =>
      req.destroy(new Error("Agent timeout.")),
    );
    req.on("error", reject);
    req.end(JSON.stringify(data));
  });
}

exports.activate = (context) => {
  let panel;
  const button = vscode.window.createStatusBarItem(
    vscode.StatusBarAlignment.Right,
    100,
  );
  button.text = "$(comment-discussion) AgentGate";
  button.tooltip = "Open AgentGate chat";
  button.command = "agentgate.chat";
  button.show();
  context.subscriptions.push(
    button,
    vscode.commands.registerCommand("agentgate.chat", () => {
      if (panel) {
        panel.reveal();
        return;
      }
      panel = vscode.window.createWebviewPanel(
        "agentgate.chat",
        "AgentGate",
        vscode.ViewColumn.Beside,
        {
          enableScripts: true,
          retainContextWhenHidden: true,
          localResourceRoots: [context.extensionUri],
        },
      );
      const view = panel.webview;
      panel.onDidDispose(() => (panel = undefined));
      view.onDidReceiveMessage(async (data) => {
        try {
          await view.postMessage(await request(data));
        } catch {
          await view.postMessage({
            error: "Cannot reach AgentGate. Reopen the editor with agents.",
          });
        }
      });
      const nonce = crypto.randomBytes(16).toString("hex");
      const script = view.asWebviewUri(
        vscode.Uri.joinPath(context.extensionUri, "chat.js"),
      );
      view.html = `<!DOCTYPE html><html lang="en"><head>
 <meta http-equiv="Content-Security-Policy" content="default-src 'none'; script-src 'nonce-${nonce}'; style-src 'nonce-${nonce}'">
 <style nonce="${nonce}">
 body{display:flex;flex-direction:column;height:100vh;margin:0;padding:12px;box-sizing:border-box;gap:10px}
 header,footer{display:flex;flex-wrap:wrap;gap:8px;align-items:center}
 select{max-width:100%;min-width:0}
 main{flex:1;overflow:auto;white-space:pre-wrap;overflow-wrap:anywhere}
 article{padding:10px 0;border-bottom:1px solid var(--vscode-panel-border)}
 textarea,select,button{background:var(--vscode-input-background);color:var(--vscode-input-foreground);border:1px solid var(--vscode-input-border,transparent);padding:6px;font:inherit}
 textarea{resize:vertical}button{background:var(--vscode-button-background);color:var(--vscode-button-foreground);cursor:pointer}button:disabled{opacity:.6}
 output{color:var(--vscode-descriptionForeground)}
 </style></head><body>
 <header><select id="agent" aria-label="Agent" disabled></select>
 <select id="connection" aria-label="Codex connection" hidden disabled>
 <option value="subscription">ChatGPT subscription</option>
 <option value="project">Project key (paid API)</option>
 </select><button id="new" title="Start a new chat to switch agents">New chat</button></header>
 <header>
 <select id="model" aria-label="Model" hidden disabled></select>
 <select id="effort" aria-label="Reasoning effort" hidden disabled></select>
 <button id="retry" hidden>Retry models</button>
 </header>
 <main aria-label="Conversation"></main><output role="status"></output>
 <textarea rows="4" placeholder="Ask about this project" aria-label="Message"></textarea>
 <footer><button id="send" disabled>Send</button><button id="stop" hidden>Stop</button></footer>
 <script nonce="${nonce}" src="${script}"></script></body></html>`;
    }),
  );
};
