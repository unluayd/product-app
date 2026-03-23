# product-app

PostgreSQL üzerinde ürün kayıtlarını yöneten, **Go** ve **Echo** ile yazılmış küçük bir **REST API** uygulamasıdır. Katmanlı mimari (controller → service → repository) ve `domain` modeli ile düzenlenmiştir.

---

## Özellikler

- Ürün listeleme, tek ürün getirme, ekleme, fiyat güncelleme, silme
- Mağazaya göre filtre: `GET /api/v1/products?store=...`
- İş kuralı: yeni ürün eklerken **indirim %70’i aşamaz**
- PostgreSQL bağlantı havuzu (pgx)
- Yapılandırma: **libpq uyumlu ortam değişkenleri** veya varsayılanlar

---

## Gereksinimler

- [Go](https://go.dev/dl/) 1.21 veya üzeri
- [PostgreSQL](https://www.postgresql.org/) (yerel veya uzak sunucu)

---

## Veritabanı kurulumu

Uygulama ürünleri **`products`** şemasındaki **`products`** tablosunda bekler (`products.products`).

Örnek oluşturma:

```sql
CREATE DATABASE productapp;

-- productapp veritabanına bağlandıktan sonra:
CREATE SCHEMA IF NOT EXISTS products;

CREATE TABLE IF NOT EXISTS products.products (
  id bigserial PRIMARY KEY,
  name varchar(255) NOT NULL,
  price double precision NOT NULL,
  discount double precision,
  store varchar(255) NOT NULL
);
```

---

## Yapılandırma (ortam değişkenleri)

| Değişken | Varsayılan | Açıklama |
|----------|------------|----------|
| `PGHOST` | `localhost` | Sunucu |
| `PGPORT` | `5432` | Port |
| `PGUSER` | `postgres` | Kullanıcı |
| `PGPASSWORD` | `123` | Şifre (üretimde mutlaka ortamdan verin) |
| `PGDATABASE` | `productapp` | Veritabanı adı |
| `PG_POOL_MAX_CONNS` | `10` | Havuz bağlantı üst sınırı |
| `PG_POOL_MAX_CONN_IDLE_TIME` | `30s` | Boşta kalma süresi |

---

## Çalıştırma

```bash
cd product-app
go run .
```

Sunucu varsayılan olarak **http://localhost:8080** adresinde dinler.

### Örnek istekler

```bash
# Tüm ürünler
curl -s http://localhost:8080/api/v1/products

# Mağaza filtresi
curl -s "http://localhost:8080/api/v1/products?store=ABC%20TECH"

# Yeni ürün
curl -s -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{"name":"Kalem","price":12.5,"discount":0,"store":"Kırtasiye"}'

# Tek ürün (id = 1)
curl -s http://localhost:8080/api/v1/products/1

# Fiyat güncelle
curl -s -X PUT "http://localhost:8080/api/v1/products/1?newPrice=15"

# Sil
curl -s -X DELETE http://localhost:8080/api/v1/products/1
```

---

## API özeti

| Yöntem | Yol | Açıklama |
|--------|-----|----------|
| `GET` | `/api/v1/products` | Tüm ürünler veya `?store=` ile filtre |
| `GET` | `/api/v1/products/:id` | Id ile tek ürün |
| `POST` | `/api/v1/products` | JSON gövde ile yeni ürün |
| `PUT` | `/api/v1/products/:id` | Query: `newPrice` |
| `DELETE` | `/api/v1/products/:id` | Id ile silme |

---

## Proje yapısı (kısa)

```text
main.go                 # Giriş noktası, kablolama
domain/                 # Ürün domain modeli
common/app/             # Yapılandırma
common/postgresql/      # Bağlantı havuzu
persistence/            # SQL / repository
service/                # İş kuralları
controller/             # HTTP handler, request/response DTO’ları
test/                   # Birim ve entegrasyon testleri
docs/                   # Türkçe ayrıntılı dokümantasyon
```

---

## Dokümantasyon

Mimari, veri akışı, dosya rehberi ve testler için adım adım anlatımlar:

**[docs/README.md](docs/README.md)**

**Kurulum ve çalıştırma (adım adım, tüm yapılacaklar):** **[docs/07-adim-adim-calisitirma-rehberi.md](docs/07-adim-adim-calisitirma-rehberi.md)**

Her `.go` dosyası için ayrıntılı satır/satır açıklamalar: **[docs/kod-aciklamalari/README.md](docs/kod-aciklamalari/README.md)**

---

## Testler

```bash
# Servis birim testleri (sahte repository; veritabanı gerekmez)
go test ./test/service/...

# Repository entegrasyon testleri (gerçek PostgreSQL gerekir;
# test içindeki host/port/şifreyi ortamınıza göre güncelleyin)
go test ./test/infrastructure/...
```

---

## Lisans

Bu depo için lisans bilgisi eklenmemişse, kullanım koşullarını proje sahibiyle netleştirin.
