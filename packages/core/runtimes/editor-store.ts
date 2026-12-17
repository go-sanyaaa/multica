"use client";

import { create } from "zustand";
import { createJSONStorage, persist } from "zustand/middleware";
import { defaultStorage } from "../platform/storage";

interface RuntimeEditorState {
  aliases: Record<string, string>;
  setAlias: (scope: string, alias: string) => void;
}

// SSH aliases describe the reader's computer, not the shared server. Keep
// them per user/workspace/runtime on this client, never in runtime metadata.
export function runtimeEditorScope(userId: string, workspaceId: string, runtimeId: string): string {
  return JSON.stringify([userId, workspaceId, runtimeId]);
}

export const useRuntimeEditorStore = create<RuntimeEditorState>()(
  persist(
    (set) => ({
      aliases: {},
      setAlias: (scope, alias) => set((state) => {
        const aliases = { ...state.aliases };
        if (alias) aliases[scope] = alias;
        else delete aliases[scope];
        return { aliases };
      }),
    }),
    {
      name: "multica_runtime_editor",
      storage: createJSONStorage(() => defaultStorage),
      partialize: (state) => ({ aliases: state.aliases }),
    },
  ),
);
