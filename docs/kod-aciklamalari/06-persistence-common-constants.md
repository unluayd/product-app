# `persistence/common/constants.go` — satır satır açıklama

**Konum:** `persistence/common/constants.go`  
**Rol:** Veritabanı sürücüsünün “satır yok” hatası metnini sabit olarak tutmak; `GetById` içinde karşılaştırma için.

---

## Jargon

| Terim | Anlamı |
|--------|--------|
| **Sentinel / sabit metin** | Hata türü yerine `Error()` string’i ile kıyaslama; kırılgan ama basit bir yöntem. |
| **pgx.Rows / pgx.ErrNoRows** | Modern kod genelde `errors.Is(err, pgx.ErrNoRows)` kullanır; bu projede string karşılaştırması tercih edilmiş. |

---

## Satır satır

| Satır | İçerik | Açıklama |
|-------|--------|----------|
| 1 | `package common` | Alt paket `persistence/common`; import `product-app/persistence/common`. |
| 3–4 | Yorum + `var NOT_FOUND` | Değer: `"no rows in result set"` — PostgreSQL/pgx bazı durumlarda bu İngilizce mesajı döndürür. |
| 4 | `var NOT_FOUND = "..."` | Paket düzeyi değişken; tüm `persistence` kodundan erişilebilir. |

---

## Neden gerekli?

`product_repository.go` içinde `GetById`, `QueryRow` + `Scan` sonrası hatayı incelerken **kayıt bulunamadı** ile **diğer hataları** ayırt etmeye çalışır.

---

## Özet

Tek satırlık bir **sabit**; davranışı anlamak için [07-persistence-product_repository.md](07-persistence-product_repository.md) içindeki `GetById` bölümüyle birlikte okunmalıdır.

---

**Önceki:** [05-domain-product.md](05-domain-product.md) · **Sonraki:** [07-persistence-product_repository.md](07-persistence-product_repository.md)
