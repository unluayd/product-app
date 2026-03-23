# `test/infrastructure/product_repository_test.go` — satır satır açıklama

**Konum:** `test/infrastructure/product_repository_test.go`  
**Rol:** `ProductRepository` için **entegrasyon testleri** — gerçek PostgreSQL.

---

## Jargon

| Terim | Anlamı |
|--------|--------|
| **Integration test** | Birden fazla bileşen (burada Go + PostgreSQL) birlikte doğrulanır. |
| **testing.T** | Go test API’si: hata loglama, `t.Run` alt testleri. |
| **testify assert** | `assert.Equal` ile beklenen/gerçek karşılaştırması; başarısızlıkta test kırılır. |
| **TestMain** | Paketteki tüm testlerden önce/sonra bir kez çalışan özel fonksiyon; burada DB havuzu açılır. |

---

## 1–18: Paket, import, paket değişkenleri

| Satır | Açıklama |
|-------|----------|
| 16–18 | `productRepository`, `dbPool`, `ctx` — tüm test fonksiyonları paylaşır (sıralı testler için dikkat: paralel test riski). |

---

## 20–38: `TestMain`

| Satır | Açıklama |
|-------|----------|
| 21 | `m *testing.M` — `m.Run()` tüm `Test*` fonksiyonlarını çalıştırır. |
| 22 | `ctx` ataması. |
| 25–32 | **Sabit** `postgresql.Config`: `Port: "6432"`, `Password: "postgres"` — Docker örneğine göre; yerel 5432/123 ise testler bağlanamaz; README ve kod yorumunda belirtilmiş. |
| 34 | `NewProductRepository`. |
| 35–37 | Log + `os.Exit(exitCode)` — test sürecinin çıkış kodu. |

**Not:** `defer dbPool.Close()` yok; süreç bitince OS kapatır; uzun süreli süreçte sızıntı olabilir.

---

## 41–48: `setup` / `clear`

- `setup` → `TestDataInitialize`
- `clear` → `TruncateTestData`

---

## 51–91: `TestGetAllProducts`

1. `setup` — 4 satır INSERT.
2. `t.Run` alt testi.
3. `GetAllProducts()` — uzunluk 4, içerik `expectedProducts` ile bire bir.
4. `clear`.

**Beklenti:** `id` 1..4 sıralı (TRUNCATE + INSERT sırası).

---

## 94–127: `TestGetAllProductsByStore`

- `ABC TECH` için 3 ürün; `Lambader` farklı mağazada.

---

## 130–154: `TestAddProduct`

- Tablo önce temiz (`clear` önceki testten); bu test `setup` **çağırmıyor** — boş tablo varsayımı.
- Tek ürün eklenir, `id` 1 beklenir.

---

## 157–172: `TestGetProductById`

- `setup` ile 4 ürün.
- `GetById(1)` başarılı eşleşme.
- `GetById(5)` hata mesajı string eşitliği.

---

## 175–183: `TestDeleteById`

- Silme sonrası `GetById(1)` hata.

---

## 186–196: `TestUpdatePrice`

- Önce fiyat 3000, `UpdatePrice` ile 4000, tekrar okuma.

---

## Özet

Bu dosya **repository + gerçek DB + şema** uyumunu doğrular. Ortam değişkeni yerine kod içi `Config` kullanımı taşınabilirliği sınırlar; bilinçli trade-off.

---

**Önceki:** [14-test-infrastructure-test_data_clear.md](14-test-infrastructure-test_data_clear.md) · **Sonraki:** [16-test-service-fake_product_repository.md](16-test-service-fake_product_repository.md)
