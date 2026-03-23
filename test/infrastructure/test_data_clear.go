package infrastructure

// Bu dosya entegrasyon testlerinde tabloyu sıfırlamak için TRUNCATE çağrısı içerir.

import (
	"context"
	"github.com/jackc/pgx/v4/pgxpool"
	"github.com/labstack/gommon/log"
)

// TruncateTestData test tablosunu boşaltır; serial id’leri sıfırlar (temiz test ortamı).
func TruncateTestData(ctx context.Context, dbPool *pgxpool.Pool) {
	_, truncateResultErr := dbPool.Exec(ctx, "TRUNCATE products.products RESTART IDENTITY")
	if truncateResultErr != nil {
		log.Error(truncateResultErr)
	} else {
		log.Info("Products table truncated")
	}
}
