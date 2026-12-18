import { defineConfig, devices } from "@playwright/test";

// Expects the API on :8080 and the built web app on :4173 (`vite preview`,
// which proxies /api to the API). `make e2e` and CI start both.
export default defineConfig({
  testDir: "tests",
  retries: process.env.CI ? 1 : 0,
  reporter: process.env.CI ? [["github"], ["html", { open: "never" }]] : "list",
  use: {
    baseURL: process.env.E2E_BASE_URL ?? "http://localhost:4173",
    trace: "retain-on-failure",
  },
  projects: [{ name: "mobile", use: { ...devices["Pixel 7"] } }],
});
