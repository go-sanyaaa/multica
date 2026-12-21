// @vitest-environment node
import { describe, expect, it } from "vitest";
import { isRemoteEditorUrl, isSSHHostAlias, parseSSHAddress, remoteEditorUrl } from "./editor";

describe("remote editor links", () => {
  it("opens SSH folders with editor-specific protocols", () => {
    expect(remoteEditorUrl("vscode", "dev-box", "/work/project")).toBe("vscode://vscode-remote/ssh-remote+dev-box/work/project");
    expect(remoteEditorUrl("zed", "dev-box", "/work/project")).toBe("zed://ssh/dev-box/work/project");
  });
  it.each(["vscode", "zed"] as const)("encodes reserved and unicode path characters for %s", (editor) => {
    const url = remoteEditorUrl(editor, "dev.box", "/work/hello world/日本語#?%")!;
    expect(url).toContain("/work/hello%20world/%E6%97%A5%E6%9C%AC%E8%AA%9E%23%3F%25");
    expect(isRemoteEditorUrl(url)).toBe(true);
  });
  it.each(["", "-option", "host/path", "host name", "host\n", "$(command)"])("rejects non-alias input %j", (alias) => {
    expect(isSSHHostAlias(alias)).toBe(false);
    expect(remoteEditorUrl("zed", alias, "/work")).toBeUndefined();
  });
  it.each(["host", "user@host", "host:2222", "user@host:2222", "127.0.0.1:22"])("supports shared address %s", (address) => {
    expect(parseSSHAddress(address)).toBeDefined();
    for (const editor of ["vscode", "zed"] as const) {
      expect(isRemoteEditorUrl(remoteEditorUrl(editor, address, "/work/project")!)).toBe(true);
    }
  });
  it.each(["host:0", "host:65536", "host:abc", "user:password@host", "ssh://host", "-host"])("rejects unsafe shared address %s", (address) => {
    expect(parseSSHAddress(address)).toBeUndefined();
  });
  it.each(["relative/path", "", "/work\n/dir", "/work\u0000"])("rejects invalid path %j", (path) => {
    expect(remoteEditorUrl("vscode", "dev", path)).toBeUndefined();
  });
  it.each([
    "file:///work", "https://example.com", "vscode://file/work", "zed://channel/stable",
    "vscode://vscode-remote/ssh-remote+dev/work?command=run", "zed://ssh/dev/work#fragment",
    "zed://ssh/dev/%00", "zed://ssh/-option/work", "zed://ssh/dev/%", "zed://ssh/dev",
  ])("rejects unrelated or malformed URLs %j", (url) => expect(isRemoteEditorUrl(url)).toBe(false));
});
