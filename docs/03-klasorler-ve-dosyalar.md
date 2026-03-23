# 03 — Klasörler ve dosyalar: Neden varlar?

Bu belge, projedeki **dosyaların amacını** “rehber” gibi listeler. Kod okumadan önce haritayı görmek işe yarar.

---

## Kök dizin

| Dosya | Neden var? |
|--------|------------|
| `main.go` | Programın **başlangıcı**. Echo’yu, veritabanını, repository → service → controller zincirini kurar ve sunucuyu başlatır. |
| `go.mod` / `go.sum` | Go modül adı ve **bağımlılık sürümleri** (Echo, pgx vb.). |

---

## `domain/`

| Dosya | Neden var? |
|--------|------------|
| `product.go` | **Ürün** kavramının saf tanımı: `Id`, `Name`, `Price`, `Discount`, `Store`. HTTP veya SQL bilmez; işin “çekirdek” veri şekli. |

**Neden ayrı?** Aynı yapı hem veritabanından okunur hem API’de kullanılır; tek yerde tanımlanırsa tutarlılık artar.

---

## `common/`

Ortak, birden fazla yerde kullanılan parçalar.

### `common/app/`

| Dosya | Neden var? |
|--------|------------|
| `configuration_manager.go` | PostgreSQL **host, port, kullanıcı, şifre, veritabanı adı** gibi ayarları toplar. Ortam değişkeni (`PGPASSWORD` vb.) veya varsayılan değerlerle doldurulur. |

### `common/postgresql/`

| Dosya | Neden var? |
|--------|------------|
| `config.go` | Bağlantı için alanları tutan **yapı** (`Config`). |
| `connection.go` | `Config`’ten **bağlantı dizesi** üretir, **pgx havuzu** (`pgxpool`) açar. Başarısız olursa uygulama burada durur (panic). |

**Neden var?** `main.go` içinde her şeyi yazmak yerine bağlantı mantığı tek dosyada toplanır.

---

## `persistence/`

“Veriyi **nasıl** saklıyoruz?” katmanı (çoğunlukla SQL).

| Dosya | Neden var? |
|--------|------------|
| `product_repository.go` | Ürünler için **SELECT / INSERT / UPDATE / DELETE**. Tablo adı projede **`products.products`** (şema + tablo). `IProductRepository` arayüzü testlerde taklit edilebilsin diye tanımlı. |
| `persistence/common/constants.go` | Örneğin “satır yok” hatası metni (`NOT_FOUND`) ile karşılaştırma için sabit. |

---

## `service/`

“**İş kuralları** ve use-case” katmanı.

| Dosya | Neden var? |
|--------|------------|
| `product_service.go` | Controller’ın çağırdığı metotlar: ekle, sil, getir, güncelle, listele. **İndirim > %70** kontrolü burada. Repository’yi kullanır; HTTP bilmez. |
| `service/model/model.go` | **Yeni ürün ekleme** giriş modeli (`ProductCreate`) — henüz veritabanı `id`’si yok. |

---

## `controller/`

“**HTTP** ile konuşan” katman.

| Dosya | Neden var? |
|--------|------------|
| `product_controller.go` | URL’ler, query parametreleri, JSON bağlama (`Bind`), HTTP durum kodları (404, 400, 201…). Servisi çağırır. |
| `controller/request/request.go` | Gelen JSON’un yapısı (`AddProductRequest`) ve `ProductCreate`’e çevirme. |
| `controller/response/response.go` | Dışarıya giden JSON şekli (`ProductResponse`, hata cevabı) ve `domain.Product` → cevap dönüşümü. |

---

## `test/`

Testlere özel kod; üretim `main` paketine karışmaz.

### `test/infrastructure/`

| Dosya | Neden var? |
|--------|------------|
| `product_repository_test.go` | **Gerçek PostgreSQL**’e karşı **entegrasyon testleri**. `TestMain` içinde bağlantı havuzu açılır. |
| `test_data_initialize.go` | Test öncesi tabloya **örnek INSERT** (AirFryer, Ütü, …). |
| `test_data_clear.go` | Test sonrası **`TRUNCATE`** ile tabloyu temizler. |

### `test/service/`

| Dosya | Neden var? |
|--------|------------|
| `fake_product_repository.go` | Bellekte çalışan **sahte repository**; SQL yok. `IProductRepository`’nin bir kısmı stub/todo. |
| `product_service_test.go` | **Servis birim testleri**; gerçek veritabanı yerine sahte depo kullanır. |

---

## Özet tablo (katman → klasör)

| Katman | Klasör |
|--------|--------|
| Giriş / kablolama | `main.go`, `common/` |
| Çekirdek model | `domain/` |
| Veritabanı erişimi | `persistence/` |
| İş kuralları | `service/` |
| HTTP API | `controller/` |
| Testler | `test/` |

**Sıradaki adım:** [04-mimari-ve-katmanlar.md](04-mimari-ve-katmanlar.md) — Bu parçalar birbirine nasıl bağlanıyor?
