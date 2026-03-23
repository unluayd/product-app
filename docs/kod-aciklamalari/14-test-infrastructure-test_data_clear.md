# `test/infrastructure/test_data_clear.go` — satır satır açıklama

**Konum:** `test/infrastructure/test_data_clear.go`  
**Rol:** Entegrasyon testleri sonrası tabloyu **boşaltıp** serial sayaçları sıfırlamak.

---

## Jargon

| Terim | Anlamı |
|--------|--------|
| **TRUNCATE** | Tabloyu hızlıca boşaltır; `DELETE`’den farklı olarak bazı ortamlarda log/performans farkı vardır. |
| **RESTART IDENTITY** | `bigserial`/`serial` ile üretilen id sayacını başa alır; böylece bir sonraki INSERT yine 1’den başlayabilir. |

---

## Satır satır

| Satır | İçerik | Açıklama |
|-------|--------|----------|
| 1 | `package infrastructure` | `test_data_initialize` ile aynı paket. |
| 3 | Dosya üstü yorum | TRUNCATE amacı. |
| 5–9 | import | `context`, `pgxpool`, `log`. |
| 11–12 | `TruncateTestData` imzası | `ctx` ve `dbPool` — `Exec` için gerekli. |
| 13 | SQL string | `TRUNCATE products.products RESTART IDENTITY` — şema.tablo üretimle uyumlu. |
| 14–17 | Hata/başarı logları | |

---

## Go notu: Yorum `package` ile `import` arasında

Bu dosyada açıklama satırı `package`’tan hemen sonra, `import`’tan önce gelir. Go’da geçerlidir; stil olarak çoğu ekip yorumu `import` bloğunun altına koyar — ikisi de derlenir.

---

## Özet

`clear()` ile testler birbirine “kirli tablo” bırakmaz; `TestGetAllProducts` gibi testler her seferinde öngörülen id’lere güvenebilir.

---

**Önceki:** [13-test-infrastructure-test_data_initialize.md](13-test-infrastructure-test_data_initialize.md) · **Sonraki:** [15-test-infrastructure-product_repository_test.md](15-test-infrastructure-product_repository_test.md)
