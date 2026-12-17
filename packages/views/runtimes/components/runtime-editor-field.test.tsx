import { fireEvent, render, screen } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { runtimeEditorScope, useRuntimeEditorStore } from "@multica/core/runtimes";
import { RuntimeEditorField } from "./runtime-editor-field";

vi.mock("@multica/core/auth", () => ({ useAuthStore: (select: (s: unknown) => unknown) => select({ user: { id: "user-1" } }) }));
vi.mock("@multica/core/hooks", () => ({ useWorkspaceId: () => "ws-1" }));

describe("runtime editor SSH alias", () => {
  beforeEach(() => useRuntimeEditorStore.setState({ aliases: {} }));

  it("saves a trimmed alias for this user, workspace and runtime", () => {
    render(<RuntimeEditorField runtimeId="runtime-1" />);
    const input = screen.getByRole("textbox");
    fireEvent.change(input, { target: { value: "  dev-box  " } });
    fireEvent.blur(input);
    expect(useRuntimeEditorStore.getState().aliases).toEqual({ [runtimeEditorScope("user-1", "ws-1", "runtime-1")]: "dev-box" });
  });

  it("rejects commands and clears an alias when empty", () => {
    const scope = runtimeEditorScope("user-1", "ws-1", "runtime-1");
    useRuntimeEditorStore.getState().setAlias(scope, "dev");
    render(<RuntimeEditorField runtimeId="runtime-1" />);
    const input = screen.getByRole("textbox");
    fireEvent.change(input, { target: { value: "ssh -p 2222 dev" } });
    fireEvent.blur(input);
    expect(input).toHaveAttribute("aria-invalid", "true");
    expect(useRuntimeEditorStore.getState().aliases[scope]).toBe("dev");
    fireEvent.change(input, { target: { value: "" } });
    fireEvent.blur(input);
    expect(useRuntimeEditorStore.getState().aliases[scope]).toBeUndefined();
  });

  it("does not reuse another runtime's alias", () => {
    useRuntimeEditorStore.getState().setAlias(runtimeEditorScope("user-1", "ws-1", "other"), "other-box");
    render(<RuntimeEditorField runtimeId="runtime-1" />);
    expect(screen.getByRole("textbox")).toHaveValue("");
  });
});
