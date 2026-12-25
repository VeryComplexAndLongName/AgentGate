const api = acquireVsCodeApi();
const get = (selector) => document.querySelector(selector);
const provider = get("select"),
  message = get("textarea"),
  log = get("main"),
  status = get("output");
const send = get("#send"),
  stop = get("#stop"),
  reset = get("#new");
let chat = 0,
  after = 0,
  reply,
  active = false;
function busy(value) {
  active = value;
  send.disabled = value || !provider.value;
  reset.disabled = value;
  provider.disabled = value || !!chat;
  stop.hidden = !value || !chat;
}
function add(label, text) {
  const row = document.createElement("article");
  const name = document.createElement("strong");
  name.textContent = label;
  const body = document.createElement("div");
  body.textContent = text;
  row.append(name, body);
  log.append(row);
  row.scrollIntoView();
  return body;
}
function poll() {
  api.postMessage({ action: "feed", chat, after });
}
window.addEventListener("message", ({ data }) => {
  if (Array.isArray(data)) {
    for (const id of data)
      provider.add(new Option(id === "codex" ? "Codex" : "DeepSeek", id));
    busy(false);
    return;
  }
  if (data.status === "stopping") return;
  if (data.error) {
    status.textContent = data.error;
    busy(false);
    return;
  }
  if (data.chat) chat = data.chat;
  if (data.after) after = data.after;
  if (data.text) {
    if (data.replace) reply.textContent = "";
    reply.textContent += data.text;
    reply.scrollIntoView({ block: "end" });
  }
  status.textContent = data.pending
    ? "Review the request in AgentGate."
    : data.status;
  if (data.more || ["queued", "running"].includes(data.status)) {
    busy(true);
    setTimeout(poll, data.more ? 0 : 1000);
  } else busy(false);
});
send.onclick = () => {
  const text = message.value.trim();
  if (active || !text || !provider.value) return;
  add("You", text);
  reply = add(provider.selectedOptions[0].text, "");
  message.value = "";
  busy(true);
  status.textContent = "Sending...";
  api.postMessage({
    action: "send",
    chat,
    provider: provider.value,
    message: text,
  });
};
message.onkeydown = (e) => {
  if (e.key === "Enter" && !e.shiftKey && !e.isComposing) {
    e.preventDefault();
    send.click();
  }
};
stop.onclick = () => api.postMessage({ action: "stop", chat });
reset.onclick = () => {
  chat = after = 0;
  log.replaceChildren();
  status.textContent = "";
  busy(false);
};
api.postMessage({ action: "providers" });
