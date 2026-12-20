import type { BranchInfo } from "../types/domain";

/** One label on a commit row of the graph. */
export interface GraphRef {
  name: string;
  kind: "head" | "local" | "remote" | "tag";
}

/** What `orderRefs` needs to know about the repository. */
export interface RefContext {
  /** The branch checked out; null when HEAD is detached. */
  currentBranch: string | null;
  /** Whether this row is the commit HEAD is on. */
  isHead: boolean;
  branches: readonly BranchInfo[];
}

const RANK: Record<GraphRef["kind"], number> = { head: 0, local: 1, remote: 2, tag: 3 };

/**
 * The labels of one commit, in the order they are worth reading: the branch checked out (or
 * `HEAD` when it is detached), then local branches, remote ones and tags last.
 *
 * `list_commits` hands them in `for-each-ref`'s order — alphabetical within heads, remotes, tags —
 * and the row shows the first few, so a branch called `agent/…` hid the one being worked on behind
 * itself. HEAD itself is never among them: `for-each-ref` does not list it.
 */
export function orderRefs(refs: readonly string[], context: RefContext): GraphRef[] {
  const locals = new Set(context.branches.filter((b) => !b.is_remote).map((b) => b.name));
  const remotes = new Set(context.branches.filter((b) => b.is_remote).map((b) => b.name));

  const labelled: GraphRef[] = refs
    // `origin/HEAD` is a pointer to a branch already listed, not a branch (the switcher drops it too).
    .filter((name) => !name.endsWith("/HEAD"))
    .map((name) => {
      if (context.isHead && name === context.currentBranch) return { name, kind: "head" };
      if (locals.has(name)) return { name, kind: "local" };
      if (remotes.has(name)) return { name, kind: "remote" };
      return { name, kind: "tag" };
    });

  if (context.isHead && context.currentBranch === null) labelled.push({ name: "HEAD", kind: "head" });

  // A stable sort: within a kind, `for-each-ref`'s alphabetical order stays.
  return labelled.sort((a, b) => RANK[a.kind] - RANK[b.kind]);
}

/** How many labels a row shows before it folds the rest into "+N". */
export const VISIBLE_REFS = 2;
