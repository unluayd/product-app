// postgresql paketi: Config ile verilen ayarlardan pgx bağlantı havuzu oluşturur.
package postgresql

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v4/pgxpool"
	"github.com/labstack/gommon/log"
)

// GetConnectionPool verilen ayarlarla pgx havuzu oluşturur; hata durumunda panic eder.
func GetConnectionPool(context context.Context, config Config) *pgxpool.Pool {
	// sslmode=disable: yerel geliştirme için TLS kapalı (üretimde sslmode değerlendirilmeli)
	connString := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable statement_cache_mode=describe pool_max_conns=%s pool_max_conn_idle_time=%s",
		config.Host,
		config.Port,
		config.UserName,
		config.Password,
		config.DbName,
		config.MaxConnections,
		config.MaxConnectionIdleTime)

	connConfig, parseConfigErr := pgxpool.ParseConfig(connString)
	if parseConfigErr != nil {
		panic(parseConfigErr)
	}

	conn, err := pgxpool.ConnectConfig(context, connConfig)
	if err != nil {
		log.Error("Unable to connect to database: %v\n", err)
		panic(err)
	}

	return conn
}
