"use client";

import { useEffect, useState } from "react";
import { useAuthStore } from "@multica/core/auth";
import { useWorkspaceId } from "@multica/core/hooks";
import { isSSHHostAlias, runtimeEditorScope, useRuntimeEditorStore } from "@multica/core/runtimes";
import { Input } from "@multica/ui/components/ui/input";
import { isImeComposing } from "@multica/core/utils";
import { useT } from "../../i18n";

export function RuntimeEditorField({ runtimeId }: { runtimeId: string }) {
  const { t } = useT("runtimes");
  const userId = useAuthStore((s) => s.user?.id ?? "");
  const wsId = useWorkspaceId();
  const scope = runtimeEditorScope(userId, wsId, runtimeId);
  const alias = useRuntimeEditorStore((s) => s.aliases[scope] ?? "");
  const setAlias = useRuntimeEditorStore((s) => s.setAlias);
  const [draft, setDraft] = useState(alias);
  useEffect(() => setDraft(alias), [alias, scope]);
  const trimmed = draft.trim();
  const invalid = trimmed !== "" && !isSSHHostAlias(trimmed);
  const commit = () => {
    if (!invalid && userId) setAlias(scope, trimmed);
  };
  return (
    <div className="p-1">
      <Input
        aria-label={t(($) => $.editor.ssh_alias)}
        aria-invalid={invalid}
        placeholder={t(($) => $.editor.ssh_alias)}
        autoComplete="off"
        spellCheck={false}
        maxLength={253}
        value={draft}
        onChange={(event) => setDraft(event.target.value)}
        onBlur={commit}
        onKeyDown={(event) => {
          if (isImeComposing(event)) return;
          if (event.key === "Enter") { event.preventDefault(); commit(); }
          if (event.key === "Escape") setDraft(alias);
        }}
      />
      <p className="mt-1 text-caption text-muted-foreground">
        {invalid ? t(($) => $.editor.invalid_alias) : t(($) => $.editor.hint)}
      </p>
    </div>
  );
}
