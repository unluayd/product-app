# 01 — Giriş: Temel kavramlar (en kolay seviye)

Bu belge, projeye hiç bakmamış biri için yazıldı. Teknik detay yok; sadece **kelimelerin anlamı** ve **benzetmeler**.

---

## Bu proje bir “web servisi”

Düşün ki bir **garson** (uygulama) var:

- Müşteri (telefonundaki uygulama, tarayıcı veya `curl`) garsona **sipariş verir**: “Tüm ürünleri listele”, “Şu numaralı ürünü getir”, “Yeni ürün ekle”.
- Garson mutfağa (veritabanına) gidip **gerçek kayıtları** alır veya yazar.
- Sonra cevabı müşteriye **düzgün bir cevap** olarak sunar (çoğunlukla JSON metni).

Burada “garson” rolünü yapan şey, bilgisayarda çalışan **HTTP API** (REST denen tarzda) sunucusudur.

---

## HTTP isteği nedir?

Basitçe: İstemci (client) sunucuya (server) bir **mesaj** gönderir.

- **Adres (URL):** Nereye gideceği. Örneğin `http://localhost:8080/api/v1/products`.
- **Yöntem (method):** Ne tür işlem istediğin.
  - **GET** → “Bana bilgi ver, bir şey değiştirme” (liste, tek kayıt).
  - **POST** → “Yeni bir şey oluştur” (yeni ürün).
  - **PUT** → “Var olanı güncelle” (ör. fiyat).
  - **DELETE** → “Sil”.

Bu projede bu yöntemler ürünler için kullanılıyor.

---

## JSON nedir?

**JSON**, veriyi metin olarak yazmanın yaygın bir yoludur. İnsanın okuyabileceği sözlük gibi:

```json
{
  "name": "Kalem",
  "price": 10.5,
  "discount": 0,
  "store": "Kırtasiye"
}
```

API çoğu zaman cevabı veya gövdeyi böyle gönderir.

---

## Veritabanı (PostgreSQL) nedir?

**Kalıcı** veriyi tablolar halinde saklayan programdır.

- **Satır:** Bir ürün kaydı gibi tek bir kayıt.
- **Sütun:** Ad, fiyat, mağaza adı gibi alanlar.

Bu projede ürünler bir tabloda tutulur. Senin kurulumunda tablo **`products`** şeması içinde **`products`** adıyla tanımlı olabilir; yani tam adı **`products.products`** gibi düşün (şema nokta tablo).

---

## “Katmanlı yapı” neden anlatılıyor?

Büyük projelerde her şeyi tek dosyada yazmak **karmaşık** ve **hata yapmaya açık** olur. O yüzden roller ayrılır:

| Benzetme | Yazılımdaki rol |
|----------|------------------|
| Garson siparişi alır, müşteriyle konuşur | **Controller** — HTTP ile konuşur |
| Garson “indirim %70’ten fazla olamaz” gibi kuralları bilir veya mutfakla koordinasyon yapar | **Service** — iş kuralları |
| Mutfakta malzeme nerede, nasıl pişirilir | **Repository** — veritabanına SQL |
| “Ürün” kelimesinin iş anlamı (ad, fiyat…) | **Domain** — saf veri modeli |

Sonraki belgelerde bu roller **dosya isimleriyle** birleşecek.

---

## Özet

- **API:** Dış dünyayla konuşan kapı.
- **JSON:** Veriyi taşıyan metin formatı.
- **PostgreSQL:** Ürünlerin kayıtlı olduğu yer.
- **Katmanlar:** Controller → Service → Repository → Veritabanı sırasıyla iş bölümü.

**Sıradaki adım:** [02-bu-proje-ne-yapiyor.md](02-bu-proje-ne-yapiyor.md) — Bu projede tam olarak neler yapılıyor?
