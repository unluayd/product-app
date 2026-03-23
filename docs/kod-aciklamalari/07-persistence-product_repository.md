# `persistence/product_repository.go` — satır satır açıklama

**Konum:** `persistence/product_repository.go`  
**Rol:** Ürün kayıtları için **SQL** çalıştırmak; `products.products` tablosu.

---

## Jargon

| Terim | Anlamı |
|--------|--------|
| **Repository (depo)** | Veri erişimini soyutlayan katman; iş kuralları SQL bilmez. |
| **interface (arayüz)** | Metot imzaları listesi; farklı implementasyonlar (gerçek DB, sahte test) aynı sözleşmeyi sağlar. |
| **Parametreli sorgu ($1, $2)** | **SQL injection** riskini azaltır; değerler ayrı iletilir. |
| **pgx.Rows** | Çok satırlı sonuç üzerinde yineleme. |
| **QueryRow** | Tek satır beklenen sorgular için. |
| **Exec** | INSERT/UPDATE/DELETE; dönüşte etkilenen satır bilgisi. |

**Şema notu:** `products.products` = şema adı `products`, tablo adı `products`.

---

## 1–13: Paket ve import

- `context`: Her sorguda `context.Background()` kullanılıyor (istek bazlı ctx taşınmıyor — iyileştirme alanı).
- `errors`, `fmt`: Hata üretimi ve biçimleme.
- `pgx`, `pgxpool`: Satır tarama ve havuz.
- `domain`, `persistence/common`: Model ve `NOT_FOUND`.

---

## 15–23: `IProductRepository`

Her metotun görevi:

| Metot | Beklenen işlev |
|--------|----------------|
| `GetAllProducts` | Tüm satırlar → `[]domain.Product` |
| `GetAllProductsByStore` | `store = $1` filtresi |
| `AddProduct` | INSERT; `Id` genelde DB seq ile üretilir |
| `GetById` | Tek satır veya hata |
| `DeleteById` | Silme |
| `UpdatePrice` | Fiyat güncelleme |

---

## 25–35: `ProductRepository` ve kurucu

| Satır | Açıklama |
|-------|----------|
| 26–27 | `dbPool *pgxpool.Pool` — paylaşımlı bağlantı havuzu. |
| 31–34 | `NewProductRepository` — arayüz tipinde (`IProductRepository`) döner; çağıran somut tipi bilmez. |

---

## 37–47: `GetAllProducts`

| Satır | Açıklama |
|-------|----------|
| 39 | `context.Background()` — üst katmandan ctx gelmiyor. |
| 40 | `Query` — çok satırlı SELECT. |
| 42–45 | Hata: log + **boş dilim** (panic yok; API boş liste görebilir). |
| 46 | `extractProductsFromRows` — ortak tarama. |

---

## 49–61: `GetAllProductsByStore`

| Parametre | `storeName string` — mağaza adı tam eşleşme (`=`). |
|-----------|-----------------------------------------------------|
| 53 | `$1` — tek parametre bağlama. |
| 57–59 | Aynı hata stratejisi: log + boş dilim. |

---

## 64–77: `AddProduct`

| Parametre | `product domain.Product` — `Id` genelde 0; sütunlar name, price, discount, store. |
|-----------|----------------------------------------------------------------------------------|
| 68 | INSERT dört alan. |
| 70 | `Exec` — sonuç `CommandTag`. |
| 72–74 | Hata: log + return err. |
| 76 | `log.Info(fmt.Printf(...))` — `Printf` zaten yazı üretir; `Info`’ya yanlış kullanım olabilir (teknik borç). |

---

## 80–99: `extractProductsFromRows`

| Satır | Açıklama |
|-------|----------|
| 81 | Boş dilim başlangıcı. |
| 82–87 | Sütun değişkenleri; SELECT * sırası id, name, price, discount, store ile uyumlu olmalı. |
| 89 | `Next()` — sonraki satır. |
| 90 | `Scan` — sıra tip uyumuna bağlı. |
| 91–97 | `domain.Product` oluşturup `append`. |
| 99 | Dönüş. |

**Dikkat:** `Scan` hatası kontrol edilmiyor; DB şeması değişirse sessiz bozulma riski.

---

## 102–131: `GetById`

| Parametre | `productId int64` |
|-----------|-------------------|
| 106 | `WHERE id = $1` |
| 108 | `QueryRow` — tek satır. |
| 116 | `Scan` hatası: satır yoksa pgx hata döner. |
| 118–119 | `scanErr.Error() == common.NOT_FOUND` — string ile “bulunamadı” ayırtı. |
| 121–122 | Diğer hatalar genel mesaj. |
| 125–131 | Başarılı `domain.Product`. |

---

## 134–151: `DeleteById`

1. Önce `GetById` — yoksa `"Product not found"`.
2. `DELETE FROM products.products WHERE id = $1`
3. Exec hatası → sarmalanmış hata.
4. Başarı → log.

---

## 154–166: `UpdatePrice`

| Parametreler | `productId int64`, `newPrice float32` |
|--------------|----------------------------------------|
| 158 | `SET price = $1 WHERE id = $2` — parametre sırası önemli: önce fiyat, sonra id. |
| 160 | `Exec(ctx, updateSql, newPrice, productId)` |
| 162–163 | SQL hatası. |
| 165 | Log. |

**Not:** Var olmayan id için satır etkilenmeyebilir; kod yine `nil` dönebilir (iş kuralı “0 satır güncellendi” kontrolü yok).

---

## Özet

Bu dosya **tüm ürün SQL’ini** toplar. Hata stratejisi metotlara göre değişir (liste metotları boş döner, `GetById` hata döner). İleride `context.Context` parametre olarak üstten geçirilebilir.

---

**Önceki:** [06-persistence-common-constants.md](06-persistence-common-constants.md) · **Sonraki:** [08-service-model-model.md](08-service-model-model.md)
