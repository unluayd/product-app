# `test/service/fake_product_repository.go` — satır satır açıklama

**Konum:** `test/service/fake_product_repository.go`  
**Rol:** `persistence.IProductRepository` arayüzünün **bellek içi (in-memory)** sahte uygulaması; SQL yok.

---

## Jargon

| Terim | Anlamı |
|--------|--------|
| **Fake / stub / mock** | Testte gerçek bağımlılığı taklit eden nesne. **Fake:** basit çalışan alternatif; **stub:** eksik/yanıltıcı dönüş; burada karışık. |
| **Slice (`[]domain.Product`)** | Dinamik dizi; `append` ile büyür. |

---

## Satır satır

| Satır | İçerik | Açıklama |
|-------|--------|----------|
| 1 | `package service` | `product_service_test.go` ile **aynı paket**; testler doğrudan `NewFakeProductRepository` görür. |
| 3 | Dosya yorumu | Sahte depo amacı. |
| 5–8 | import | `domain`, `persistence` (arayüz tipi için). |
| 10–12 | `FakeProductRepository` | Tek alan: `products` dilimi. |
| 15–19 | `NewFakeProductRepository` | **Parametre:** başlangıç ürün listesi — kopyalanmaz, aynı slice referansı kullanılabilir (dikkat: test birbirini etkilerse paylaşılan mutasyon). Burada test `append` ile aynı dilimi büyütür. |
| 22–24 | `GetAllProducts` | Dilimi olduğu gibi döndürür. |
| 27–30 | `GetAllProductsByStore` | **Her zaman boş dilim** — `storeName` kullanılmıyor; yorum “todo”. Servis testleri bu metodu çağırmıyor. |
| 33–42 | `AddProduct` | `Id`: `len+1` — sıra tabanlı basit id üretimi; DB seq ile aynı garanti yok. |
| 45–48 | `GetById` | **Stub:** her zaman boş ürün ve `nil` hata — gerçekçi değil. |
| 51–53 | `DeleteById` | **No-op:** her zaman `nil`. |
| 56–58 | `UpdatePrice` | **No-op:** her zaman `nil`. |

---

## Neden eksik implementasyon?

Birim testler yalnızca **GetAllProducts** ve **Add** (ve indirim validasyonu) ile sınırlı; diğer metotlar çağrılmadığı için test geçer. Genişletilirse fake doldurulmalıdır.

---

## Özet

Hızlı, DB’siz servis testi için **minimum** repository taklidi; üretimde kullanılmaz.

---

**Önceki:** [15-test-infrastructure-product_repository_test.md](15-test-infrastructure-product_repository_test.md) · **Sonraki:** [17-test-service-product_service_test.md](17-test-service-product_service_test.md)
