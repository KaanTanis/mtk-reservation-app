import { expect, test, type Page } from '@playwright/test'

async function noHorizontalOverflow(page: Page) {
  const overflow = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth)
  expect(overflow).toBe(0)
}

test('organizasyon → kayıt sihirbazı → salon → kesinleştir → misafire link', async ({ page, browser }) => {
  const date = new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Istanbul' }).format(Date.now() + 20 * 86_400_000)

  await test.step('giriş', async () => {
    await page.goto('/')
    await page.getByLabel('E-posta').fill('e2e@ornek.test')
    await page.getByLabel('Şifre').fill('e2e-test-sifresi')
    await page.getByRole('button', { name: 'Giriş yap' }).tap()
    await expect(page.getByRole('heading', { name: 'Organizasyonlar' })).toBeVisible()
  })

  await test.step('organizasyon oluştur', async () => {
    await page.getByRole('button', { name: 'Yeni organizasyon' }).first().tap()
    const sheet = page.getByRole('dialog')
    await sheet.getByPlaceholder('Örn. Yılbaşı 2027').fill('Duman Yılbaşı')
    await sheet.locator('input[type=date]').fill(date)
    await sheet.getByRole('button', { name: 'Oluştur' }).tap()
    await expect(page.getByRole('heading', { name: 'Duman Yılbaşı' })).toBeVisible()
    await noHorizontalOverflow(page)
  })

  await test.step('sihirbaz: 4 kişi → masa 24 (planda) → misafir → kaydet', async () => {
    await page.getByRole('link', { name: 'Yeni kayıt' }).tap()
    await page.getByRole('button', { name: '4 kişi' }).tap()
    await expect(page.getByText('En uygun boş masa')).toBeVisible()
    await page.getByRole('button', { name: 'Başka masa seç' }).tap()
    const dialog = page.getByRole('dialog')
    const suggested = await dialog.locator('svg [aria-pressed="true"]').getAttribute('aria-label')
    await dialog.getByRole('button', { name: suggested! }).tap()
    await dialog.getByRole('button', { name: 'Masa 24, 4 kişilik, boş' }).tap()
    await dialog.getByRole('button', { name: 'Tamam' }).tap()
    await expect(page.getByText('Masa 24', { exact: true })).toBeVisible()
    await page.getByRole('button', { name: 'Devam' }).tap()
    await page.getByLabel('Ad soyad').fill('Duman Testi')
    await page.getByLabel('Telefon').fill('0532 000 11 22')
    await page.getByRole('button', { name: 'Devam' }).tap()
    await expect(page.getByRole('heading', { name: 'Duman Testi' })).toBeVisible()
    await page.getByRole('button', { name: 'Kaydı ekle' }).tap()
    await expect(page.getByText('Kayıt eklendi')).toBeVisible()
    await expect(page.getByText('Duman Testi')).toBeVisible()
    await noHorizontalOverflow(page)
  })

  await test.step('salonda masa 24 opsiyon olarak dolu', async () => {
    await page.getByRole('link', { name: 'Salon' }).tap()
    await expect(page.getByRole('button', { name: 'Masa 24, opsiyon: Duman Testi, 4 kişi' })).toBeVisible()
    await page.getByRole('link', { name: 'Liste' }).tap()
  })

  await test.step('kesinleştir', async () => {
    await page.getByRole('button', { name: 'Kesinleştir' }).tap()
    await expect(page.getByText('Duman Testi kesinleşti')).toBeVisible()
  })

  const link = await test.step('kartı aç, misafire link oluştur', async () => {
    await page.getByText('Duman Testi', { exact: true }).tap()
    const card = page.getByRole('dialog')
    await card.getByRole('button', { name: 'Link oluştur' }).tap()
    const wa = await card.getByRole('link', { name: 'WhatsApp ile gönder' }).getAttribute('href')
    const url = decodeURIComponent(wa!).match(/https?:\/\/\S+\/r\/[\w-]{43}/)?.[0]
    expect(url).toBeTruthy()
    return url!
  })

  await test.step('misafir (oturumsuz) linki ve salon planını açar', async () => {
    const guest = await browser.newContext({ viewport: { width: 375, height: 812 }, isMobile: true, hasTouch: true })
    const p = await guest.newPage()
    await p.goto(link)
    await expect(p.getByRole('heading', { name: 'Rezervasyonunuz' })).toBeVisible()
    await expect(p.getByText('Duman Yılbaşı')).toBeVisible()
    await expect(p.getByText('Duman T.', { exact: true })).toBeVisible()
    await expect(p.locator('body')).not.toContainText('0532')
    await noHorizontalOverflow(p)
    await p.goto(new URL('/salon', link).toString())
    await expect(p.getByText(/toplam 55 masa/)).toBeVisible()
    await expect(p.locator('body')).not.toContainText('Duman')
    await guest.close()
  })
})
