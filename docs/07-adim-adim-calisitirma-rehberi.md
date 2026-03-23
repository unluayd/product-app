# Adım adım çalıştırma rehberi

Bu belge, **product-app** projesini sıfırdan veya yeni bir makinede ayağa kaldırmak için yapman gereken her adımı sırayla listeler. Varsayılan olarak **yerel PostgreSQL** (`localhost:5432`) ve kodda tanımlı **varsayılan kullanıcı/şifre** anlatılır; kendi ortamına göre uyarlaman gereken yerler açıkça işaretlenir.

---

## 0. Özet kontrol listesi

Aşağıdakiler hazır olmalı:

- [ ] Go **1.21+** kurulu
- [ ] PostgreSQL çalışıyor ve bağlantı bilgilerin belli
- [ ] `productapp` veritabanı ve `products.products` tablosu oluşturuldu
- [ ] Uygulamanın kullanacağı **şifre** PostgreSQL kullanıcısıyla eşleşiyor (veya `PGPASSWORD` ayarlandı)
- [ ] Proje klasörüne geçilip `go run .` ile sunucu başlatıldı

---

## Adım 1: Go kurulumunu doğrula

Terminalde:

```bash
go version
```

**Beklenen:** `go version go1.21` veya daha yeni bir sürüm.

