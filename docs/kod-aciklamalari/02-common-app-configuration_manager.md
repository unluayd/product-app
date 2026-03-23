# `common/app/configuration_manager.go` — satır satır açıklama

**Konum:** `common/app/configuration_manager.go`  
**Rol:** PostgreSQL bağlantı parametrelerini ortam değişkenlerinden veya varsayılanlardan toplamak.

---

## Jargon

| Terim | Anlamı |
|--------|--------|
| **Ortam değişkeni (environment variable)** | İşletim sistemi veya süreç için `export PGPASSWORD=...` gibi atanan anahtar-değer çifti; şifreyi koda gömmemek için kullanılır. |
| **libpq** | PostgreSQL’in C istemci kütüphanesi; `PGHOST`, `PGUSER` gibi isimlendirme standardı yaygın kabul görür. |
| **Pointer dönüş (`*ConfigurationManager`)** | Yapı büyük olmasa da heap’te tek örneği paylaşmak ve nil ile “yok” anlamı genişletmek için kullanılabilir; burada alışkanlık/API tutarlılığı için. |

---

## Satır satır

### Paket ve import (1–7)

| Satır | Açıklama |
|-------|----------|
| 1–2 | Paket açıklaması ve `package app`. |
| 4–7 | `os.Getenv` için `os`; `postgresql.Config` tipi için proje içi import. |

### `ConfigurationManager` (9–12)

| Satır | Açıklama |
|-------|----------|
| 10–11 | Tek alan: `PostgreSqlConfig`. İleride başka ayarlar (log, feature flag) eklenebilir. |

### `NewConfigurationManager` (14–19)

- **Görev:** `getPostgreSqlConfig()` sonucunu yapıya sarar.
- **Parametre yok:** Tüm bilgi ortamdan/varsayılandan gelir.
- **Dönüş:** `*ConfigurationManager` — çağıran `main` içinde `.PostgreSqlConfig` ile havuza verir.

### `envOr` (22–27)

| Parametre | Anlamı |
|-----------|--------|
| `key` | Okunacak ortam değişkeni adı (ör. `PGHOST`). |
| `defaultValue` | Değişken boş veya tanımlı değilse kullanılacak metin. |

**Mantık:** `os.Getenv(key)` boş string değilse onu döndür; aksi halde varsayılan.  
**Not:** Ortam değişkeni **bilerek boş** atanamaz (boş görünürse varsayılan seçilir); bu tasarım tercihidir.

### `getPostgreSqlConfig` (30–41)

| Alan | Ortam anahtarı | Varsayılan | İşlev |
|------|----------------|------------|--------|
| Host | `PGHOST` | `localhost` | Sunucu adresi. |
| Port | `PGPORT` | `5432` | TCP portu. |
| UserName | `PGUSER` | `postgres` | DB kullanıcısı. |
| Password | `PGPASSWORD` | `123` | Kimlik doğrulama (üretimde ortamdan verilmeli). |
| DbName | `PGDATABASE` | `productapp` | Bağlanılacak veritabanı. |
| MaxConnections | `PG_POOL_MAX_CONNS` | `10` | Havuz üst sınırı (pgx dizesinde `pool_max_conns`). |
| MaxConnectionIdleTime | `PG_POOL_MAX_CONN_IDLE_TIME` | `30s` | Boş bağlantıların ömrü. |

**Neden string?** `pgxpool` bağlantı dizesi metin üzerinden parse edilir; sayılar metin olarak da kabul edilir.

---

## Özet

Bu dosya **tek sorumluluk**: yapılandırmayı toplamak. Bağlantı açma `common/postgresql/connection.go` içindedir.

---

**Önceki:** [01-main.md](01-main.md) · **Sonraki:** [03-common-postgresql-config.md](03-common-postgresql-config.md)
