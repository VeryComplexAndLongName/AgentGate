const api = acquireVsCodeApi();
const get = (selector) => document.querySelector(selector);
const provider = get("#agent"),
  connection = get("#connection"),
  model = get("#model"),
  effort = get("#effort"),
  retry = get("#retry"),
  message = get("textarea"),
  log = get("main"),
  status = get("output");
const send = get("#send"),
  stop = get("#stop"),
  reset = get("#new");
let chat = 0,
  after = 0,
  reply,
  owner = false,
  deepModels = [],
  models = [],
  preferences = {},
  saving = "";
function loadAgents() {
  busy(true);
  api.postMessage({ action: "providers" });
}
function updateEfforts() {
  const selected = models.find((item) => item.model === model.value);
  const levels = selected?.supportedReasoningEfforts || [];
  effort.replaceChildren();
  for (const { reasoningEffort } of levels)
    effort.add(new Option(reasoningEffort, reasoningEffort));
  effort.hidden = !levels.length;
  if (
    levels.some(
      (level) => level.reasoningEffort === selected.defaultReasoningEffort,
    )
  )
    effort.value = selected.defaultReasoningEffort;
}
function showModels(items) {
  models = items;
  model.replaceChildren();
  for (const item of models)
    model.add(new Option(item.displayName || item.model, item.model));
  model.hidden = !models.length;
  const saved = preferences[provider.value];
  const preferred =
    models.find((item) => item.model === saved?.model) ||
    models.find((item) => item.isDefault);
  if (preferred) model.value = preferred.model;
  updateEfforts();
  if (
    saved?.model === model.value &&
    Array.from(effort.options).some((option) => option.value === saved.effort)
  )
    effort.value = saved.effort;
}
function savePreference() {
  const choice = { model: model.value, effort: effort.value };
  preferences[provider.value] = choice;
  saving = "model";
  busy(true);
  api.postMessage({
    action: "preference",
    provider: provider.value,
    ...choice,
  });
}
function chooseAgent() {
  connection.hidden = !owner || provider.value !== "codex";
  status.textContent = "";
  retry.hidden = true;
  if (provider.value === "deepseek") {
    showModels(deepModels);
  } else if (!connection.hidden && connection.value === "project") {
    showModels([]);
    status.textContent = "Codex default model";
  } else {
    showModels([]);
    status.textContent = "Loading Codex models...";
    busy(true);
    api.postMessage({ action: "models" });
    return;
  }
  busy(false);
}
provider.onchange = () => {
  saving = "agent";
  busy(true);
  api.postMessage({ action: "agent", provider: provider.value });
};
connection.onchange = retry.onclick = chooseAgent;
model.onchange = () => {
  updateEfforts();
  savePreference();
};
effort.onchange = savePreference;
function busy(value) {
  const project = !connection.hidden && connection.value === "project";
  send.disabled = value || !provider.value || (!project && !model.value);
  model.disabled = effort.disabled = value;
  retry.disabled = value;
  reset.disabled = value;
  provider.disabled = value || !!chat;
  provider.title = chat
    ? "Use New chat to switch agents"
    : "Choose a coding agent";
  connection.disabled = provider.disabled;
  stop.hidden = !value || !chat || saving;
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
  if (data.providers) {
    owner = Boolean(data.owner);
    preferences = data.preferences || {};
    deepModels = data.models || [];
    connection.options[1].disabled = !data.projectAvailable;
    provider.replaceChildren();
    for (const id of data.providers)
      provider.add(new Option(id === "codex" ? "Codex" : "DeepSeek", id));
    if (data.providers.includes(data.agent)) provider.value = data.agent;
    else if (data.providers.includes("deepseek")) provider.value = "deepseek";
    chooseAgent();
    return;
  }
  if (saving) {
    const changedAgent = saving === "agent";
    saving = "";
    if (changedAgent) chooseAgent();
    else busy(false);
    if (!data.saved) status.textContent = "Could not save your selection.";
    return;
  }
  if (data.models) {
    showModels(data.models);
    status.textContent = "";
    busy(false);
    return;
  }
  if (data.status === "stopping") return;
  if (data.chat) chat = data.chat;
  if (data.error) {
    status.textContent = data.error;
    retry.hidden =
      provider.value !== "codex" ||
      !!model.value ||
      connection.value === "project";
    busy(false);
    return;
  }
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
  if (send.disabled || !text) return;
  add("You", text);
  reply = add(provider.selectedOptions[0].text, "");
  message.value = "";
  busy(true);
  status.textContent = "Sending...";
  api.postMessage({
    action: "send",
    chat,
    provider: provider.value,
    model: model.value,
    effort: effort.value,
    connection: !chat && !connection.hidden ? connection.value : "",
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
  connection.value = "subscription";
  log.replaceChildren();
  loadAgents();
};
loadAgents();
