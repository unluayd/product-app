# `service/product_service.go` — satır satır açıklama

**Konum:** `service/product_service.go`  
**Rol:** Ürün **iş kuralları** ve repository’ye **delegasyon**; HTTP’den bağımsız.

---

## Jargon

| Terim | Anlamı |
|--------|--------|
| **Service layer** | Use-case ve kuralların toplandığı katman. |
| **Delegasyon** | Metot doğrudan repository aynı isimli metodu çağırır; tekrar kullanım ve tek giriş noktası. |
| **Validation (doğrulama)** | Giriş verisinin kabul edilebilirliği; burada indirim üst sınırı. |

---

## 1–9: Paket ve import

- `errors`: `errors.New` ile basit hata değerleri.
- `domain`, `persistence`, `service/model`: Servis bu üç paketle konuşur.

---

## 11–19: `IProductService`

Controller’ın gördüğü sözleşme; `Add` `model.ProductCreate` alır, diğerleri `int64` / `float32` / dilim döner.

---

## 21–30: `ProductService` ve `NewProductService`

| Alan | `productRepository persistence.IProductRepository` — somut `ProductRepository` veya testte `FakeProductRepository` bağlanabilir. |
|------|-------------------------------------------------------------------------------------------------------------------------------------|
| 27–30 | Kurucu alanı atar; arayüz tipinde döner. |

---

## 33–44: `Add`

1. `validateProductCreate` — başarısızsa hemen `return validateErr`.
2. `domain.Product{...}` — `Id` atanmıyor (INSERT sırasında seq).
3. `AddProduct` repository’de.

**İşlev:** Tek kapıdan ekleme; indirim kuralı burada zorlanır.

---

## 47–69: Passthrough metotlar

| Metot | İşlev |
|--------|--------|
| `DeleteById` | Doğrudan repository. |
| `GetById` | Doğrudan repository. |
| `UpdatePrice` | Doğrudan repository (fiyat doğrulaması yok). |
| `GetAllProducts` | Doğrudan repository. |
| `GetAllProductsByStore` | Doğrudan repository. |

**Neden boş?** Bu projede ek iş kuralı tanımlanmamış; ileride yetkilendirme, önbellek vb. eklenebilir.

---

## 72–77: `validateProductCreate`

| Parametre | `productCreate model.ProductCreate` |
|-----------|---------------------------------------|
| Mantık | `Discount > 70.0` → hata metni İngilizce sabit. |
| Dönüş | `nil` = geçerli. |

**Jargon — magic number:** `70.0` iş kuralı sabiti; konfigürasyona çekilebilir.

---

## Özet

Servis, **Add** dışında ince bir sarmalayıcıdır; asıl kural şu an **indirim sınırı**dır.

---

**Önceki:** [08-service-model-model.md](08-service-model-model.md) · **Sonraki:** [10-controller-request-request.md](10-controller-request-request.md)
