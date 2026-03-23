# 02 — Bu proje ne yapıyor?

Bir önceki belgede genel kavramları gördük. Şimdi **bu repoda** somut olarak ne var?

---

## İşlev özeti

**product-app**, ürün kayıtlarını **PostgreSQL**’de saklayan ve dışarıya **REST API** ile açan küçük bir **Go** uygulamasıdır.

Yapabildikleri (özet):

| İşlem | HTTP | Kısa açıklama |
|--------|------|----------------|
| Tüm ürünler | `GET /api/v1/products` | İsteğe bağlı `?store=MağazaAdı` ile filtre |
| Tek ürün | `GET /api/v1/products/:id` | URL’deki `id` |
| Yeni ürün | `POST /api/v1/products` | Gövdede JSON |
| Fiyat güncelle | `PUT /api/v1/products/:id?newPrice=...` | Sorgu parametresi |
| Sil | `DELETE /api/v1/products/:id` | |

**İş kuralı örneği:** Yeni ürün eklerken **indirim %70’ten büyük olamaz** (aksi halde servis hata döner).

---

## Kullanılan teknolojiler (kısa)

- **Go:** Programlama dili.
- **Echo:** HTTP sunucusu ve yönlendirme (route) kütüphanesi.
- **pgx:** PostgreSQL’e bağlanma ve SQL çalıştırma.
- **PostgreSQL:** Veri saklama.

---

## Uygulama nasıl ayağa kalkıyor? (fikir düzeyinde)

1. `main.go` çalışır.
2. Veritabanı ayarları okunur (`common/app`).
3. PostgreSQL’e **bağlantı havuzu** açılır (`common/postgresql`).
4. Ürün işlemleri için **depo**, **servis**, **controller** zincirleme oluşturulur.
5. Sunucu **8080** portunda dinlemeye başlar (`localhost:8080`).

Ayrıntılı dosya listesi için: [03-klasorler-ve-dosyalar.md](03-klasorler-ve-dosyalar.md).

---

## Veritabanı tarafında ne bekleniyor?

- Bağlantı bilgisi ortam değişkenleri veya varsayılanlarla gelir (`PGHOST`, `PGPORT`, `PGUSER`, `PGPASSWORD`, `PGDATABASE` vb.).
- Uygulama, ürün satırlarını **`products.products`** tablosunda arar (şema adı `products`, tablo adı `products`).

Tablo yapısı kabaca: `id`, `name`, `price`, `discount`, `store`.

---

## Mini örnek: Liste çekmek

Sunucu çalışırken tarayıcı veya terminalden:

```text
GET http://localhost:8080/api/v1/products
```

Sunucu veritabanından satırları okur ve çoğunlukla **JSON liste** döner (kodda `id` cevapta opsiyonel; detaylar controller/response tarafında).

---

## Özet

- Bu repo: **ürün CRUD + filtre** yapan **Go + Echo + PostgreSQL** API’si.
- Giriş noktası `main.go`; dış dünya ile konuşan yer controller; kurallar service; SQL persistence.

**Sıradaki adım:** [03-klasorler-ve-dosyalar.md](03-klasorler-ve-dosyalar.md) — Hangi klasör ne işe yarıyor?
