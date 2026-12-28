"use client";

import dynamic from "next/dynamic";
import { createContext, use, useState, type ReactNode } from "react";

const Toaster = dynamic(() =>
  import("./toaster").then(({ Toaster }) => Toaster),
);

const DoneContext = createContext<(text: string) => void>(() => undefined);

/** Stays while people move between pages, so that a message survives the move. */
export function DoneMessages({ children }: Readonly<{ children: ReactNode }>) {
  const [said, setSaid] = useState<{ text: string; count: number }>();
  const [say] = useState(
    () => (text: string) =>
      setSaid((last) => ({ text, count: (last?.count ?? 0) + 1 })),
  );
  return (
    <DoneContext value={say}>
      {children}
      {said && <Toaster key={said.count} text={said.text} />}
    </DoneContext>
  );
}

/** Returns a function that says that something succeeded. Failures stay on the page instead. */
export const useDone = () => use(DoneContext);
