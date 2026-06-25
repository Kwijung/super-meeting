export type Point = { x: number; y: number };
export type Element = { id: string; type: "stroke"; color: string; width: number; points: Point[] };
export type WhiteboardState = Element[];

export const WB_COLORS = ["#0F1A2B", "#2563EB", "#DC2626", "#16A34A", "#F59E0B", "#FFFFFF"] as const;

export type WhiteboardEvent =
  | { type: "whiteboard.stroke"; data: { element: Element } }
  | { type: "whiteboard.clear"; data: Record<string, never> }
  | { type: "whiteboard.erase"; data: { id: string } }
  | { type: "whiteboard.snapshot.request"; data: Record<string, never> }
  | { type: "whiteboard.snapshot"; data: { elements: Element[] } };

export function strokeEvent(element: Element): WhiteboardEvent { return { type: "whiteboard.stroke", data: { element } }; }
export function clearEvent(): WhiteboardEvent { return { type: "whiteboard.clear", data: {} }; }
export function eraseEvent(id: string): WhiteboardEvent { return { type: "whiteboard.erase", data: { id } }; }
export function snapshotEvent(elements: Element[]): WhiteboardEvent { return { type: "whiteboard.snapshot", data: { elements } }; }
export function snapshotRequestEvent(): WhiteboardEvent { return { type: "whiteboard.snapshot.request", data: {} }; }

function isPoint(p: unknown): p is Point {
  return !!p && typeof p === "object" && typeof (p as Point).x === "number" && typeof (p as Point).y === "number";
}
export function isElement(raw: unknown): raw is Element {
  if (!raw || typeof raw !== "object") return false;
  const e = raw as Record<string, unknown>;
  return (
    e.type === "stroke" &&
    typeof e.id === "string" &&
    typeof e.color === "string" && (WB_COLORS as readonly string[]).includes(e.color) &&
    typeof e.width === "number" &&
    Array.isArray(e.points) && e.points.every(isPoint)
  );
}

export function applyWhiteboardEvent(state: WhiteboardState, event: unknown): WhiteboardState {
  if (!event || typeof event !== "object") return state;
  const { type, data } = event as { type?: unknown; data?: unknown };
  if (typeof type !== "string" || !type.startsWith("whiteboard.")) return state;
  if (!data || typeof data !== "object") return state;
  const d = data as Record<string, unknown>;
  switch (type) {
    case "whiteboard.stroke":
      if (!isElement(d.element)) return state;
      if (state.some((el) => el.id === (d.element as Element).id)) return state;
      return [...state, d.element as Element];
    case "whiteboard.clear":
      return [];
    case "whiteboard.erase":
      if (typeof d.id !== "string") return state;
      return state.filter((el) => el.id !== d.id);
    case "whiteboard.snapshot":
      if (!Array.isArray(d.elements) || !d.elements.every(isElement)) return state;
      return d.elements as Element[];
    default:
      return state; // snapshot.request, unknown → no change
  }
}
