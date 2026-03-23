# `test/service/product_service_test.go` — satır satır açıklama

**Konum:** `test/service/product_service_test.go`  
**Rol:** `ProductService` **birim testleri** — `FakeProductRepository` ile.

---

## Jargon

| Terim | Anlamı |
|--------|--------|
| **Unit test** | Genelde tek modül; burada servis + sahte depo, PostgreSQL yok. |
| **İki farklı `service` paketi** | Test dosyaları `test/service/` altında ve `package service` kullanır; üretim kodu `service/` altında yine `package service` ile tanımlıdır. **Import yolu** farklıdır: `product-app/service` üretim paketini getirir. `service.NewProductService` ifadesindeki nitelikli `service`, import satırındaki **`product-app/service`** paketidir; yerel pakette `NewProductService` tanımı olmadığı için böyle çözülür. Okunabilirlik için bazı projeler `import appsvc "product-app/service"` alias’ı kullanır. |
| **t.Run** | Alt test adı; raporlama ve filtreleme için. |

---

## 1–13: Paket, import, global

| Satır | Açıklama |
|-------|----------|
| 13 | `var productService service.IProductService` — `TestMain` doldurur; her test kullanır. |

---

## 15–34: `TestMain`

| Satır | Açıklama |
|-------|----------|
| 17–29 | İki ürünlü başlangıç dilimi; `Discount` alanı yok (sıfır değer). |
| 31 | Sahte repository. |
| 32 | Gerçek `NewProductService` (import `product-app/service`). |
| 33–34 | Test çalıştır, çıkış kodu ile çık. |

---

## 37–42: `Test_ShouldGetAllProducts`

- `GetAllProducts` uzunluğu 2 mi?

---

## 45–63: `Test_WhenNoValidationErrorOccurred_ShouldAddProduct`

- `Add` ile indirim 50 — kural geçer.
- Liste uzunluğu 3.
- Son eleman `Id: 3`, beklenen alanlar eşit.

---

## 66–78: `Test_WhenDiscountIsHigherThan70_ShouldNotAddProduct`

- İndirim 75 → `Add` hata döner.
- Liste uzunluğu hâlâ 2 (önceki testler aynı süreçte dilimi büyüttüyse sayım değişebilir — test sırasına bağımlı tasarım).

**Dikkat:** Testler aynı `productService` ve aynı fake üzerinde **sırayla** çalışır; üçüncü test “2 ürün” bekler çünkü ikinci test bir ürün eklemiştir. Birinci test sadece uzunluk kontrol eder. Bu **sıra bağımlılığı** kırılganlık yaratabilir; her testte yeni fake kurmak daha izole olur.

---

## Özet

Servis katmanının **indirim kuralı** ve **Add/GetAllProducts** etkileşimi doğrulanır. PostgreSQL gerekmez. Testler aynı global `productService` ve fake üzerinde sırayla çalıştığı için **sıra bağımlılığı** vardır; tam izolasyon için her testte yeni `FakeProductRepository` kurulabilir.

---

**Önceki:** [16-test-service-fake_product_repository.md](16-test-service-fake_product_repository.md) · **İndeks:** [README.md](README.md)
