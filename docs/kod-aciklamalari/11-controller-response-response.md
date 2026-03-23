# `controller/response/response.go` — satır satır açıklama

**Konum:** `controller/response/response.go`  
**Rol:** İstemciye giden **JSON** yapıları ve `domain.Product` → cevap dönüşümü.

---

## Jargon

| Terim | Anlamı |
|--------|--------|
| **Response DTO** | Dışarı açılan alan seti; iç `domain` alanlarından farklı olabilir (ör. `id` gizleme). |
| **ErrorResponse** | Tutarlı hata JSON şeması. |

---

## Satır satır

| Satır | İçerik | Açıklama |
|-------|--------|----------|
| 1–4 | Paket, import `domain` | |
| 6–8 | `ErrorResponse` | Tek alan: `errorDescription` — JSON’da aynı isim (`json` etiketi). |
| 11–17 | `ProductResponse` | `Id` yok; API dışarı sadece name, price, discount, store gösterir. |
| 19–27 | `ToResponse` | `domain.Product` → `ProductResponse`; alanlar seçilerek kopyalanır. |
| 29–35 | `ToResponseList` | Dilim üzerinde döngü; her öğe `ToResponse` ile dönüştürülür. |

---

## Parametre özeti

| Fonksiyon | Parametre | Dönüş | İşlev |
|-----------|-----------|-------|--------|
| `ToResponse` | `product domain.Product` | `ProductResponse` | Tek kayıt JSON modeli |
| `ToResponseList` | `products []domain.Product` | `[]ProductResponse` | Liste uçları için |

---

## Özet

Hata ve başarı cevaplarının **şekli** burada tanımlı; controller sadece `c.JSON` ile bunları yollar.

---

**Önceki:** [10-controller-request-request.md](10-controller-request-request.md) · **Sonraki:** [12-controller-product_controller.md](12-controller-product_controller.md)
