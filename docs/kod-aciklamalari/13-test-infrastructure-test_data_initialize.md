# `test/infrastructure/test_data_initialize.go` — satır satır açıklama

**Konum:** `test/infrastructure/test_data_initialize.go`  
**Rol:** Entegrasyon testlerinde `products.products` tablosuna **sabit örnek INSERT** çalıştırmak.

---

## Jargon

| Terim | Anlamı |
|--------|--------|
| **Test fixture** | Testin bilinen başlangıç verisi; tekrarlanabilir senaryo için. |
| `dbPool.Exec` | SQL komutunu çalıştırır; `RowsAffected` ile etkilenen satır sayısı. |

---

## Satır satır

| Satır | İçerik | Açıklama |
|-------|--------|----------|
| 1–2 | Paket yorumu, `package infrastructure` | Test yardımcı paketi; `product_repository_test.go` ile aynı paket. |
| 4–9 | import | `context`, `fmt`, `pgxpool`, `log`. |
| 11–16 | `var INSERT_PRODUCTS` | Çok satırlı SQL string; dört ürün ekler. |
| 12 | `INSERT INTO products.products` | Üretim kodu ile aynı şema.tablo. |
| 20–26 | `TestDataInitialize(ctx, dbPool)` | **Parametreler:** `ctx context.Context` — iptal/zaman aşımı için; `dbPool *pgxpool.Pool` — havuz. |
| 21 | `Exec` — INSERT çalışır. |
| 22–24 | Hata → log. |
| 25 | Başarı → `RowsAffected` ile bilgi logu. |

---

## Neden `var` ile SQL?

Tek seferde çok satırlı metin; fonksiyon içinde de olabilirdi; paket düzeyi test dosyalarından veya başka yardımcılardan yeniden kullanımı kolaylaştırır.

---

## Özet

Testler **bilinen 4 ürün** ile başlasın diye veritabanını doldurur; genelde `setup()` içinden çağrılır.

---

**Önceki:** [12-controller-product_controller.md](12-controller-product_controller.md) · **Sonraki:** [14-test-infrastructure-test_data_clear.md](14-test-infrastructure-test_data_clear.md)
