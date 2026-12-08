import { expect, test } from '@playwright/test'
import { execSync } from 'node:child_process'

// Şifre kodda değil, data/DENEME-GIRIS.txt içinde (gitignore'lu).
function demoPassword(): string {
  const out = execSync("sed -n 's/^Şifre:[[:space:]]*//p' ../data/DENEME-GIRIS.txt", { encoding: 'utf8' })
  return out.trim()
}

// README ekran görüntüleri: deneme sunucusundaki gerçek ekranlar.
// Şifre data/DENEME-GIRIS.txt'ten okunur; asla loglanmaz/kaydedilmez.
test('readme ekran görüntüleri', async ({ page }) => {
  await test.step('giriş', async () => {
    await page.goto('/login')
    await page.getByLabel('E-posta').fill('deneme@ornek.com')
    await page.getByLabel('Şifre').fill(demoPassword())
    await page.getByRole('button', { name: 'Giriş yap' }).click()
    await expect(page.getByRole('heading', { name: 'Organizasyonlar' })).toBeVisible({ timeout: 15000 })
  })

  await test.step('organizasyonlar listesi', async () => {
    await page.waitForTimeout(800)
    await page.screenshot({ path: '../docs/screenshots/01-organizasyonlar.png' })
  })

  // İlk organizasyona gir
  await test.step('organizasyon detayı', async () => {
    const firstOrg = page.locator('a[href^="/o/"]').first()
    await firstOrg.click()
    await page.waitForTimeout(1200)
    await page.screenshot({ path: '../docs/screenshots/02-organizasyon-detay.png', fullPage: true })
  })

  await test.step('salon görünümü', async () => {
    const salonLink = page.getByRole('link', { name: 'Salon' })
    if (await salonLink.count()) {
      await salonLink.click()
      await page.waitForTimeout(1200)
      await page.screenshot({ path: '../docs/screenshots/03-salon.png', fullPage: true })
    } else {
      // ?gorunum=salon varyantını dene
      await page.goto(page.url() + '?gorunum=salon')
      await page.waitForTimeout(1200)
      await page.screenshot({ path: '../docs/screenshots/03-salon.png', fullPage: true })
    }
  })

  // Genel (public) salon sayfası — girişsiz
  await test.step('misafir salon ekranı', async () => {
    await page.context().clearCookies()
    await page.goto('/salon')
    await page.waitForTimeout(1200)
    await page.screenshot({ path: '../docs/screenshots/04-misafir-salon.png', fullPage: true })
  })
})
