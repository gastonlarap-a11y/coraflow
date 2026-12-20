import { describe, expect, it } from "vitest";
import { orderRefs } from "./graphRefs";
import type { BranchInfo } from "../types/domain";

const branch = (name: string, is_remote = false): BranchInfo => ({
  name,
  is_head: false,
  is_remote,
  upstream: null,
  ahead: 0,
  behind: 0,
  target: null,
});

const branches = [branch("agent/very-long-name"), branch("feature"), branch("main"), branch("origin/main", true)];

describe("orderRefs", () => {
  it("puts the branch checked out first, ahead of an alphabetically earlier one", () => {
    const refs = ["agent/very-long-name", "feature", "origin/main", "v1"];
    expect(orderRefs(refs, { currentBranch: "feature", isHead: true, branches })).toEqual([
      { name: "feature", kind: "head" },
      { name: "agent/very-long-name", kind: "local" },
      { name: "origin/main", kind: "remote" },
      { name: "v1", kind: "tag" },
    ]);
  });

  it("marks the current branch only on HEAD's own row", () => {
    const ordered = orderRefs(["feature"], { currentBranch: "feature", isHead: false, branches });
    expect(ordered).toEqual([{ name: "feature", kind: "local" }]);
  });

  it("labels a detached HEAD, which no ref names", () => {
    const ordered = orderRefs(["v1"], { currentBranch: null, isHead: true, branches });
    expect(ordered).toEqual([
      { name: "HEAD", kind: "head" },
      { name: "v1", kind: "tag" },
    ]);
  });

  it("drops origin/HEAD, which only points at a branch already listed", () => {
    const ordered = orderRefs(["main", "origin/HEAD", "origin/main"], { currentBranch: "feature", isHead: false, branches });
    expect(ordered.map((r) => r.name)).toEqual(["main", "origin/main"]);
  });
});
