// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { translate } from "../../state/languageStore";
import type { BranchInfo, CommitInfo } from "../../types/domain";

// The one module that reaches Go; nothing here should.
vi.mock("../../lib/ipc/commands", () => ({
  listCommits: vi.fn(),
  setSetting: vi.fn(() => Promise.resolve()),
  getSetting: vi.fn(() => Promise.resolve(null)),
  gitLastFetch: vi.fn(() => Promise.resolve({ at: null })),
}));

const api = vi.mocked(await import("../../lib/ipc/commands"));
const { useRepoStore } = await import("../../state/repoStore");
const { usePreferencesStore } = await import("../../state/preferencesStore");
const { GraphView } = await import("./GraphView");

const t = translate;
const REPO = "/work/shop";

const commit = (id: string, parents: string[], refs: string[] = []): CommitInfo => ({
  id,
  short_id: id.slice(0, 7),
  summary: `summary of ${id}`,
  author_name: "Test",
  author_email: "test@example.com",
  timestamp: 1_767_225_600,
  parent_ids: parents,
  refs,
});

const branch = (name: string, target: string, is_head = false, is_remote = false): BranchInfo => ({
  name,
  is_head,
  is_remote,
  upstream: null,
  ahead: 0,
  behind: 0,
  target,
});

const headOnly = [
  commit("feature2", ["feature1"], ["agent/a-very-long-branch-name", "feature", "feature-twin", "v1"]),
  commit("feature1", ["base"]),
  commit("base", []),
];
const everyRef = [commit("main3", ["base"], ["main", "origin/main"]), ...headOnly];

const branches = [
  branch("agent/a-very-long-branch-name", "feature2"),
  branch("feature", "feature2", true),
  branch("feature-twin", "feature2"),
  branch("main", "main3"),
  branch("origin/main", "main3", false, true),
];

beforeEach(() => {
  vi.clearAllMocks();
  api.listCommits.mockImplementation((_path, allRefs, limit) =>
    Promise.resolve(allRefs ? everyRef : limit === 1 ? headOnly.slice(0, 1) : headOnly),
  );
  usePreferencesStore.setState({ graphScope: "head" });
  useRepoStore.setState({
    repoPath: REPO,
    branches,
    commits: headOnly,
    headCommitId: "feature2",
    selectedCommitId: null,
    commitsLoading: false,
  });
});

afterEach(() => {
  cleanup();
});

/** The labels of the row whose summary is given, in the order they are drawn. */
function labelsOf(summary: string): string[] {
  const row = screen.getByText(summary).closest("button");
  if (!row) throw new Error(`no row for ${summary}`);
  const refsCell = row.lastElementChild;
  return Array.from(refsCell?.querySelectorAll("span.rounded") ?? []).map((chip) => chip.textContent ?? "");
}

describe("GraphView", () => {
  it("puts the branch checked out first among its row's labels and folds the rest into +N", () => {
    render(<GraphView />);
    expect(labelsOf("summary of feature2")).toEqual(["feature", "agent/a-very-long-branch-name", "+2"]);
  });

  it("rings HEAD's dot", () => {
    render(<GraphView />);
    expect(document.querySelectorAll('[data-testid="graph-head-ring"]')).toHaveLength(1);
  });

  it("asks for every branch, and HEAD's own commit, when the scope is switched", async () => {
    render(<GraphView />);
    const all = screen.getByRole("tab", { name: t("graph.scopeAll") });
    expect(screen.getByRole("tab", { name: t("graph.scopeHead") }).getAttribute("aria-selected")).toBe("true");

    fireEvent.click(all);

    await waitFor(() => expect(api.listCommits).toHaveBeenCalledWith(REPO, true, 500));
    expect(api.listCommits).toHaveBeenCalledWith(REPO, false, 1);
    expect(api.setSetting).toHaveBeenCalledWith("graph_scope", "all");
    await waitFor(() => expect(screen.getByText("summary of main3")).toBeTruthy());
    expect(useRepoStore.getState().headCommitId).toBe("feature2");

    fireEvent.click(screen.getByRole("tab", { name: t("graph.scopeHead") }));
    await waitFor(() => expect(api.listCommits).toHaveBeenLastCalledWith(REPO, false, 500));
  });

  it("labels a detached HEAD, which no branch is checked out on", () => {
    useRepoStore.setState({
      branches: branches.map((b) => ({ ...b, is_head: false })),
      commits: [commit("detached", ["base"], ["v2"]), commit("base", [])],
      headCommitId: "detached",
    });
    render(<GraphView />);
    expect(labelsOf("summary of detached")).toEqual(["HEAD", "v2"]);
    // Undo belongs to a branch's last commit; a detached HEAD does not offer it.
    expect(screen.queryByRole("button", { name: t("graph.undoCommit") })).toBeNull();
  });
});
