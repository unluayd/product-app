# `controller/product_controller.go` — satır satır açıklama

**Konum:** `controller/product_controller.go`  
**Rol:** **Echo handler**’ları: URL, query, body → servis çağrısı → HTTP durum kodu + JSON.

---

## Jargon

| Terim | Anlamı |
|--------|--------|
| **Handler** | Her HTTP isteğinde framework’ün çağırdığı fonksiyon; imza `func(c echo.Context) error`. |
| **echo.Context** | İstek/yanıt özet arayüzü: parametre, query, bind, JSON yazma. |
| **HTTP status code** | 200 OK, 201 Created, 400 Bad Request, 404 Not Found, 422 Unprocessable Entity vb. |
| **Path parameter (`:id`)** | URL parçası; `c.Param("id")` string döner. |
| **Query parameter** | `?store=x` → `c.QueryParam("store")`. |
| **strconv** | String ↔ sayı dönüşümü. |

---

## 1–23: Paket, import, struct, kurucu

| Satır | Açıklama |
|-------|----------|
| 14–15 | `ProductController` içinde yalnızca `IProductService`; HTTP doğrudan repository görmez. |
| 18–22 | `NewProductController` — bağımlılık enjeksiyonu. |

---

## 25–31: `RegisterRoutes`

| Rota | Handler | Kısa iş |
|------|---------|---------|
| `GET .../products/:id` | `GetProductById` | Tek ürün |
| `GET .../products` | `GetAllProducts` | Liste / mağaza filtresi |
| `POST .../products` | `AddProduct` | JSON ekleme |
| `PUT .../products/:id` | `UpdatePrice` | Query `newPrice` |
| `DELETE .../products/:id` | `DeleteProductById` | Silme |

---

## 34–45: `GetProductById`

| Satır | Açıklama |
|-------|----------|
| 36 | `c.Param("id")` — string. |
| 37 | `strconv.Atoi` — int; **ikinci dönüş hata yok sayılıyor** (`_`) — geçersiz id’de 0 olabilir (teknik borç). |
| 39 | `int64(productId)` — servis imzası. |
| 40–43 | Hata → 404 + `ErrorResponse`. |
| 45 | Başarı → 200 + `ToResponse` (id yok). |

---

## 48–56: `GetAllProducts`

| Satır | Açıklama |
|-------|----------|
| 50 | `store` query. |
| 51–53 | Boşsa tüm ürünler. |
| 55–56 | Doluysa mağaza filtresi. |

---

## 59–75: `AddProduct`

| Satır | Açıklama |
|-------|----------|
| 61 | Boş `AddProductRequest`. |
| 62 | `c.Bind` — Content-Type JSON beklenir. |
| 63–66 | Bind hatası → 400. |
| 68 | `ToModel()` + `Add`. |
| 70–73 | Servis hatası (ör. indirim) → **422**. |
| 75 | Başarı → **201** + gövdesiz (`NoContent` ile Created kodu). |

---

## 78–96: `UpdatePrice`

| Satır | Açıklama |
|-------|----------|
| 80–81 | Path `id` (yine `_` ile hata yok sayımı). |
| 83 | `newPrice` query zorunlu. |
| 84–87 | Yoksa 400. |
| 89 | `ParseFloat(..., 32)` — `float64` üretir, sonra `float32`’e daraltılır. |
| 90–93 | Parse hatası → 400. |
| 95 | Servis çağrısı; **dönüş hatası kontrol edilmiyor** — repository hata verse bile 200 dönebilir (teknik borç). |
| 96 | 200 No Content. |

---

## 99–110: `DeleteProductById`

| Satır | Açıklama |
|-------|----------|
| 104 | Servis/repository hatası → 404 JSON. |
| 110 | Başarı → gövdesiz OK. |

---

## Özet

Controller **HTTP sözleşmesini** uygular: kodlar, parametreler, JSON. İş kurallarının çoğu serviste; bazı hata yolları (`Atoi` ignore, `UpdatePrice` err ignore) üretimde sıkılaştırılabilir.

---

**Önceki:** [11-controller-response-response.md](11-controller-response-response.md) · **Sonraki:** [13-test-infrastructure-test_data_initialize.md](13-test-infrastructure-test_data_initialize.md)
