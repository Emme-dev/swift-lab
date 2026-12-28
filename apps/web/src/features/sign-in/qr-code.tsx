"use client";

import { useEffect, useState } from "react";
import styles from "./qr-code.module.css";

const MARGIN = 4; // The standard asks for an empty edge of four squares.

/** Draws a QR code in the browser. The text is a secret, so it never leaves this page. */
export function QrCode({
  text,
  label,
}: Readonly<{ text: string; label: string }>) {
  const [drawing, setDrawing] = useState<{ size: number; path: string }>();
  useEffect(() => {
    let isCurrent = true;
    // Few people need this, and only once, so it is loaded when it is shown.
    void import("qrcode").then(({ create }) => {
      const { size, data } = create(text, {
        errorCorrectionLevel: "M",
      }).modules;
      let path = "";
      for (let index = 0; index < data.length; index++)
        if (data[index])
          path += `M${(index % size) + MARGIN} ${Math.floor(index / size) + MARGIN}h1v1h-1z`;
      if (isCurrent) setDrawing({ size: size + 2 * MARGIN, path });
    });
    return () => {
      isCurrent = false;
    };
  }, [text]);

  const size = drawing?.size ?? 1;
  return (
    <svg
      className={styles.plate}
      viewBox={`0 0 ${size} ${size}`}
      role="img"
      aria-label={label}
      shapeRendering="crispEdges"
    >
      <path d={drawing?.path} fill="currentColor" />
    </svg>
  );
}
