import { isRemoteEditorUrl } from "@multica/core/runtimes/editor";

export async function openRemoteEditor(url: string): Promise<void> {
  if (!isRemoteEditorUrl(url)) throw new Error("Invalid remote editor URL");
  const api = (window as unknown as {
    desktopAPI?: { openRemoteEditor?: (url: string) => Promise<void> };
  }).desktopAPI;
  if (api) {
    if (!api.openRemoteEditor) throw new Error("Update Multica Desktop to open remote editors");
    await api.openRemoteEditor(url);
  } else {
    // eslint-disable-next-line no-restricted-syntax -- web-only branch; Desktop uses the dedicated validated IPC channel above
    window.location.assign(url);
  }
}
