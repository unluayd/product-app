package postgresql

// Config, GetConnectionPool içinde kullanılan bağlantı parametrelerini tutar.
type Config struct {
	Host                  string // Sunucu adresi
	Port                  string // TCP portu (genelde 5432)
	UserName              string // PostgreSQL kullanıcı adı
	Password              string // Kullanıcı şifresi
	DbName                string // Bağlanılacak veritabanı adı
	MaxConnections        string // Havuzdaki en fazla bağlantı sayısı
	MaxConnectionIdleTime string // Boşta kalan bağlantının kapatılma süresi
}
