export type RemoteEditor = "vscode" | "zed";

// Only a Host alias, never an SSH command or options. User, port and jump
// hosts belong in the local SSH config read by the editor.
export function isSSHHostAlias(value: string): boolean {
  return /^[a-zA-Z0-9][a-zA-Z0-9._-]{0,252}$/.test(value);
}

export function remoteEditorUrl(editor: RemoteEditor, alias: string, path: string): string | undefined {
  if (!isSSHHostAlias(alias) || !path.startsWith("/") || Array.from(path).some((char) => char.charCodeAt(0) < 32 || char.charCodeAt(0) === 127)) return undefined;
  // Encode each component so paths containing #, ?, %, or spaces cannot
  // change the URL's structure. Preserve separators for the editor's parser.
  const encodedPath = path.split("/").map(encodeURIComponent).join("/");
  return editor === "vscode"
    ? `vscode://vscode-remote/ssh-remote+${alias}${encodedPath}`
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
    const alias = url.pathname.slice(start, slash);
    const path = decodeURIComponent(url.pathname.slice(slash));
    return remoteEditorUrl(editor, alias, path) === value;
  } catch {
    return false;
  }
}
