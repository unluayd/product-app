# `main.go` — satır satır açıklama

**Konum:** proje kökü `main.go`  
**Rol:** Çalıştırılabilir programın giriş noktası; tüm katmanları birbirine bağlar ve HTTP sunucusunu başlatır.

---

## Jargon (kısa)

| Terim | Anlamı |
|--------|--------|
| **package main** | Go’da `main` paketi ve `func main()` tanımlandığında derleyici bağımsız çalıştırılabilir üretir. |
| **import** | Başka paketlerdeki tanımları (fonksiyon, tip) bu dosyada kullanma izni. |
| **context (context.Context)** | İptal, zaman aşımı veya istek kapsamı bilgisini API’ler boyunca taşımak için standart Go aracı. Burada veritabanı bağlantısı açılırken kullanılır. |
| **Echo** | Go için hafif HTTP **web framework**’ü: yönlendirme (route), handler, middleware. |
| **Bağımlılık enjeksiyonu** | `main` içinde altyapıyı oluşturup üst katmana parametre olarak verme; böylece controller doğrudan `pgx` bilmez. |

---

## Dosya akışı (yazım sırasıyla)

### 1–2: Paket ve üst yorum

- **Satır 1:** Dosya üstü yorum; derleyiciyi etkilemez, insan okur.
- **`package main`:** Bu dosya yürütülebilir programın parçasıdır. `main` dışındaki paketler genelde kütüphane olur.

### 4–12: `import` bloğu

| Satır / içerik | Ne işe yarar? |
|----------------|----------------|
| `"context"` | `context.Background()` ile boş ama geçerli bir bağlam üretmek için. |
| `"github.com/labstack/echo/v4"` | HTTP sunucusu `echo.Echo` tipi. |
| `"product-app/common/app"` | Yapılandırma yöneticisi (`NewConfigurationManager`). |
| `"product-app/common/postgresql"` | `GetConnectionPool` — PostgreSQL havuzu. |
| `"product-app/controller"` | HTTP handler’ları içeren controller. |
| `"product-app/persistence"` | `NewProductRepository`. |
| `"product-app/service"` | `NewProductService`. |

**Neden gerekli?** Go’da kullanılan her paket import edilmek zorundadır; aksi derleme hatasıdır.

### 14–34: `func main()`

| Satır | Kod | Açıklama |
|-------|-----|----------|
| 15 | `ctx := context.Background()` | İptal zinciri olmayan kök bağlam. Bağlantı açarken pgx API’si `context` ister. |
| 16 | `e := echo.New()` | Yeni Echo örneği; rotalar buna kaydedilir. |
| 19 | `configurationManager := app.NewConfigurationManager()` | Ortam değişkeni / varsayılanlardan `postgresql.Config` üretir. |
| 22 | `dbPool := postgresql.GetConnectionPool(ctx, configurationManager.PostgreSqlConfig)` | Tek bir `*pgxpool.Pool`: eşzamanlı isteklerde bağlantı **yeniden kullanımı**. |
| 24 | `productRepository := persistence.NewProductRepository(dbPool)` | SQL işlemleri bu nesne üzerinden yapılacak. |
| 26 | `productService := service.NewProductService(productRepository)` | İş kuralları repository arayüzü ile konuşur (somut tip `ProductRepository`). |
| 28 | `productController := controller.NewProductController(productService)` | HTTP katmanı servis arayüzü ile konuşur. |
| 30 | `productController.RegisterRoutes(e)` | GET/POST/PUT/DELETE yolları Echo’ya tanımlanır. |
| 33 | `e.Start("localhost:8080")` | TCP dinleyicisi; **bloklayıcı** çağrı — program burada çalışmaya devam eder. Adres `host:port` biçimindedir. |

---

## Bu dosyanın almadığı kararlar (bilerek)

- HTTP iş mantığı burada yok; sadece **nesne grafiği** kurulur.
- Hata yönetimi: havuz açılamazsa `GetConnectionPool` içinde **panic** (program çöker); üretimde bazen `log.Fatal` veya graceful shutdown tercih edilir.

---

## Özet

`main` sırasıyla: **Context → Echo → Config → DB pool → Repository → Service → Controller → Routes → Listen**. Bu sıra, dış dünyadan veritabanına giden bağımlılık zincirini oluşturur.

---

**Sonraki:** [02-common-app-configuration_manager.md](02-common-app-configuration_manager.md)
