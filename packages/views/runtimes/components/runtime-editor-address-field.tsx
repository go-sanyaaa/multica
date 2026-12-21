"use client";

import { useEffect, useState } from "react";
import { toast } from "sonner";
import type { AgentRuntime } from "@multica/core/types";
import { parseSSHAddress, useUpdateRuntime } from "@multica/core/runtimes";
import { useWorkspaceId } from "@multica/core/hooks";
import { Input } from "@multica/ui/components/ui/input";
import { useT } from "../../i18n";
import { isImeComposing } from "@multica/core/utils";

export function RuntimeEditorAddressField({ runtime, canEdit }: { runtime: AgentRuntime; canEdit: boolean }) {
  const { t } = useT("runtimes");
  const mutation = useUpdateRuntime(useWorkspaceId());
  const value = runtime.editor_ssh_address ?? "";
  const [draft, setDraft] = useState(value);
  useEffect(() => setDraft(value), [value, runtime.id]);
  const invalid = draft.trim() !== "" && !parseSSHAddress(draft.trim());
  const commit = () => {
    if (invalid || draft.trim() === value) return;
    void mutation.mutateAsync({ runtimeId: runtime.id, patch: { editor_ssh_address: draft.trim() } }).catch(() => {
      setDraft(value);
      toast.error(t(($) => $.editor.save_failed));
    });
  };
  return (
    <div className="p-1">
      <Input
        aria-label={t(($) => $.editor.shared_address)}
        aria-invalid={!!invalid}
        value={draft}
        onChange={(event) => setDraft(event.target.value)}
        onBlur={commit}
        onKeyDown={(event) => {
          if (isImeComposing(event)) return;
          if (event.key === "Enter") { event.preventDefault(); commit(); }
          if (event.key === "Escape") setDraft(value);
        }}
        disabled={!canEdit || mutation.isPending}
        autoComplete="off"
        spellCheck={false}
      />
      <p className="mt-1 text-caption text-muted-foreground">{t(($) => $.editor.shared_hint)}</p>
    </div>
  );
}
