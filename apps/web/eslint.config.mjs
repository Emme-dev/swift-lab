import nextVitals from "eslint-config-next/core-web-vitals";
import nextTypescript from "eslint-config-next/typescript";

const config = [
  { ignores: ["src/generated/**", "src/themes/swift-lab/swift-lab.*"] },
  ...nextVitals,
  ...nextTypescript,
];

export default config;
