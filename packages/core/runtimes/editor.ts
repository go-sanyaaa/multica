export type RemoteEditor = "vscode" | "zed";

export function parseSSHAddress(value: string): { host: string; user?: string; port?: string } | undefined {
  const match = /^(?:([a-zA-Z0-9_][a-zA-Z0-9_.-]{0,63})@)?([a-zA-Z0-9][a-zA-Z0-9._-]{0,252})(?::([0-9]{1,5}))?$/.exec(value);
  if (!match || (match[3] && (Number(match[3]) < 1 || Number(match[3]) > 65535))) return undefined;
  return { host: match[2]!, user: match[1], port: match[3] };
}

// Only a Host alias, never an SSH command or options. User, port and jump
// hosts belong in the local SSH config read by the editor.
export function isSSHHostAlias(value: string): boolean {
  return /^[a-zA-Z0-9][a-zA-Z0-9._-]{0,252}$/.test(value);
}

export function remoteEditorUrl(editor: RemoteEditor, alias: string, path: string): string | undefined {
  const address = parseSSHAddress(alias);
  if (!address || !path.startsWith("/") || Array.from(path).some((char) => char.charCodeAt(0) < 32 || char.charCodeAt(0) === 127)) return undefined;
  // Encode each component so paths containing #, ?, %, or spaces cannot
  // change the URL's structure. Preserve separators for the editor's parser.
  const encodedPath = path.split("/").map(encodeURIComponent).join("/");
  const authority = address.user || address.port
    ? Array.from(new TextEncoder().encode(JSON.stringify({ hostName: address.host, ...(address.user ? { user: address.user } : {}), ...(address.port ? { port: Number(address.port) } : {}) })), (byte) => byte.toString(16).padStart(2, "0")).join("")
    : alias;
  return editor === "vscode"
    ? `vscode://vscode-remote/ssh-remote+${authority}${encodedPath}`
    : `zed://ssh/${alias}${encodedPath}`;
}

export function isRemoteEditorUrl(value: string): boolean {
  try {
    const url = new URL(value);
    if (url.search || url.hash || url.username || url.password || url.port) return false;
    let editor: RemoteEditor;
    let prefix: string;
    if (url.protocol === "vscode:" && url.hostname === "vscode-remote") {
      editor = "vscode";
      prefix = "/ssh-remote+";
    } else if (url.protocol === "zed:" && url.hostname === "ssh") {
      editor = "zed";
      prefix = "/";
    } else return false;
    if (!url.pathname.startsWith(prefix)) return false;
    const start = prefix.length;
    const slash = url.pathname.indexOf("/", start);
    if (slash < 0) return false;
    let alias = url.pathname.slice(start, slash);
    if (editor === "vscode" && /^[0-9a-f]+$/.test(alias) && alias.length % 2 === 0) {
      try {
        const config = JSON.parse(new TextDecoder().decode(Uint8Array.from(alias.match(/../g)!, (hex) => parseInt(hex, 16))));
        if (typeof config.hostName === "string") alias = `${config.user ? `${config.user}@` : ""}${config.hostName}${config.port ? `:${config.port}` : ""}`;
      } catch { /* A hex-only Host alias is still a valid alias. */ }
    }
    const path = decodeURIComponent(url.pathname.slice(slash));
    return remoteEditorUrl(editor, alias, path) === value;
  } catch {
    return false;
  }
}
