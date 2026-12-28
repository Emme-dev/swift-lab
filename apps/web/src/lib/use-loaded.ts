import { useEffect, useState } from "react";

/** Loads a large part of the interface when it is wanted, so that the first view stays small. */
export function useLoaded<Part>(
  load: () => Promise<Part>,
  isWanted: boolean,
): { part?: Part; failure?: unknown } {
  const [result, setResult] = useState<{ part?: Part; failure?: unknown }>({});
  useEffect(() => {
    if (!isWanted) return;
    let isCurrent = true;
    load().then(
      (part) => {
        if (isCurrent) setResult({ part });
      },
      (failure: unknown) => {
        if (isCurrent) setResult({ failure });
      },
    );
    return () => {
      isCurrent = false;
    };
  }, [isWanted, load]);
  return result;
}
