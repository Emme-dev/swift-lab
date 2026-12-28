"use client";

import { TextInput } from "@astryxdesign/core/TextInput";
import { useEffect, useEffectEvent, useState } from "react";

const PAUSE = 300;

/** Searches when the person stops typing for a moment. */
export function SearchField({
  label,
  placeholder,
  value,
  startsEmpty,
  onSearch,
}: Readonly<{
  label: string;
  placeholder: string;
  value: string;
  /** After clearing, because the address follows a moment later. */
  startsEmpty: boolean;
  onSearch: (value: string) => void;
}>) {
  const [text, setText] = useState(startsEmpty ? "" : value);
  const search = useEffectEvent(() => {
    if (text.trim() !== value) onSearch(text);
  });
  useEffect(() => {
    const timer = setTimeout(search, PAUSE);
    return () => clearTimeout(timer);
  }, [text]);
  return (
    <TextInput
      type="search"
      size="lg"
      label={label}
      placeholder={placeholder}
      value={text}
      onChange={setText}
      startIcon="search"
      width="100%"
    />
  );
}
