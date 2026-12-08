import { defineConfig } from '@playwright/test'

// README ekran görüntüleri: deneme sunucusundaki gerçek ekranlar (masaüstü).
// Kullanım: BASE_URL=http://192.168.1.13:8097 npx playwright test --config=readme-shots.config.ts
export default defineConfig({
  testDir: './e2e',
  testMatch: 'readme-shots.spec.ts',
  reporter: 'list',
  use: {
    channel: 'chrome',
    baseURL: process.env.BASE_URL ?? 'http://127.0.0.1:8099',
    viewport: { width: 1440, height: 900 },
    locale: 'tr-TR',
    timezoneId: 'Europe/Istanbul',
  },
})
