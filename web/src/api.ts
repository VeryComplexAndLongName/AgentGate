export type User = {
  id: number;
  name: string;
  owner: boolean;
  developer?: boolean;
  disabled: boolean;
};
export type Workspace = {
  id: number;
  path: string;
  agent: string;
  editorTrusted?: boolean;
};
export class RequestError extends Error {
  constructor(
    public readonly status: number,
    message: string,
  ) {
    super(message);
  }
}
export async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch("/api/v1/" + path, {
    ...init,
    headers: { "X-AgentGate": "1", "Content-Type": "application/json" },
  });
  if (res.status === 401 && path !== "auth/login")
    window.dispatchEvent(new Event("signed-out"));
  if (!res.ok)
    throw new RequestError(
      res.status,
      (await res.json()).error || "Unexpected server response.",
    );
  return res.status === 204 ? (undefined as T) : res.json();
}
export const send = <T>(path: string, body: unknown = {}, method = "POST") =>
  request<T>(path, { method, body: JSON.stringify(body) });
export const message = (e: unknown) =>
  e instanceof Error ? e.message : "Server unavailable.";
export const label = (path: string) => path.split(/[\\/]/).pop() || path;
