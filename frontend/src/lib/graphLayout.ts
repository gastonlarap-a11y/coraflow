import type { CommitInfo } from "../types/domain";

export interface GraphRow {
  commit: CommitInfo;
  row: number;
  lane: number;
}

export interface GraphEdge {
  fromRow: number;
  fromLane: number;
  toRow: number;
  toLane: number;
}

export interface GraphLayout {
  rows: GraphRow[];
  edges: GraphEdge[];
  laneCount: number;
}

export const LANE_COLORS = [
  "#6366f1", // indigo
  "#22c55e", // green
  "#f59e0b", // amber
  "#ec4899", // pink
  "#06b6d4", // cyan
  "#a855f7", // purple
  "#ef4444", // red
  "#14b8a6", // teal
];

/**
 * Assigns each commit a lane so the graph can be drawn like `git log --graph --all`.
 * Expects commits pre-ordered topologically + chronologically (children before parents),
 * which is what the backend's `list_commits` returns.
 *
 * `headId`, when it is among `commits`, keeps lane 0 for HEAD's first-parent line from the top
 * of the graph down. With every branch listed by date, newer commits of other branches sit above
 * HEAD, and laid out by arrival they took lane 0 and pushed the checked-out branch aside — which
 * read as "the graph always shows main".
 */
export function computeGraphLayout(commits: CommitInfo[], headId?: string | null): GraphLayout {
  const indexById = new Map<string, number>();
  commits.forEach((c, i) => indexById.set(c.id, i));

  // Lane 0 waits for HEAD from the first row, so nothing above it can take it.
  const activeLanes: (string | null)[] = headId && indexById.has(headId) ? [headId] : [];
  const rows: GraphRow[] = new Array(commits.length);

  const findFreeLane = (): number => {
    const free = activeLanes.findIndex((slot) => slot === null);
    if (free !== -1) return free;
    activeLanes.push(null);
    return activeLanes.length - 1;
  };

  commits.forEach((commit, row) => {
    let lane = activeLanes.findIndex((slot) => slot === commit.id);
    if (lane === -1) {
      lane = findFreeLane();
    }
    // Every lane waiting for this commit is free now, not only the one it is drawn in: two children
    // of one parent both hold it, and the second lane used to stay taken for the rest of the history.
    activeLanes.forEach((slot, i) => {
      if (slot === commit.id) activeLanes[i] = null;
    });

    commit.parent_ids.forEach((parentId, parentIdx) => {
      if (parentIdx === 0) {
        activeLanes[lane] = parentId;
        return;
      }
      const alreadyTracked = activeLanes.some((slot) => slot === parentId);
      if (!alreadyTracked) {
        const mergeLane = findFreeLane();
        activeLanes[mergeLane] = parentId;
      }
    });

    rows[row] = { commit, row, lane };
  });

  const edges: GraphEdge[] = [];
  rows.forEach(({ commit, row, lane }) => {
    commit.parent_ids.forEach((parentId) => {
      const parentRow = indexById.get(parentId);
      if (parentRow === undefined) return; // parent outside the loaded window
      edges.push({
        fromRow: row,
        fromLane: lane,
        toRow: parentRow,
        // `rows` was fully populated by the first `commits.forEach` above, at every index up to
        // `commits.length - 1`, which is the same range `parentRow` (from `indexById`) ranges over.
        toLane: rows[parentRow]!.lane,
      });
    });
  });

  const laneCount = rows.reduce((max, r) => Math.max(max, r.lane + 1), 1);

  return { rows, edges, laneCount };
}

export function laneColor(lane: number): string {
  // LANE_COLORS is a non-empty const array, so `lane % LANE_COLORS.length` is always a valid index.
  return LANE_COLORS[lane % LANE_COLORS.length]!;
}
