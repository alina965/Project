import { defineConfig } from '@playwright/test'

export default defineConfig({
  testDir: './tests',
  testMatch: '**/*.spec.ts',
  fullyParallel: false,
  workers: 1,
  timeout: 30000,
  use: { baseURL: 'http://127.0.0.1:18080', channel: 'chrome', headless: true, viewport: { width: 1440, height: 1000 } },
  webServer: { command: 'node tests/server.mjs', url: 'http://127.0.0.1:18080/api/products', reuseExistingServer: false, timeout: 120000 },
})
