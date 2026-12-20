import { describe, expect, it } from "vitest";
import { computeGraphLayout } from "./graphLayout";
import type { CommitInfo } from "../types/domain";

function commit(id: string, parents: string[] = []): CommitInfo {
  return {
    id,
    short_id: id,
    summary: id,
    author_name: "Test",
    author_email: "test@example.com",
    timestamp: 0,
    parent_ids: parents,
    refs: [],
  };
}

const lanes = (commits: CommitInfo[], headId?: string | null) =>
  Object.fromEntries(computeGraphLayout(commits, headId).rows.map((r) => [r.commit.id, r.lane]));

// `main` moved on after `feature` forked from `base`, and `feature` is checked out: the shape behind
// "the graph always shows main". Ordered as `git log --date-order` lists it, newest first.
const mainAhead = [
  commit("m3", ["m2"]),
  commit("m2", ["m1"]),
  commit("f2", ["f1"]),
  commit("m1", ["base"]),
  commit("f1", ["base"]),
  commit("base"),
];

describe("computeGraphLayout", () => {
  it("lays lanes out by arrival when no HEAD is given", () => {
    expect(lanes(mainAhead)).toEqual({ m3: 0, m2: 0, f2: 1, m1: 0, f1: 1, base: 0 });
  });

  it("keeps HEAD's first-parent line in lane 0 even below newer commits of other branches", () => {
    const byId = lanes(mainAhead, "f2");
    expect([byId.f2, byId.f1, byId.base]).toEqual([0, 0, 0]);
    expect(byId.m3).toBeGreaterThan(0);
    expect(byId.m2).toBe(byId.m3);
    expect(byId.m1).toBe(byId.m3);
  });

  it("joins the other branch into HEAD's lane at the fork", () => {
    const layout = computeGraphLayout(mainAhead, "f2");
    const fork = layout.edges.find((e) => e.fromRow === 3 && e.toRow === 5); // m1 -> base
    expect(fork).toBeDefined();
    expect(fork?.toLane).toBe(0);
  });

  it("is the layout without HEAD when HEAD is outside the loaded window", () => {
    expect(lanes(mainAhead, "not-loaded")).toEqual(lanes(mainAhead));
  });

  it("holds a detached HEAD, which no branch carries, in lane 0 too", () => {
    const commits = [commit("m2", ["m1"]), commit("d1", ["base"]), commit("m1", ["base"]), commit("base")];
    const byId = lanes(commits, "d1");
    expect([byId.d1, byId.base]).toEqual([0, 0]);
    expect(byId.m2).toBe(1);
  });

  // Two children of one parent both hold that parent in a lane. Reaching it freed only the first, and
  // the second stayed taken for the rest of the history, so the graph only ever grew wider.
  it("frees every lane waiting for a commit once it is reached", () => {
    const commits = [
      commit("a", ["c"]),
      commit("b", ["c"]),
      commit("c", ["d"]),
      commit("x", ["d"]), // a later tip: it should reuse b's lane, not open a third
      commit("d"),
    ];
    const layout = computeGraphLayout(commits);
    expect(layout.laneCount).toBe(2);
    expect(lanes(commits).x).toBe(1);
  });
});
