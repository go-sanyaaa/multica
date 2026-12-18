import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type { AgentRuntime } from "@multica/core/types";
import { RuntimeEditorAddressField } from "./runtime-editor-address-field";

const save = vi.hoisted(() => vi.fn().mockResolvedValue({}));
vi.mock("@multica/core/hooks", () => ({ useWorkspaceId: () => "ws" }));
vi.mock("@multica/core/runtimes", async (importOriginal) => ({
  ...await importOriginal<typeof import("@multica/core/runtimes")>(),
  useUpdateRuntime: () => ({ mutateAsync: save, isPending: false }),
}));

const runtime = { id: "runtime", editor_ssh_address: "" } as AgentRuntime;

describe("shared runtime SSH address", () => {
  beforeEach(() => save.mockClear());
  it.each(["host", "user@host", "host:2222", "user@host:2222"])("saves %s", async (value) => {
    render(<RuntimeEditorAddressField runtime={runtime} canEdit />);
    fireEvent.change(screen.getByRole("textbox"), { target: { value } });
    fireEvent.blur(screen.getByRole("textbox"));
    await waitFor(() => expect(save).toHaveBeenCalledWith({ runtimeId: "runtime", patch: { editor_ssh_address: value } }));
  });
  it("disables editing without permission", () => {
    render(<RuntimeEditorAddressField runtime={runtime} canEdit={false} />);
    expect(screen.getByRole("textbox")).toBeDisabled();
  });
  it("rejects invalid ports before mutation", () => {
    render(<RuntimeEditorAddressField runtime={runtime} canEdit />);
    fireEvent.change(screen.getByRole("textbox"), { target: { value: "host:65536" } });
    fireEvent.blur(screen.getByRole("textbox"));
    expect(save).not.toHaveBeenCalled();
    expect(screen.getByRole("textbox")).toHaveAttribute("aria-invalid", "true");
  });
});
