// The Swift Lab theme. docs/DESIGN.md sections 2 to 4 decide every value here, and this file is the
// only place in the app that holds colour values. After a change, run "npm run theme:build".
import { defineTheme } from "@astryxdesign/core/theme";

const LIGHT = {
  primary: "#0E3B2E",
  lime: "#B6F06E",
  background: "#F5F5EE",
  surface: "#FFFFFF",
  raised: "#FFFFFF",
  text: "#0B2A21",
  secondary: "#5F6F68",
  border: "#E2E5DC",
  onTrack: "#1B7A43",
  atRisk: "#8A5A00",
  breached: "#B3261E",
};
const DARK = {
  primary: "#B6F06E",
  lime: "#B6F06E",
  background: "#0A1F18",
  surface: "#102A22",
  raised: "#16362C",
  text: "#F2F5EF",
  secondary: "#A7B5AE",
  border: "#23443A",
  onTrack: "#4FCB86",
  atRisk: "#F2B544",
  breached: "#FF8F85",
};
type Name = keyof typeof LIGHT;
type Pair = [light: string, dark: string];

const both = (light: Name, dark: Name = light): Pair => [
  LIGHT[light],
  DARK[dark],
];
/** A palette colour at reduced opacity, which only hover, selection, shadows and backdrops may use. */
const faded = (hex: string, percent: number): string =>
  hex +
  Math.round((percent / 100) * 255)
    .toString(16)
    .padStart(2, "0")
    .toUpperCase();
const css = ([light, dark]: Pair): string => `light-dark(${light}, ${dark})`;
const each = (names: string[], value: Pair | string) =>
  Object.fromEntries(names.map((name) => [name, value]));

const text = both("text");
const secondary = both("secondary");
const surface = both("surface");
const border = both("border");
const primary = both("primary");
const shadow: Pair = [faded(DARK.background, 10), faded(DARK.background, 40)];
const highlight = "var(--swift-lab-highlight)";
const onHighlight = "var(--swift-lab-on-highlight)";

/** Astryx also has named colours. Every one is replaced, so that no default colour can appear. */
const status = (names: string[], value: Pair) =>
  Object.assign(
    {},
    ...names.map((name) => ({
      [`--color-background-${name}`]: surface,
      [`--color-text-${name}`]: value,
      [`--color-icon-${name}`]: value,
      [`--color-border-${name}`]: value,
    })),
  );
const neutral = Object.assign(
  {},
  ...["blue", "cyan", "teal", "purple", "pink", "gray"].map((name) => ({
    [`--color-background-${name}`]: border,
    [`--color-text-${name}`]: text,
    [`--color-icon-${name}`]: secondary,
    [`--color-border-${name}`]: secondary,
  })),
);
const chartShades = [
  ...["blue", "shamrock", "orange", "pink", "purple"],
  ...["red", "teal", "yellow", "gray"],
].flatMap((name) =>
  [1, 2, 3, 4, 5].map((step) => `--color-data-${name}-${step}`),
);
const unusedSeries = [
  ...["purple", "green", "pink", "cyan"],
  ...["red", "brown", "indigo"],
].map((name) => `--color-data-categorical-${name}`);
const syntax = [
  ...["added", "added-marker", "attribute", "constant", "diff-header"],
  ...["function", "keyword", "number", "operator", "property", "removed"],
  ...["removed-marker", "string", "tag", "type", "variable"],
].map((name) => `--color-syntax-${name}`);
const inset = (value: Pair) => `inset 0px 0px 0px 2px ${css(value)}`;

/** Lime alone cannot be seen on a light page, so there it fills the gap inside a deep green line. */
const focusRing = {
  "@light": {
    ":focus-visible": {
      boxShadow: `0 0 0 var(--focus-outline-offset) ${highlight}`,
    },
  },
};
const selected = {
  backgroundColor: highlight,
  color: onHighlight,
};

const selectedOnPage = {
  ...selected,
  boxShadow: `inset 0 0 0 1px ${css(primary)}`,
  "@light": {
    ":focus-visible": {
      boxShadow: `inset 0 0 0 1px ${LIGHT.primary}, 0 0 0 var(--focus-outline-offset) ${highlight}`,
    },
  },
};

