import { useCallback, useEffect, useRef } from "react";
import type { Element, Point } from "./whiteboard";

type Props = {
  elements: Element[];
  color: string;
  enabled: boolean;
  onStroke: (el: Element) => void;
  strokeWidth?: number;
};

function drawStroke(ctx: CanvasRenderingContext2D, el: Element, w: number, h: number) {
  if (el.points.length === 0) return;
  ctx.strokeStyle = el.color;
  ctx.lineWidth = el.width;
  ctx.lineJoin = "round";
  ctx.lineCap = "round";
  ctx.beginPath();
  el.points.forEach((p, i) => {
    const x = p.x * w, y = p.y * h;
    if (i === 0) ctx.moveTo(x, y); else ctx.lineTo(x, y);
  });
  ctx.stroke();
}

export function WhiteboardCanvas({ elements, color, enabled, onStroke, strokeWidth = 3 }: Props) {
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const drawing = useRef<Point[] | null>(null);

  const redraw = useCallback(() => {
    const canvas = canvasRef.current;
    const ctx = canvas?.getContext("2d");
    if (!canvas || !ctx) return;
    const { width: w, height: h } = canvas;
    ctx.clearRect(0, 0, w, h);
    for (const el of elements) drawStroke(ctx, el, w, h);
    if (drawing.current && drawing.current.length) {
      drawStroke(ctx, { id: "_tmp", type: "stroke", color, width: strokeWidth, points: drawing.current }, w, h);
    }
  }, [elements, color, strokeWidth]);

  // 컨테이너 크기에 캔버스 비트맵 맞추기 + 재드로우
  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    const fit = () => {
      const rect = canvas.getBoundingClientRect();
      if (canvas.width !== Math.round(rect.width) || canvas.height !== Math.round(rect.height)) {
        canvas.width = Math.round(rect.width);
        canvas.height = Math.round(rect.height);
      }
      redraw();
    };
    fit();
    const ro = new ResizeObserver(fit);
    ro.observe(canvas);
    return () => ro.disconnect();
  }, [redraw]);

  useEffect(() => { redraw(); }, [redraw]);

  const toNorm = (e: React.PointerEvent): Point => {
    const rect = canvasRef.current!.getBoundingClientRect();
    return { x: (e.clientX - rect.left) / rect.width, y: (e.clientY - rect.top) / rect.height };
  };

  const onDown = (e: React.PointerEvent) => {
    if (!enabled) return;
    (e.currentTarget as HTMLCanvasElement).setPointerCapture(e.pointerId);
    drawing.current = [toNorm(e)];
  };
  const onMove = (e: React.PointerEvent) => {
    if (!enabled || !drawing.current) return;
    drawing.current.push(toNorm(e));
    redraw();
  };
  const finish = () => {
    if (!enabled || !drawing.current) return;
    const points = drawing.current;
    drawing.current = null;
    if (points.length === 0) { redraw(); return; }
    onStroke({ id: crypto.randomUUID(), type: "stroke", color, width: strokeWidth, points });
  };

  return (
    <canvas
      ref={canvasRef}
      className="wb-canvas"
      style={{ touchAction: "none", cursor: enabled ? "crosshair" : "default" }}
      onPointerDown={onDown}
      onPointerMove={onMove}
      onPointerUp={finish}
      onPointerCancel={finish}
    />
  );
}
