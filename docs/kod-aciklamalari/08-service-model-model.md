# `service/model/model.go` — satır satır açıklama

**Konum:** `service/model/model.go`  
**Rol:** **Yeni ürün ekleme** akışında servisin kullandığı giriş modeli; veritabanı `id` içermez.

---

## Jargon

| Terim | Anlamı |
|--------|--------|
| **DTO / giriş modeli** | Katmanlar arası taşınan veri şekli; burada özellikle “create” işlemi için. |
| **ProductCreate** | İsim, “oluşturma” niyetini kodlar; `domain.Product` ile karışmaması için ayrı tip. |

---

## Satır satır

| Satır | İçerik | Açıklama |
|-------|--------|----------|
| 1–2 | Yorum, `package model` | Paket `service/model`; import `product-app/service/model`. |
| 4–5 | `ProductCreate` yorumu ve `struct` | HTTP veya controller’dan servise gelen alanlar. |
| 6 | `Name string` | Ürün adı. |
| 7 | `Price float32` | Fiyat. |
| 8 | `Discount float32` | İndirim; `validateProductCreate` ile sınırlandırılır. |
| 9 | `Store string` | Mağaza. |

---

## `domain.Product` ile fark

| | `ProductCreate` | `domain.Product` |
|---|-----------------|------------------|
| Id | Yok | Var (DB seq) |
| Kullanım yeri | Servis `Add` girişi | Repository, genel iş kuralları |

Controller tarafında `AddProductRequest` JSON’dan gelir → `ToModel()` → `ProductCreate`.

---

## Özet

Saf veri yapısı; doğrulama `product_service.go` içindedir.

---

**Önceki:** [07-persistence-product_repository.md](07-persistence-product_repository.md) · **Sonraki:** [09-service-product_service.md](09-service-product_service.md)
