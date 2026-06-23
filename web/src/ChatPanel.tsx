import { useState, useEffect, useRef, useCallback } from "react";
import { useDataChannel } from "@livekit/components-react";
import type { ReceivedDataMessage } from "@livekit/components-core";
import { type ChatMessage, applyEvent } from "./chat";
import { listMessages, sendMessage, editMessage, deleteMessage, toggleReaction } from "./api";

const decoder = new TextDecoder();

type Props = {
  room: string;
  identity: string;
};

const EMOJI_LIST = ["👍", "❤️", "😂", "😮", "😢", "🎉"];

/** Renders plain text with @mention spans highlighted. */
function MessageBody({ body }: { body: string }) {
  const parts = body.split(/(@\w+)/g);
  return (
    <>
      {parts.map((part, i) =>
        /^@\w+$/.test(part) ? (
          <span key={i} style={{ color: "#5865f2", fontWeight: 600 }}>
            {part}
          </span>
        ) : (
          <span key={i}>{part}</span>
        )
      )}
    </>
  );
}

export function ChatPanel({ room, identity }: Props) {
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [input, setInput] = useState("");
  const [editingId, setEditingId] = useState<string | null>(null);
  const [editBody, setEditBody] = useState("");
  const [sending, setSending] = useState(false);
  const bottomRef = useRef<HTMLDivElement>(null);
  const pendingEvents = useRef<unknown[]>([]);
  const seeded = useRef(false);

  // Seed state from REST on mount; buffer live events that arrive before snapshot
  useEffect(() => {
    // Reset buffer state on room change so a new snapshot seeds correctly
    seeded.current = false;
    pendingEvents.current = [];

    let cancelled = false;
    listMessages(room)
      .then((msgs) => {
        if (cancelled) return;
        let state = msgs;
        for (const ev of pendingEvents.current) state = applyEvent(state, ev);
        pendingEvents.current = [];
        seeded.current = true;
        setMessages(state);
      })
      .catch(console.error);
    return () => {
      cancelled = true;
    };
  }, [room]);

  // Auto-scroll to bottom on new messages
  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: "smooth" });
  }, [messages]);

  // Subscribe to LiveKit data channel — receive-only
  const handleDataMessage = useCallback((msg: ReceivedDataMessage) => {
    try {
      const event = JSON.parse(decoder.decode(msg.payload));
      if (seeded.current) {
        setMessages((prev) => applyEvent(prev, event));
      } else {
        pendingEvents.current.push(event);
      }
    } catch {
      // ignore malformed payloads
    }
  }, []);

  useDataChannel(handleDataMessage);

  async function handleSend(e: React.FormEvent) {
    e.preventDefault();
    const body = input.trim();
    if (!body || sending) return;
    setSending(true);
    try {
      await sendMessage(room, identity, body);
      setInput("");
    } catch (err) {
      console.error("sendMessage failed:", err);
    } finally {
      setSending(false);
    }
  }

  async function handleEdit(msg: ChatMessage) {
    const body = editBody.trim();
    if (!body) return;
    try {
      await editMessage(msg.id, identity, body);
      setEditingId(null);
      setEditBody("");
    } catch (err) {
      console.error("editMessage failed:", err);
    }
  }

  async function handleDelete(msg: ChatMessage) {
    try {
      await deleteMessage(msg.id, identity);
    } catch (err) {
      console.error("deleteMessage failed:", err);
    }
  }

  async function handleReaction(msg: ChatMessage, emoji: string) {
    try {
      await toggleReaction(msg.id, identity, emoji);
    } catch (err) {
      console.error("toggleReaction failed:", err);
    }
  }

  function startEdit(msg: ChatMessage) {
    setEditingId(msg.id);
    setEditBody(msg.body);
  }

  function cancelEdit() {
    setEditingId(null);
    setEditBody("");
  }

  return (
    <div
      style={{
        display: "flex",
        flexDirection: "column",
        width: 300,
        height: "100%",
        background: "#1e1f22",
        color: "#dcddde",
        fontFamily: "sans-serif",
        fontSize: 14,
        borderLeft: "1px solid #3b3d44",
      }}
    >
      {/* Header */}
      <div
        style={{
          padding: "12px 16px",
          fontWeight: 600,
          borderBottom: "1px solid #3b3d44",
          flexShrink: 0,
        }}
      >
        채팅
      </div>

      {/* Message list */}
      <div
        style={{
          flex: 1,
          overflowY: "auto",
          padding: "8px 0",
        }}
      >
        {messages.map((msg) => (
          <div
            key={msg.id}
            style={{
              padding: "4px 16px",
              marginBottom: 2,
            }}
          >
            {msg.deleted ? (
              <div style={{ color: "#72767d", fontStyle: "italic" }}>
                <span style={{ fontWeight: 600, marginRight: 4 }}>{msg.sender}</span>
                삭제된 메시지입니다
              </div>
            ) : (
              <>
                {/* Sender + timestamp */}
                <div style={{ display: "flex", alignItems: "baseline", gap: 8, marginBottom: 2 }}>
                  <span style={{ fontWeight: 600, color: "#fff" }}>{msg.sender}</span>
                  <span style={{ fontSize: 11, color: "#72767d" }}>
                    {new Date(msg.createdAt).toLocaleTimeString("ko-KR", {
                      hour: "2-digit",
                      minute: "2-digit",
                    })}
                    {msg.editedAt && " (수정됨)"}
                  </span>
                </div>

                {/* Body or edit form */}
                {editingId === msg.id ? (
                  <div>
                    <input
                      value={editBody}
                      onChange={(e) => setEditBody(e.target.value)}
                      onKeyDown={(e) => {
                        if (e.key === "Enter") handleEdit(msg);
                        if (e.key === "Escape") cancelEdit();
                      }}
                      style={{
                        width: "100%",
                        background: "#383a40",
                        border: "1px solid #5865f2",
                        borderRadius: 4,
                        color: "#dcddde",
                        padding: "4px 8px",
                        boxSizing: "border-box",
                      }}
                      autoFocus
                    />
                    <div style={{ marginTop: 4, fontSize: 12, color: "#72767d" }}>
                      Enter로 저장, Esc로 취소
                    </div>
                  </div>
                ) : (
                  <div style={{ wordBreak: "break-word" }}>
                    <MessageBody body={msg.body} />
                  </div>
                )}

                {/* Reactions */}
                {Object.keys(msg.reactions).length > 0 && (
                  <div style={{ display: "flex", flexWrap: "wrap", gap: 4, marginTop: 4 }}>
                    {Object.entries(msg.reactions).map(([emoji, users]) => (
                      <button
                        key={emoji}
                        onClick={() => handleReaction(msg, emoji)}
                        title={users.join(", ")}
                        style={{
                          background: users.includes(identity) ? "#5865f233" : "#2b2d31",
                          border: users.includes(identity) ? "1px solid #5865f2" : "1px solid #3b3d44",
                          borderRadius: 4,
                          color: "#dcddde",
                          cursor: "pointer",
                          padding: "2px 6px",
                          fontSize: 13,
                        }}
                      >
                        {emoji} {users.length}
                      </button>
                    ))}
                  </div>
                )}

                {/* Emoji add row + own message actions */}
                <div style={{ display: "flex", gap: 4, marginTop: 4, flexWrap: "wrap" }}>
                  {EMOJI_LIST.map((emoji) => (
                    <button
                      key={emoji}
                      onClick={() => handleReaction(msg, emoji)}
                      title={`${emoji} 리액션`}
                      style={{
                        background: "transparent",
                        border: "none",
                        cursor: "pointer",
                        fontSize: 15,
                        padding: "0 2px",
                        opacity: 0.5,
                        lineHeight: 1,
                      }}
                    >
                      {emoji}
                    </button>
                  ))}
                  {msg.sender === identity && editingId !== msg.id && (
                    <>
                      <button
                        onClick={() => startEdit(msg)}
                        style={{
                          marginLeft: 4,
                          background: "transparent",
                          border: "none",
                          color: "#72767d",
                          cursor: "pointer",
                          fontSize: 12,
                        }}
                      >
                        수정
                      </button>
                      <button
                        onClick={() => handleDelete(msg)}
                        style={{
                          background: "transparent",
                          border: "none",
                          color: "#ed4245",
                          cursor: "pointer",
                          fontSize: 12,
                        }}
                      >
                        삭제
                      </button>
                    </>
                  )}
                </div>
              </>
            )}
          </div>
        ))}
        <div ref={bottomRef} />
      </div>

      {/* Input */}
      <form
        onSubmit={handleSend}
        style={{
          display: "flex",
          padding: 12,
          gap: 8,
          borderTop: "1px solid #3b3d44",
          flexShrink: 0,
        }}
      >
        <input
          value={input}
          onChange={(e) => setInput(e.target.value)}
          placeholder="메시지 입력…"
          disabled={sending}
          style={{
            flex: 1,
            background: "#383a40",
            border: "1px solid #3b3d44",
            borderRadius: 4,
            color: "#dcddde",
            padding: "6px 10px",
            fontSize: 14,
          }}
        />
        <button
          type="submit"
          disabled={sending || !input.trim()}
          style={{
            background: "#5865f2",
            border: "none",
            borderRadius: 4,
            color: "#fff",
            cursor: "pointer",
            padding: "6px 12px",
            fontWeight: 600,
          }}
        >
          전송
        </button>
      </form>
    </div>
  );
}
