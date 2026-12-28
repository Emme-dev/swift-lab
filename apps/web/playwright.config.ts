import { defineConfig } from "@playwright/test";

/** Run by "npm run test:web", which starts the whole system first. */
export default defineConfig({
  testDir: "tests/e2e",
  outputDir: "test-results",
  // The tests share accounts and the sign-in limits of one network address.
  workers: 1,
  forbidOnly: Boolean(process.env.CI),
  reporter: "list",
  timeout: 90_000,
  use: {
    baseURL: "http://localhost:3000",
    trace: "retain-on-failure",
  },
  projects: [
    {
      name: "phone",
      use: {
        viewport: { width: 360, height: 740 },
        hasTouch: true,
        isMobile: true,
      },
    },
    { name: "laptop", use: { viewport: { width: 1280, height: 800 } } },
  ],
});