**Yoksa:** [https://go.dev/dl/](https://go.dev/dl/) adresinden işletim sistemine uygun paketi kur.

---

## Adım 2: PostgreSQL’in çalıştığını doğrula

PostgreSQL servisinin ayakta olduğundan emin ol (Linux örnekleri):

```bash
# systemd kullanan dağıtımlar için örnek
sudo systemctl status postgresql
```

**Windows:** Hizmetler listesinden PostgreSQL servisinin “Çalışıyor” olduğunu kontrol et.

**macOS (Homebrew):** `brew services list` ile `postgresql` satırına bak.

Ardından istemci ile bağlanmayı dene (kullanıcı adını kendi kurulumuna göre değiştir):

```bash
psql -U postgres -h localhost -p 5432 -d postgres -c "SELECT version();"
```

- Bağlanamazsan: sunucu kapalı, yanlış port veya `pg_hba.conf` / güvenlik duvarı sorunu olabilir.
- `peer authentication` hatası alırsan: `-U postgres` yerine işletim sistemi kullanıcısı veya `sudo -u postgres psql` kullan.

---

## Adım 3: Veritabanı kullanıcısı ve şifre

Uygulama varsayılan olarak şu bilgilerle bağlanmayı dener (kod: `common/app/configuration_manager.go`):

| Ayar | Varsayılan |
|------|------------|
| Kullanıcı | `postgres` |
| Şifre | `123` |
| Host | `localhost` |
| Port | `5432` |
| Veritabanı adı | `productapp` |

**Yapman gereken:** PostgreSQL’de bu kullanıcı için şifren gerçekten **`123`** mü?

- **Evetse:** Bu adımı atlayabilirsin.
- **Hayırsa:** İki seçenekten birini kullan:
  1. PostgreSQL’de `postgres` kullanıcısının şifresini `123` yap (sadece geliştirme için önerilir), **veya**
  2. Şifreyi ortam değişkeni ile ver (önerilen):

```bash
export PGPASSWORD='senin_gercek_sifren'
```

İstersen kullanıcı ve veritabanı adını da eşleştir:

```bash
export PGUSER=postgres
export PGHOST=localhost
export PGPORT=5432
export PGDATABASE=productapp
```

Bu değişkenler shell oturumunda kalır; kalıcı yapmak için `~/.bashrc` veya benzeri dosyaya ekleyebilirsin.

---

## Adım 4: `productapp` veritabanını oluştur

`psql` ile yönetici veritabanına bağlan (örnek):

```bash
psql -U postgres -h localhost -p 5432 -d postgres
```

SQL:

```sql
CREATE DATABASE productapp;
```

**Not:** `productapp` zaten varsa hata alırsın; bu durumda bu adımı atla veya farklı isim kullanıp `PGDATABASE` ile bildir.

Çıkmak için: `\q`

---

## Adım 5: Şema ve tabloyu oluştur

Uygulama ürünleri **`products`** şemasındaki **`products`** tablosunda arar (`products.products`). Sadece `public.products` oluşturmak **yeterli değildir**.

`productapp` veritabanına bağlan:

```bash
psql -U postgres -h localhost -p 5432 -d productapp
```

Aşağıdaki SQL’i çalıştır:

```sql
CREATE SCHEMA IF NOT EXISTS products;

CREATE TABLE IF NOT EXISTS products.products (
  id bigserial PRIMARY KEY,
  name varchar(255) NOT NULL,
  price double precision NOT NULL,
  discount double precision,
  store varchar(255) NOT NULL
);
```

Doğrulama:

```sql
\dt products.*
```

`products.products` listelenmeli.

---

## Adım 6: Proje bağımlılıklarını indir (ilk seferde)

Proje köküne git (depoyu klonladığın veya indirdiğin dizin):

```bash
cd /yol/product-app
```

İsteğe bağlı ama ilk çalıştırmada önerilir:

```bash
go mod download
```

İnternet erişimi gerekir; modüller `go.sum` ile sabitlenir.

---

## Adım 7: Uygulamayı başlat

Aynı dizinde:

```bash
go run .
```

**Başarılı başlangıç:** Terminalde Echo’nun `localhost:8080` üzerinde dinlediğine dair çıktı görürsün; süreç **sonlanmaz** (sunucu çalışmaya devam eder).

**Hata örnekleri:**

| Mesaj (özet) | Olası neden | Ne yapmalı |
|--------------|-------------|------------|
| `password authentication failed` | Şifre yanlış | `PGPASSWORD` veya PostgreSQL şifresini düzelt |
| `connection refused` | PostgreSQL kapalı veya yanlış port | Servisi başlat; `PGPORT` kontrol et |
| `database "productapp" does not exist` | Adım 4 atlanmış | `CREATE DATABASE productapp` |
| `relation "products.products" does not exist` | Tablo/şema yok | Adım 5’i uygula |

---

## Adım 8: Çalıştığını doğrula (ikinci terminal)

Sunucu çalışırken yeni bir terminal aç:

```bash
curl -s http://localhost:8080/api/v1/products
```

**Beklenen:** `[]` veya mevcut ürünlerin JSON listesi (tablo boşsa boş dizi normaldir).

Örnek ürün ekleme:

```bash
curl -s -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{"name":"Kalem","price":12.5,"discount":0,"store":"Kırtasiye"}'
```

Başarılıysa genelde **201** ve boş gövde döner. Ardından tekrar `GET` ile listenin güncellendiğini kontrol edebilirsin.

---

## Adım 9: Sunucuyu durdurma

Uygulamanın çalıştığı terminalde **Ctrl+C** ile süreci sonlandır.

---

## İsteğe bağlı: Testleri çalıştırma

### Birim testleri (veritabanı gerekmez)

```bash
cd /yol/product-app
go test ./test/service/...
```

### Entegrasyon testleri (gerçek PostgreSQL)

`test/infrastructure/product_repository_test.go` içindeki `TestMain` bloğunda **host, port, şifre** sabit tanımlıdır (örnek: port `6432`, şifre `postgres`). Kendi PostgreSQL’in **5432** ve şifren farklıysa bu dosyadaki `postgresql.Config` değerlerini düzenlemen gerekir.

```bash
go test ./test/infrastructure/...
```

---

## Hızlı referans: ortam değişkenleri

| Değişken | Varsayılan (kod) |
|----------|------------------|
| `PGHOST` | `localhost` |
| `PGPORT` | `5432` |
| `PGUSER` | `postgres` |
| `PGPASSWORD` | `123` |
| `PGDATABASE` | `productapp` |

---

## İlgili belgeler

- Proje özeti ve API: [../README.md](../README.md)
- Mimari ve veri akışı: [docs/README.md](README.md) içindeki diğer dosyalar
- Kod satır açıklamaları: [kod-aciklamalari/README.md](kod-aciklamalari/README.md)
