// app: Uygulama genelinde kullanılan yapılandırma (ör. veritabanı) yönetimi.
package app

import (
	"os"
	"product-app/common/postgresql"
)

// ConfigurationManager PostgreSQL ve diğer servis ayarlarını tek yerde toplar.
type ConfigurationManager struct {
	PostgreSqlConfig postgresql.Config
}

// NewConfigurationManager ortam değişkenleri ve varsayılanlarla yapılandırma üretir.
func NewConfigurationManager() *ConfigurationManager {
	postgreSqlConfig := getPostgreSqlConfig()
	return &ConfigurationManager{
		PostgreSqlConfig: postgreSqlConfig,
	}
}

// envOr ortam değişkeni doluysa onu, değilse varsayılan değeri döndürür.
func envOr(key, defaultValue string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultValue
}

// getPostgreSqlConfig libpq uyumlu ortam değişkenlerinden bağlantı bilgisi okur:
// PGPASSWORD, PGUSER, PGHOST, PGPORT, PGDATABASE, PG_POOL_MAX_CONNS, PG_POOL_MAX_CONN_IDLE_TIME
func getPostgreSqlConfig() postgresql.Config {
	return postgresql.Config{
		Host:                  envOr("PGHOST", "localhost"),
		Port:                  envOr("PGPORT", "5432"),
		UserName:              envOr("PGUSER", "postgres"),
		Password:              envOr("PGPASSWORD", "123"),
		DbName:                envOr("PGDATABASE", "productapp"),
		MaxConnections:        envOr("PG_POOL_MAX_CONNS", "10"),
		MaxConnectionIdleTime: envOr("PG_POOL_MAX_CONN_IDLE_TIME", "30s"),
	}
}
