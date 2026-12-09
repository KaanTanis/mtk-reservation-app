-- Her organizasyonun, müşteriye gönderilen salon linki için tahmin edilemez bir kodu olur
-- (/salon/KOD). Kod yalnız bu organizasyonun masa doluluğunu açar; isim, telefon, not yok.
ALTER TABLE events ADD COLUMN public_token TEXT NOT NULL DEFAULT '';
UPDATE events SET public_token = lower(hex(randomblob(16))) WHERE public_token = '';
CREATE UNIQUE INDEX idx_events_public_token ON events (public_token) WHERE public_token <> '';
