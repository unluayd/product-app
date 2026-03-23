// domain: İş kurallarının temelinde kullanılan, veritabanı/API’den bağımsız ürün modeli.
package domain

// Product uygulama genelinde kullanılan ürün varlığını temsil eder.
type Product struct {
	Id       int64   // Benzersiz kayıt kimliği
	Name     string  // Ürün adı
	Price    float32 // Liste fiyatı
	Discount float32 // İndirim oranı (yüzde veya iş kuralına göre)
	Store    string  // Satıcı / mağaza adı
}
