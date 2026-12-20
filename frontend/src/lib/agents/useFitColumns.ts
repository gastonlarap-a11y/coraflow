import { useEffect, useState } from "react";
import { fitColumns } from "./layout";

/**
 * How many columns of consoles fit in an element, kept up to date as it resizes: the window, the
 * console list and the panels beside the view (the AI chat) all change it.
 *
 * Holds the column count, not the width, so a resize renders the grid only when the count moves —
 * dragging a panel's edge does not re-render every console on each pixel. Answers a callback ref:
 * the grid mounts and unmounts with the consoles. Without a `ResizeObserver` (jsdom) nothing caps
 * the columns, which is how the grid behaved before it measured anything.
 */
export function useFitColumns(): [(element: HTMLElement | null) => void, number] {
  const [element, setElement] = useState<HTMLElement | null>(null);
  const [columns, setColumns] = useState(Number.POSITIVE_INFINITY);

  useEffect(() => {
    if (!element || typeof ResizeObserver === "undefined") return;
    // No first read by hand: an observer reports the element's size as soon as it observes it.
    const observer = new ResizeObserver(() => setColumns(fitColumns(element.clientWidth)));
    observer.observe(element);
    return () => observer.disconnect();
  }, [element]);

  return [setElement, columns];
}
