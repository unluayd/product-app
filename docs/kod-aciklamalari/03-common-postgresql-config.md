# `common/postgresql/config.go` — satır satır açıklama

**Konum:** `common/postgresql/config.go`  
**Rol:** PostgreSQL bağlantı bilgisini tek bir **struct** içinde taşımak; `connection.go` bu yapıyı okuyup bağlantı dizesi üretir.

---

## Jargon

| Terim | Anlamı |
|--------|--------|
| **Struct (yapı)** | İlişkili alanları gruplayan tip; burada bağlantı parametreleri gruplanmış. |
| **DTO benzeri** | Bu struct dış API değil; iç yapılandırma taşıyıcısıdır. |

---

## Satır satır

| Satır | İçerik | Açıklama |
|-------|--------|----------|
| 1 | `package postgresql` | Paket adı; `main` ve testler `product-app/common/postgresql` ile import eder. |
| 3 | Yorum | `GetConnectionPool` ile ilişki. |
| 4 | `type Config struct` | Bağlantı parametreleri tipi. |
| 5 | `Host string` | Örn. `localhost` veya konteyner adı. |
| 6 | `Port string` | `"5432"` gibi; ağ portu metin olarak birleştirilir. |
| 7 | `UserName string` | PostgreSQL rol adı. |
| 8 | `Password string` | Şifre; loglara yazılmamalı. |
| 9 | `DbName string` | `CREATE DATABASE` ile oluşturulan veritabanı adı. |
| 10 | `MaxConnections string` | Havuzdaki eşzamanlı bağlantı üst sınırı (pgx parametresi). |
| 11 | `MaxConnectionIdleTime string` | Süre ifadesi; örn. `30s`, `1m` — pgx parse eder. |

---

## Neden ayrı dosya?

- `connection.go` sadece “nasıl bağlanır” mantığını içersin diye veri şekli ayrılmıştır.
- Testler doğrudan `postgresql.Config{...}` ile struct **literal** doldurabilir (`product_repository_test.go`).

---

## Özet

Bu dosyada **davranış yok**, sadece alanlar var. Tüm alanlar `GetConnectionPool` içinde `fmt.Sprintf` ile bağlantı dizesine gömülür.

---

**Önceki:** [02-common-app-configuration_manager.md](02-common-app-configuration_manager.md) · **Sonraki:** [04-common-postgresql-connection.md](04-common-postgresql-connection.md)