export const swiftLabTheme = defineTheme({
  name: "swift-lab",
  tokens: {
    "--color-background-body": both("background"),
    "--color-background-surface": surface,
    "--color-background-card": surface,
    "--color-background-popover": both("surface", "raised"),
    "--color-background-muted": both("background", "raised"),
    "--color-background-inverted": both("primary", "raised"),
    "--color-background-error-inverted": both("breached", "raised"),
    "--color-text-primary": text,
    "--color-icon-primary": text,
    "--color-text-secondary": secondary,
    "--color-icon-secondary": secondary,
    "--color-text-disabled": secondary,
    "--color-icon-disabled": secondary,
    "--color-accent": primary,
    "--color-text-accent": primary,
    "--color-icon-accent": primary,
    "--color-on-accent": both("surface", "background"),
    "--color-accent-muted": [faded(LIGHT.lime, 30), faded(DARK.lime, 10)],
    "--color-border": border,
    "--color-border-control": secondary,
    "--color-border-emphasized": secondary,
    "--color-neutral": border,
    "--color-track": border,
    "--color-skeleton": border,
    "--color-success": both("onTrack"),
    "--color-warning": both("atRisk"),
    "--color-error": both("breached"),
    "--color-info": secondary,
    "--color-on-success": both("surface", "background"),
    "--color-on-warning": both("surface", "background"),
    "--color-on-error": both("surface", "background"),
    "--color-on-info": both("surface", "background"),
    "--color-success-muted": surface,
    "--color-warning-muted": surface,
    "--color-error-muted": surface,
    "--color-info-muted": surface,
    "--color-on-success-muted": text,
    "--color-on-warning-muted": text,
    "--color-on-error-muted": text,
    "--color-on-info-muted": text,
    "--color-on-dark": [DARK.text, DARK.text],
    "--color-on-light": [LIGHT.text, LIGHT.text],
    "--color-overlay-hover": [faded(LIGHT.lime, 20), faded(DARK.text, 5)],
    "--color-overlay-pressed": [faded(LIGHT.lime, 30), faded(DARK.text, 8)],
    "--color-tint-hover": text,
    "--color-overlay": [faded(DARK.background, 50), faded(DARK.background, 50)],
    "--color-shadow": shadow,
    "--shadow-low": `0px 2px 8px ${css(shadow)}`,
    "--shadow-med": `0px 2px 12px ${css(shadow)}`,
    "--shadow-high": `0px 8px 24px ${css(shadow)}`,
    "--shadow-inset-hover": inset(secondary),
    "--shadow-inset-selected": inset(primary),
    "--shadow-inset-success": inset(both("onTrack")),
    "--shadow-inset-warning": inset(both("atRisk")),
    "--shadow-inset-error": inset(both("breached")),
    "--focus-outline-color": primary,

    ...neutral,
    "--color-text-info": text,
    "--color-icon-info": secondary,
    "--color-border-info": secondary,
    ...status(["green"], both("onTrack")),
    ...status(["yellow", "orange"], both("atRisk")),
    ...status(["red"], both("breached")),
    ...each(
      ["text", "icon", "border"].map((part) => `--color-${part}-success`),
      both("onTrack"),
    ),
    ...each(
      ["text", "icon", "border"].map((part) => `--color-${part}-warning`),
      both("atRisk"),
    ),
    ...each(
      ["text", "icon", "border"].map((part) => `--color-${part}-error`),
      both("breached"),
    ),

    ...each(syntax, text),
    "--color-syntax-background": both("background", "raised"),
    "--color-syntax-comment": secondary,
    "--color-syntax-punctuation": secondary,

    ...each([...chartShades, ...unusedSeries], secondary),
    "--color-data-categorical-blue": primary,
    "--color-data-categorical-orange": secondary,
    "--color-data-categorical-teal": both("lime", "text"),
    "--color-data-neutral": secondary,
  },
  localTokens: {
    "--swift-lab-navigation": both("primary", "surface"),
    "--swift-lab-highlight": both("lime"),
    "--swift-lab-on-highlight": both("text", "background"),
  },
  components: {
    heading: {
      "color:primary": { color: css(both("primary", "text")) },
    },
    "side-nav-item": { selected },
    "segmented-control-item": {
      base: { color: "var(--color-text-primary)" },
      selected: selectedOnPage,
    },
    tab: { selected: selectedOnPage },
    banner: {
      base: { borderWidth: "1px", borderStyle: "solid" },
      "status:info": { borderColor: "var(--color-border-info)" },
      "status:success": { borderColor: "var(--color-border-success)" },
      "status:warning": { borderColor: "var(--color-border-warning)" },
      "status:error": { borderColor: "var(--color-border-error)" },
    },
    switch: {
      base: {
        borderWidth: "1px",
        borderStyle: "solid",
        borderColor: "var(--color-border-control)",
      },
    },
    button: { base: focusRing, "isPressed:true": selectedOnPage },
    link: { base: focusRing },
  },
  // The header, sidebar and bottom bar are dark in both modes. Astryx would use its light text
  // colour for the main action there.
  onDark: {
    tokens: {
      "--color-accent": DARK.primary,
      "--color-text-accent": DARK.primary,
      "--color-icon-accent": DARK.primary,
      "--color-on-accent": DARK.background,
      "--color-accent-muted": faded(DARK.lime, 10),
      "--focus-outline-color": DARK.primary,
    },
  },
  adaptations: {
    rules: [
      {
        when: { pointer: "coarse" },
        value: {
          tokens: {
            "--size-element-sm": "44px",
            "--size-element-md": "44px",
            "--size-element-lg": "44px",
          },
          components: { "text-input": { base: { fontSize: "16px" } } },
        },
      },
    ],
  },
});
