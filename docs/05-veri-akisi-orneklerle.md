# 05 — Veri akışı: Örneklerle adım adım (detaylı)

Bu belge, **gerçek bir isteğin** kodda nasıl ilerlediğini satır satır düşünmene yardım eder. Örnekler **temsilidir**; kendi ortamında URL ve port aynı olmalı (`http://localhost:8080`).

---

## Örnek A — Yeni ürün ekleme (`POST`)

### 1) İstemci ne gönderir?

```http
POST /api/v1/products
Content-Type: application/json

{
  "name": "Kupa",
  "price": 100,
  "discount": 5,
  "store": "Kırtasiye Merkezi"
}
```

Terminalden örnek:

```bash
curl -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{"name":"Kupa","price":100,"discount":5,"store":"Kırtasiye Merkezi"}'
```

### 2) Echo nereye düşürür?

`controller/product_controller.go` içinde rota:

- `POST /api/v1/products` → `AddProduct` metodu.

### 3) Controller ne yapar?

1. Gövdeyi `AddProductRequest` yapısına **bağlar** (`c.Bind`).
2. `ToModel()` ile bunu `model.ProductCreate` yapar.
3. `productService.Add(...)` çağırır.

### 4) Service ne yapar?

`service/product_service.go` içinde `Add`:

1. `validateProductCreate`: indirim **%70’ten büyükse** hata döner (ekleme yapılmaz).
2. Geçerse `domain.Product` oluşturur (id henüz veritabanında üretilir).
3. `productRepository.AddProduct(...)` çağırır.

### 5) Repository ne yapar?

`persistence/product_repository.go` içinde SQL kabaca:

```sql
INSERT INTO products.products (name, price, discount, store)
VALUES ($1, $2, $3, $4)
```

### 6) Cevap ne olur?

- Başarılıysa controller **`201 Created`** ve **gövdesiz** (`NoContent`) dönebilir.
- JSON hatalıysa **400**, doğrulama/iş kuralı **422** gibi hata JSON’ları dönebilir.

### Akış özeti (A)

```text
JSON → AddProductRequest → ProductCreate → Service (kural) → domain.Product
  → Repository → INSERT → PostgreSQL
```

---

## Örnek B — Tüm ürünleri listeleme (`GET`)

### 1) İstek

```http
GET /api/v1/products
```

### 2) Controller

`GetAllProducts`:

- Query’de `store` **yoksa** → `GetAllProducts()`.
- `store` **varsa** → `GetAllProductsByStore(store)`.

### 3) Service

Doğrudan repository’ye delege eder (bu uçlarda ekstra kural yok).

### 4) Repository

- Tümü için kabaca: `SELECT * FROM products.products`
- Mağazaya göre: `... WHERE store = $1`

### 5) Cevap

Satırlar `domain.Product` dilimine çevrilir, sonra `response.ToResponseList` ile JSON listeye dönüşür.

### Akış özeti (B)

```text
GET → Controller → Service → Repository → SELECT → []domain.Product
  → []ProductResponse → JSON
```

---

## Örnek C — Tek ürün (`GET /api/v1/products/1`)

### Akış

1. Controller path’ten `id` okur (`strconv.Atoi`).
2. `GetById` → repository tek satır `QueryRow` + `Scan`.
3. Satır yoksa repository hata üretir; controller **404** JSON hata döner.
4. Varsa **200** ve `ToResponse(product)`.

---

## Örnek D — Fiyat güncelleme (`PUT`)

İstek örneği:

```http
PUT /api/v1/products/1?newPrice=99.99
```

- Controller `newPrice` query parametresini **zorunlu** sayar; yoksa 400.
- `ParseFloat` ile sayıya çevirir.
- `UpdatePrice(id, fiyat)` → repository’de `UPDATE products.products SET price = $1 WHERE id = $2`.

**Not:** Bu uçta servis katmanında ekstra iş kuralı yok; doğrudan repository çağrılır.

---

## Örnek E — Silme (`DELETE`)

1. `DeleteById` repository’de önce `GetById` ile varlık kontrolü yapar.
2. Yoksa “bulunamadı” benzeri hata.
3. Varsa `DELETE FROM products.products WHERE id = $1`.

---

## Veritabanı şeması hatırlatması

Uygulama **`products.products`** kullanır:

- İlk `products` → **şema adı**
- İkinci `products` → **tablo adı**

DataGrip’te `public.products` aramak ile `products.products` aramak **farklı** yerlerdir; kod ikincisine yazar.

---

## Özet tablo

| Uç | Controller metodu | Service’te ekstra kural? | Repository SQL türü |
|----|-------------------|---------------------------|---------------------|
| POST /products | AddProduct | İndirim ≤ %70 | INSERT |
| GET /products | GetAllProducts | Hayır | SELECT (filtre opsiyonel) |
| GET /products/:id | GetProductById | Hayır | SELECT tek satır |
| PUT /products/:id | UpdatePrice | Hayır | UPDATE |
| DELETE /products/:id | DeleteProductById | Hayır (silmeden önce var mı bakılır) | DELETE |

**Sıradaki adım:** [06-testler-ve-veri-akislari.md](06-testler-ve-veri-akislari.md) — Testlerde veri nasıl akıyor?
