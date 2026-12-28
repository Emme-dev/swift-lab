"use client";

import dynamic from "next/dynamic";
import type { ReactNode } from "react";
import { useMediaQuery } from "./use-media-query";

export interface OverlayProps {
  title: string;
  onClose: () => void;
  children: ReactNode;
}

const OverlayDialog = dynamic(() =>
  import("./overlay-dialog").then(({ OverlayDialog }) => OverlayDialog),
);
const OverlaySheet = dynamic(() =>
  import("./overlay-sheet").then(({ OverlaySheet }) => OverlaySheet),
);

/** A short task over the page: a dialog on laptops, and a sheet from below on phones. */
export function Overlay(props: Readonly<OverlayProps>) {
  const isPhone = useMediaQuery("(max-width: 767px)");
  return isPhone ? <OverlaySheet {...props} /> : <OverlayDialog {...props} />;
}
