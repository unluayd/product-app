# 04 — Mimari ve katmanlar (orta seviye)

Bu belge, parçaların **birbirine nasıl bağlandığını** ve **verinin genel yönünü** mimari gözlükle anlatır.

---

## Bağımlılık kuralı (içten dışa)

Sağlam bir düzen genelde şöyledir:

- **Dış katman** iç katmanı bilir; **iç katman** HTTP’den habersiz olur.

Bu projede kabaca:

```text
main
  → controller  →  service  →  persistence  →  PostgreSQL
                       ↓
                    domain (ortak veri şekli)
```

- **Controller** sadece **service arayüzünü** (`IProductService`) kullanır.
- **Service** sadece **repository arayüzünü** (`IProductRepository`) kullanır.
- **Repository** `domain.Product` ile çalışır ve SQL yazar.

Böylece “yarın veritabanını değiştirsem” veya “aynı servisi başka API ile sunsam” diye düşünmek kolaylaşır.

---

## Bağımlılık enjeksiyonu (bu projede nasıl?)

`main.go` içinde nesneler **elle** oluşturulup birbirine verilir:

1. `dbPool` oluşturulur.
2. `NewProductRepository(dbPool)` → repository.
3. `NewProductService(productRepository)` → service.
4. `NewProductController(productService)` → controller.
5. Controller rotaları Echo’ya kaydedilir.

Bu basit bir **constructor enjeksiyonu** örneğidir: üst katman, alt katmanın somut sınıfını `main`’de seçer.

---

## ASCII şema: İstek geldiğinde

```text
  İstemci (curl, Postman, uygulama)
           │
           ▼ HTTP
  ┌─────────────────────┐
  │  Echo + Controller │  ← URL, JSON, status code
  └──────────┬──────────┘
             │
             ▼
  ┌─────────────────────┐
  │      Service        │  ← Örn. indirim doğrulaması
  └──────────┬──────────┘
             │
             ▼
  ┌─────────────────────┐
  │   Repository        │  ← SQL
  └──────────┬──────────┘
             │
             ▼
  ┌─────────────────────┐
  │    PostgreSQL       │  ← products.products tablosu
  └─────────────────────┘
```

Cevap yolu **tersine** benzer: SQL sonucu → `domain.Product` → gerekiyorsa `ProductResponse` → JSON.

---

## DTO vs domain

- **domain.Product:** Uygulama içi “ürün” (id dahil).
- **ProductCreate / AddProductRequest:** “Ekleme” için gelen veri (id yok).
- **ProductResponse:** Dışarıya gösterilen JSON şekli (ör. `id` gösterilmeyebilir).

Bu ayrım, API sözleşmesini değiştirdiğinde domain’i bozmamayı kolaylaştırır.

---

## Ortak altyapı (`common`)

- **Yapılandırma:** Nereye, hangi kullanıcı ile bağlanılacak.
- **Bağlantı havuzu:** Her istekte yeni TCP bağlantısı açmak yerine havuzdan alınır; çok istekte performans ve stabilite için önemlidir.

---

## Neden arayüzler var?

`IProductRepository` ve `IProductService` **arayüz** (interface) tanımlar.

- **Testte:** Gerçek veritabanı olmadan `FakeProductRepository` ile servis test edilebilir.
- **Okunabilirlik:** “Bu katman ne bekliyor?” sorusunun cevabı arayüzde toplanır.

---

## Özet

- Mimari **katmanlı**; bağımlılıklar **içe doğru** akar.
- `main` tüm parçaları **birleştirir**.
- HTTP ↔ iş kuralı ↔ SQL ayrı dosya gruplarında durur.

**Sıradaki adım:** [05-veri-akisi-orneklerle.md](05-veri-akisi-orneklerle.md) — Somut örneklerle adım adım veri akışı.
