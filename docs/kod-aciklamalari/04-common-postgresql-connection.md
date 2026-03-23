# `common/postgresql/connection.go` — satır satır açıklama

**Konum:** `common/postgresql/connection.go`  
**Rol:** `Config` değerlerinden **libpq tarzı bağlantı dizesi** üretmek ve **pgxpool** ile havuz açmak.

---

## Jargon

| Terim | Anlamı |
|--------|--------|
| **Bağlantı dizesi (connection string / DSN)** | `host=... port=...` biçiminde anahtar=değer çiftleri; pgx bunu parse eder. |
| **pgxpool** | `github.com/jackc/pgx/v4/pgxpool` — birden çok goroutine’in paylaştığı bağlantı **havuzu**. |
| **sslmode=disable** | TLS şifrelemesi kapalı; yerel geliştirmede sık; üretimde `verify-full` gibi modlar düşünülür. |
| **statement_cache_mode=describe** | pgx ifade önbelleği davranışı; sunucu ile uyum için açıklanmış mod. |
| **panic** | Kurtarılamayan durumda Go’nun çalışmayı aniden durdurması; burada parse veya bağlantı hatasında tetiklenir. |

---

## Satır satır

### 1–9: Paket ve import

| Import | Kullanım yeri |
|--------|----------------|
| `context` | `ConnectConfig` ilk parametresi — iptal/zaman aşımı için. |
| `fmt` | `fmt.Sprintf` ile dize biçimleme. |
| `pgxpool` | Havuz oluşturma ve `Pool` tipi. |
| `log` (labstack/gommon) | Bağlantı hatasında log satırı. |

### 11–12: `GetConnectionPool` imzası

| Parametre | Tip | Görevi |
|-----------|-----|--------|
| İlk parametre (`context`) | `context.Context` | Parametre adı `context` seçilmiş; gövdede `pgxpool.ConnectConfig(context, connConfig)` çağrısı **bu parametreyi** kullanır (`main`’den gelen `ctx`). İsim, `import "context"` paketiyle aynı olsa da burada parametre iç kapsamda önceliklidir; `context.Background()` bu fonksiyon içinde çağrılmaz. |
| `config` | `Config` | Host, port, kullanıcı, şifre, veritabanı, havuz ayarları. |

**Dönüş:** `*pgxpool.Pool` — çoklu sorgu için paylaşımlı kaynak.

### 13–21: `connString`

- **`sslmode=disable`:** Şifreli kanal kullanılmaz; güvenlik riski üretimde değerlendirilmeli.
- **`pool_max_conns` / `pool_max_conn_idle_time`:** Havuz parametreleri; `config` alanlarından gelir.

### 23–26: `ParseConfig`

- Dizeyi yapılandırılmış `*pgxpool.Config`’e çevirir.
- Hata varsa **`panic`:** Çağıran hatayı işlemez; program sonlanır.

### 28–32: `ConnectConfig` ve hata

- Gerçek TCP + el sıkışma burada yapılır.
- Hata: log + `panic`.

### 34: `return conn`

- Başarılı havuz döner; çağıran `defer pool.Close()` yapmıyor — süreç ömrü boyunca açık kalır (küçük servis için kabul edilebilir).

---

## Özet

Bu fonksiyon **tek giriş noktası**: uygulama ve testler aynı mantıkla havuz alır. Başarısızlık durumunda agresif (`panic`) davranır.

---

**Önceki:** [03-common-postgresql-config.md](03-common-postgresql-config.md) · **Sonraki:** [05-domain-product.md](05-domain-product.md)
