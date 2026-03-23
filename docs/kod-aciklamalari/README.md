# Kod dosyaları — satır satır açıklamalar

Bu klasördeki her `.md` dosyası, projedeki **tek bir Go kaynak dosyasını** yazım sırasına yakın biçimde anlatır: satırların işlevi, parametreler, neden gerekli oldukları ve ilgili **jargon** kısa sözlükleri.

## Numaralandırma ve veri akışı sırası

Dosya adlarındaki **01–17** öneki, çalışma zamanı **veri ve bağımlılık akışına** göre hiyerarşiyi yansıtır (okuma önerisi bu sıradadır):

1. **01–04:** Uygulama ayağa kalkarken — `main` → yapılandırma → bağlantı parametreleri → PostgreSQL havuzu.
2. **05:** Ortak veri şekli (`domain`).
3. **06–07:** Veritabanı yolu — sabitler + repository (SQL).
4. **08–09:** İş katmanı — servis giriş modeli + servis (kurallar, repository delegasyonu).
5. **10–12:** HTTP yolu — istek/yanıt DTO’ları + controller (dış dünya → servis).
6. **13–17:** Testler — örnek veri, temizlik, entegrasyon, sahte depo, birim testleri.

Ters yönde düşünürsen tipik **istek akışı:** `12` → `09` → `07` → PostgreSQL; cevap aynı zincirde yukarı döner.

**Seri okuma:** [01-main.md](01-main.md) ile başla. Her belgenin sonunda **Sonraki** bağlantısı bir sonraki numaralı dosyaya gider; **Önceki** ile geri gidebilirsin. Son belge (**17**) sonunda **İndeks** ile bu listeye dönersin.

## Dosya listesi (sıra → kaynak → belge)

| # | Kaynak dosya | Açıklama belgesi |
|---|--------------|------------------|
| 01 | `main.go` | [01-main.md](01-main.md) |
| 02 | `common/app/configuration_manager.go` | [02-common-app-configuration_manager.md](02-common-app-configuration_manager.md) |
| 03 | `common/postgresql/config.go` | [03-common-postgresql-config.md](03-common-postgresql-config.md) |
| 04 | `common/postgresql/connection.go` | [04-common-postgresql-connection.md](04-common-postgresql-connection.md) |
| 05 | `domain/product.go` | [05-domain-product.md](05-domain-product.md) |
| 06 | `persistence/common/constants.go` | [06-persistence-common-constants.md](06-persistence-common-constants.md) |
| 07 | `persistence/product_repository.go` | [07-persistence-product_repository.md](07-persistence-product_repository.md) |
| 08 | `service/model/model.go` | [08-service-model-model.md](08-service-model-model.md) |
| 09 | `service/product_service.go` | [09-service-product_service.md](09-service-product_service.md) |
| 10 | `controller/request/request.go` | [10-controller-request-request.md](10-controller-request-request.md) |
| 11 | `controller/response/response.go` | [11-controller-response-response.md](11-controller-response-response.md) |
| 12 | `controller/product_controller.go` | [12-controller-product_controller.md](12-controller-product_controller.md) |
| 13 | `test/infrastructure/test_data_initialize.go` | [13-test-infrastructure-test_data_initialize.md](13-test-infrastructure-test_data_initialize.md) |
| 14 | `test/infrastructure/test_data_clear.go` | [14-test-infrastructure-test_data_clear.md](14-test-infrastructure-test_data_clear.md) |
| 15 | `test/infrastructure/product_repository_test.go` | [15-test-infrastructure-product_repository_test.md](15-test-infrastructure-product_repository_test.md) |
| 16 | `test/service/fake_product_repository.go` | [16-test-service-fake_product_repository.md](16-test-service-fake_product_repository.md) |
| 17 | `test/service/product_service_test.go` | [17-test-service-product_service_test.md](17-test-service-product_service_test.md) |

Üst seviye rehberler için: [../README.md](../README.md)

---

**Seriye giriş:** [01-main.md](01-main.md)
