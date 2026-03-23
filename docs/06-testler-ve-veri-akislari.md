# 06 — Testler ve veri akışları (ileri seviye)

Testler, kodun **otomatik kontrol**üdür: “Şunu yaptığımda şu olmalı” dediğin senaryoları tekrar tekrar çalıştırırsın.

Bu projede **iki tür** test yaklaşımı var: **birim (unit)** ve **entegrasyon (integration)**.

---

## Kısa tanımlar

| Tür | Veritabanı | Ne ölçülür? |
|-----|------------|----------------|
| **Birim testi** | Genelde **yok** (sahte/taklit nesne) | Tek katman (burada çoğunlukla **service**) |
| **Entegrasyon testi** | **Gerçek PostgreSQL** | Repository + SQL + şema gerçekten çalışıyor mu? |

---

## 1) Birim testleri: `test/service/`

### Dosyalar

- `fake_product_repository.go` — `IProductRepository` arayüzünü **bellek içi slice** ile taklit eder.
- `product_service_test.go` — `go test` ile servisi çalıştırır.

### Veri akışı (birim)

```text
Test fonksiyonu
    → productService.Add / GetAllProducts ...
        → FakeProductRepository (bellekteki []domain.Product)
            → Gerçek SQL YOK
```

### `TestMain` ne işe yarar?

`product_service_test.go` içinde `TestMain`:

1. Başlangıçta iki ürünlü bir `[]domain.Product` oluşturur.
2. `NewFakeProductRepository` ile sahte depoyu üretir.
3. `service.NewProductService(fakeRepo)` ile gerçek servisi bağlar.
4. `m.Run()` tüm testleri çalıştırır.

Yani **servis gerçek**, **veri katmanı sahte**.

### Örnek senaryo: İndirim kuralı

`Test_WhenDiscountIsHigherThan70_ShouldNotAddProduct`:

1. `productService.Add` **%75 indirimle** çağrılır.
2. Servis `validateProductCreate` içinde hata döner.
3. `assert` ile hem **hata mesajı** hem de listedeki ürün sayısının **artmadığı** doğrulanır.

### Dikkat: Sahte depo eksikleri

`FakeProductRepository` içinde bazı metotlar **todo / stub** (ör. `GetById` her zaman boş dönebilir). Bu yüzden **tüm repository davranışı** burada test edilmez; sadece servisin sahte üzerinde test edilebilen kısımları güvenilirdir.

---

## 2) Entegrasyon testleri: `test/infrastructure/`

### Dosyalar

- `product_repository_test.go` — Gerçek `pgxpool` ve `ProductRepository`.
- `test_data_initialize.go` — Çok satırlı **INSERT** (örnek ürünler).
- `test_data_clear.go` — **`TRUNCATE products.products RESTART IDENTITY`** ile temizlik.

### Veri akışı (entegrasyon)

```text
TestMain
    → PostgreSQL’e bağlan (postgresql.Config: host, port, şifre…)
    → persistence.NewProductRepository(dbPool)

Her test (çoğunda):
    setup → INSERT örnek veriler
    → repository metotları çağrılır
    → assert ile beklenen satırlar / hatalar kontrol edilir
    → clear → TRUNCATE
```

### Neden setup / clear?

Testler birbirini etkilemesin diye:

- **Önce** tabloya bilinen veri yüklenir (`TestDataInitialize`).
- **Sonra** test çalışır.
- **En sonda** tablo boşaltılır (`TruncateTestData`).

Böylece `GetAllProducts` “her zaman 4 satır” gibi beklentiler **tutarlı** kalır.

### Örnek: `TestGetAllProducts`

1. `setup` → dört ürün INSERT edilir.
2. `GetAllProducts()` çağrılır.
3. Dönen dilimin uzunluğu ve içerik `assert.Equal` ile beklenen `[]domain.Product` ile karşılaştırılır.
4. `clear` → tablo sıfırlanır.

### Çalıştırmadan önce bilmen gerekenler

`product_repository_test.go` içindeki `TestMain` **sabit bir yapılandırma** kullanır (ör. port `6432`, şifre `postgres`). Senin makinede PostgreSQL **5432** ve farklı şifre ise testler **bağlanamaz**.

- Ya test içindeki `postgresql.Config` değerlerini kendi ortamına göre güncellersin,
- Ya da Docker ile eski `6432:5432` eşlemesini kullanırsın.

Bu, entegrasyon testlerinin “gerçek dünya” bağımlılığıdır.

---

## Karşılaştırma diyagramı

```text
        Birim test (test/service)
┌──────────────────────────────────┐
│  Test → ProductService           │
│           ↓                      │
│     FakeProductRepository        │
│     (bellek, slice)              │
└──────────────────────────────────┘

     Entegrasyon test (test/infrastructure)
┌──────────────────────────────────┐
│  Test → ProductRepository        │
│           ↓                      │
│     PostgreSQL (gerçek)          │
│     products.products tablosu    │
└──────────────────────────────────┘
```

---

## Hangi dosya neden test paketinde?

| Dosya | Amaç |
|--------|------|
| `product_service_test.go` | Servis davranışını **hızlı** ve **DB’siz** doğrula |
| `fake_product_repository.go` | Aynı arayüzü taklit et; SQL maliyeti yok |
| `product_repository_test.go` | SQL ve şemanın **gerçekten** doğru çalıştığını doğrula |
| `test_data_initialize.go` | Tekrarlanabilir **başlangıç verisi** |
| `test_data_clear.go` | Testler arası **izolasyon** |

---

## Özet

- **Service testleri:** Veri **bellekte** akar; odak **iş kuralları**.
- **Repository testleri:** Veri **PostgreSQL’de** akar; odak **SQL + tablo + tipler**.
- **setup/clear:** Entegrasyon testlerinde **temiz ve öngörülebilir** tablo durumu.

Bu serinin ilk belgesi: [01-giris-temel-kavramlar.md](01-giris-temel-kavramlar.md)
