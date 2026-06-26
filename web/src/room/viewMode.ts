export type ViewMode = "gallery" | "speaker";
export type PanelKind = "none" | "chat" | "participants" | "recordings";

/** Screen sharing forces speaker (focus) layout; otherwise honor the user's choice. */
export function effectiveViewMode(userChoice: ViewMode, hasScreenShare: boolean): ViewMode {
  return hasScreenShare ? "speaker" : userChoice;
}
