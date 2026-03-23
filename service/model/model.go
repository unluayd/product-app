// model: Servis katmanında kullanılan istek/DTO yapıları.
package model

// ProductCreate yeni ürün ekleme işleminde kullanılan giriş modeli (henüz veritabanı id’si yok).
type ProductCreate struct {
	Name     string  // Ürün adı
	Price    float32 // Fiyat
	Discount float32 // İndirim
	Store    string  // Mağaza
}
