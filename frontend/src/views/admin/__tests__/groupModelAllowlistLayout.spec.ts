import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { dirname, resolve } from "node:path";

import { describe, expect, it } from "vitest";

const currentDir = dirname(fileURLToPath(import.meta.url));
const groupsViewSource = readFileSync(
  resolve(currentDir, "../GroupsView.vue"),
  "utf8",
);
const editorSource = readFileSync(
  resolve(currentDir, "../../../components/admin/group/GroupModelAllowlistEditor.vue"),
  "utf8",
);

describe("groups model allowlist layout", () => {
  it("delegates model allowlist editing to GroupModelAllowlistEditor without sticky headers", () => {
    expect(groupsViewSource).toContain("GroupModelAllowlistEditor");
    expect(groupsViewSource).not.toContain("sticky top-0");
    expect(editorSource).toContain("overflow-hidden rounded-lg border");
    expect(editorSource).toContain("max-h-56 overflow-y-auto");
    expect(editorSource).not.toContain("sticky top-0");
  });

  it("uses a wide dialog and keeps model pricing controls responsive", () => {
    expect(groupsViewSource).toContain('width="wide"');
    expect(groupsViewSource).toContain(
      "btn btn-secondary shrink-0 whitespace-nowrap",
    );
  });
});
