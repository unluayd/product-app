# `domain/product.go` — satır satır açıklama

**Konum:** `domain/product.go`  
**Rol:** Uygulamanın “ürün” kavramının **saf** tanımı; HTTP veya SQL bilmez.

---

## Jargon

| Terim | Anlamı |
|--------|--------|
| **Domain model** | İş probleminin çekirdek veri yapısı; API JSON alan adlarından bağımsız tutulabilir. |
| **struct** | Go’da alanları gruplayan bileşik tip. |
| **int64 / string / float32** | Tam sayı (64 bit), metin, kayan nokta; PostgreSQL tipleriyle uyum için `float32` kullanımı yaygındır (kesinlik sınırlıdır). |

---

## Satır satır

| Satır | İçerik | Açıklama |
|-------|--------|----------|
| 1 | Üst yorum | Paketin amacını özetler. |
| 2 | `package domain` | Paket adı; import yolu `product-app/domain` ile eşleşir. |
| 4–5 | `type Product struct` | Ürün varlığının tanımı başlar. |
| 6 | `Id int64` | Veritabanında `bigserial` ile uyumlu benzersiz kimlik. Yeni eklemede bazen 0 veya atanmamış kalır, INSERT sonrası seq üretir. |
| 7 | `Name string` | Ürün adı; boş string geçerli Go değeri, iş kuralı başka katmanda olabilir. |
| 8 | `Price float32` | Fiyat; SQL’de `double precision` olsa bile Go tarafında `float32` okununca daraltma olabilir. |
| 9 | `Discount float32` | İndirim; serviste “%70’ten fazla olamaz” kuralı bu alanla ilişkilidir. |
| 10 | `Store string` | Mağaza adı; filtreleme sorgularında kullanılır. |

---

## Neden ayrı paket?

- **Controller** ve **repository** aynı `domain.Product` tipini paylaşır; tek tanım tutarlılık sağlar.
- İleride API’de alan adları değişse bile domain aynı kalabilir; dönüşüm DTO katmanında yapılır.

---

## Özet

Bu dosya yalnızca **veri şekli** içerir; davranış (fonksiyon) yoktur. Tüm iş akışı diğer paketlerde bu şekli doldurup okuyarak ilerler.

---

**Önceki:** [04-common-postgresql-connection.md](04-common-postgresql-connection.md) · **Sonraki:** [06-persistence-common-constants.md](06-persistence-common-constants.md)
