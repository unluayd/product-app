# `controller/request/request.go` — satır satır açıklama

**Konum:** `controller/request/request.go`  
**Rol:** HTTP **JSON gövdesinin** Go struct karşılığı ve servis modeline dönüşüm.

---

## Jargon

| Terim | Anlamı |
|--------|--------|
| **struct tag `json:"name"`** | Echo/`encoding/json` alan adını JSON anahtarı ile eşler; büyük/küçük harf ayrımı önemli. |
| **Binding** | Ham HTTP gövdesinin struct’a doldurulması; `c.Bind` controller’da çağrılır. |
| **Adapter** | `ToModel()` bir katman formatını diğerine çevirir. |

---

## Satır satır

| Satır | İçerik | Açıklama |
|-------|--------|----------|
| 1–2 | Yorum, `package request` | HTTP istek DTO paketi. |
| 4 | `import model` | `ProductCreate` hedef tip. |
| 6–7 | `AddProductRequest` | POST `/api/v1/products` gövdesi. |
| 8–11 | Alanlar + `json` etiketleri | İstemci `{"name":...}` gönderir; Go alanları eşlenir. |
| 14–15 | `ToModel()` metodu | Alıcı: değer alan `AddProductRequest` (`addProductRequest`). |
| 16–21 | `return model.ProductCreate{...}` | Alanlar bire bir kopyalanır; tip değişir. |

---

## Neden `AddProductRequest` ≠ `model.ProductCreate`?

- İleride API’de farklı JSON isimleri (ör. `productName`) kullanılırsa sadece bu struct/tag değişir.
- Servis katmanı HTTP’den habersiz kalır.

---

## Özet

İki görev: **JSON şekli** (`AddProductRequest`) ve **servis şekline köprü** (`ToModel`).

---

**Önceki:** [09-service-product_service.md](09-service-product_service.md) · **Sonraki:** [11-controller-response-response.md](11-controller-response-response.md)
