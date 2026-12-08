import { defineConfig } from '@playwright/test'

// Smoke test against the built binary on a phone-sized screen.
// Uses the installed Google Chrome, so no browser download is needed.
export default defineConfig({
  testDir: './e2e',
  testIgnore: 'readme-shots.spec.ts', // yalnız readme-shots.config.ts ile, deneme sunucusuna karşı çalışır
  reporter: 'list',
  use: {
    channel: 'chrome',
    baseURL: 'http://127.0.0.1:8099',
    viewport: { width: 375, height: 812 },
    isMobile: true,
    hasTouch: true,
    locale: 'tr-TR',
    timezoneId: 'Europe/Istanbul',
    trace: 'retain-on-failure',
  },
  webServer: {
    command: './e2e/server.sh',
    url: 'http://127.0.0.1:8099/healthz',
    reuseExistingServer: false,
    stderr: 'ignore', // request logs
  },
})
