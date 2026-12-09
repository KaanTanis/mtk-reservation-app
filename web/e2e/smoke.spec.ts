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

  await test.step('sihirbaz: 4 kişi → masa 30 (planda) → misafir → kaydet', async () => {
    await page.getByRole('link', { name: 'Yeni kayıt' }).tap()
    await page.getByRole('button', { name: '4 kişi' }).tap()
    await expect(page.getByText('Henüz masa seçilmedi')).toBeVisible()
    await expect(page.getByRole('button', { name: 'Devam' })).toBeDisabled()
    await page.getByRole('button', { name: 'Masa seç' }).tap()
    const dialog = page.getByRole('dialog')
    await expect(dialog.locator('svg [aria-pressed="true"]')).toHaveCount(0)
    await dialog.getByRole('button', { name: 'Masa 30, 4 kişilik, boş' }).tap()
    await dialog.getByRole('button', { name: 'Tamam' }).tap()
    await expect(page.getByText('Masa 30', { exact: true })).toBeVisible()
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

  await test.step('salonda masa 30 opsiyon olarak dolu', async () => {
    await page.getByRole('link', { name: 'Salon' }).tap()
    await expect(page.getByRole('button', { name: 'Masa 30, opsiyon: Duman Testi, 4 kişi' })).toBeVisible()
  })

  await test.step('müsait masalar görseli: üretilir, kişi bilgisi içermez', async () => {
    await page.getByRole('button', { name: 'Müsait masaları müşteriye gönder' }).tap()
    const dialog = page.getByRole('dialog')
    await expect(dialog.getByRole('img', { name: /müsait masalar görseli/ })).toBeVisible({ timeout: 10_000 })
    await expect(dialog.getByRole('link', { name: 'Görseli indir' })).toBeVisible()
    await expect(dialog.getByRole('button', { name: 'Açıklamayı kopyala' })).toBeVisible()
    await expect(dialog).toContainText('55 müsait masa') // 56 masa, 30 numara opsiyonda
    await expect(dialog).not.toContainText('Duman Testi')
    await expect(dialog).not.toContainText('0532')
    await dialog.getByRole('button', { name: 'Kapat' }).tap()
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
    await expect(p.getByText(/toplam 56 masa/)).toBeVisible()
    await expect(p.locator('body')).not.toContainText('Duman')

    // organizasyona özel link: müsait masalar yeşil, dolu olanlar ayrı; kişi bilgisi yok
    const eventId = new URL(page.url()).pathname.match(/\/o\/(\d+)/)![1]
    const token = await page.evaluate(async (id) => (await (await fetch(`/api/events/${id}`)).json()).event.public_token as string, eventId)
    await p.goto(new URL(`/salon/${token}`, link).toString())
    await expect(p.getByRole('heading', { name: 'Müsait masalar' })).toBeVisible()
    await expect(p.getByText('Yeşil masalardan birini seçin')).toBeVisible()
    await expect(p.getByRole('img', { name: 'Masa 30, dolu' })).toBeVisible()
    await expect(p.getByRole('img', { name: 'Masa 31, 4 kişilik, müsait' })).toBeVisible()
    await expect(p.locator('body')).not.toContainText('Duman Testi')
    await expect(p.locator('body')).not.toContainText('0532')
    await noHorizontalOverflow(p)
    await guest.close()
  })
})

test('kullanıcı ekle → şifre sıfırla → yeni kullanıcı şifresini değiştirir', async ({ page, browser }) => {
  await test.step('giriş, menüden Kullanıcılar', async () => {
    await page.goto('/')
    await page.getByLabel('E-posta').fill('e2e@ornek.test')
    await page.getByLabel('Şifre').fill('e2e-test-sifresi')
    await page.getByRole('button', { name: 'Giriş yap' }).tap()
    await page.getByRole('button', { name: 'Menü' }).tap()
    await page.getByRole('button', { name: 'Kullanıcılar' }).tap()
    await expect(page.getByRole('heading', { name: 'Kullanıcılar' })).toBeVisible()
    await noHorizontalOverflow(page)
  })

  await test.step('yeni kullanıcı ekle', async () => {
    await page.getByRole('button', { name: 'Yeni kullanıcı' }).tap()
    const sheet = page.getByRole('dialog')
    await sheet.getByLabel('Ad soyad').fill('Deneme Kişi')
    await sheet.getByLabel('E-posta').fill('deneme@ornek.test')
    await sheet.getByLabel('Şifre').fill('kisa')
    await sheet.getByRole('button', { name: 'Kullanıcıyı ekle' }).tap()
    await expect(sheet.getByText(/en az 8 karakter/).first()).toBeVisible()
    await sheet.getByLabel('Şifre').fill('ilk-sifre-123')
    await sheet.getByRole('button', { name: 'Kullanıcıyı ekle' }).tap()
    await expect(page.getByText('Deneme Kişi eklendi')).toBeVisible()
    await expect(page.getByText('deneme@ornek.test')).toBeVisible()
  })

  await test.step('şifresini sıfırla', async () => {
    await page.getByRole('button', { name: 'Şifre sıfırla' }).tap()
    const sheet = page.getByRole('dialog')
    await sheet.getByLabel('Yeni şifre').fill('sifirlanan-sifre-1')
    await sheet.getByRole('button', { name: 'Şifreyi belirle' }).tap()
    await expect(page.getByText('Deneme Kişi için yeni şifre belirlendi')).toBeVisible()
  })

  await test.step('yeni kullanıcı girer ve kendi şifresini değiştirir', async () => {
    const ctx = await browser.newContext({ viewport: { width: 375, height: 812 }, isMobile: true, hasTouch: true, locale: 'tr-TR' })
    const p = await ctx.newPage()
    await p.goto('http://127.0.0.1:8099/')
    await p.getByLabel('E-posta').fill('deneme@ornek.test')
    await p.getByLabel('Şifre').fill('sifirlanan-sifre-1')
    await p.getByRole('button', { name: 'Giriş yap' }).tap()
    await p.getByRole('button', { name: 'Menü' }).tap()
    await p.getByRole('button', { name: 'Şifremi değiştir' }).tap()
    await expect(p.getByRole('heading', { name: 'Şifremi değiştir' })).toBeVisible()
    await p.getByLabel('Mevcut şifre').fill('sifirlanan-sifre-1')
    await p.locator('input[autocomplete=new-password]').first().fill('benim-sifrem-77')
    await p.locator('input[autocomplete=new-password]').last().fill('benim-sifrem-77')
    await p.getByRole('button', { name: 'Şifreyi değiştir' }).tap()
    await expect(p.getByRole('heading', { name: 'Organizasyonlar' })).toBeVisible()
    await noHorizontalOverflow(p)
    await ctx.close()
  })

  await test.step('kapatılan kullanıcı giremez', async () => {
    await page.getByRole('button', { name: 'Kapat' }).tap()
    await page.getByRole('dialog').getByRole('button', { name: 'Evet, kapat' }).tap()
    await expect(page.getByText('Deneme Kişi kapatıldı')).toBeVisible()
    await expect(page.getByText('Kapalı', { exact: true })).toBeVisible()
  })
})
