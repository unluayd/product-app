// Uygulama giriş noktası: HTTP API sunucusunu ve PostgreSQL bağlantısını başlatır.
package main

import (
	"context"
	"github.com/labstack/echo/v4"
	"product-app/common/app"
	"product-app/common/postgresql"
	"product-app/controller"
	"product-app/persistence"
	"product-app/service"
)

func main() {
	ctx := context.Background()
	e := echo.New()

	// Ortam değişkenlerinden veya varsayılanlardan veritabanı ayarlarını okur
	configurationManager := app.NewConfigurationManager()

	// PostgreSQL bağlantı havuzu (eşzamanlı istekler için paylaşımlı bağlantılar)
	dbPool := postgresql.GetConnectionPool(ctx, configurationManager.PostgreSqlConfig)

	productRepository := persistence.NewProductRepository(dbPool)

	productService := service.NewProductService(productRepository)

	productController := controller.NewProductController(productService)

	productController.RegisterRoutes(e)

	// REST API dinleyicisi (tarayıcı/curl için http://localhost:8080)
	e.Start("localhost:8080")
}
