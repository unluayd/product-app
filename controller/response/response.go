// response: API JSON cevapları ve domain → DTO dönüşümü.
package response

import "product-app/domain"

// ErrorResponse hata durumunda istemciye dönen yapı.
type ErrorResponse struct {
	ErrorDescription string `json:"errorDescription"`
}

// ProductResponse API’de dönen ürün görünümü (id alanı opsiyonel olarak çıkarılmış).
type ProductResponse struct {
	Name     string  `json:"name"`
	Price    float32 `json:"price"`
	Discount float32 `json:"discount"`
	Store    string  `json:"store"`
}

// ToResponse domain ürününü API cevabına map eder.
func ToResponse(product domain.Product) ProductResponse {
	return ProductResponse{
		Name:     product.Name,
		Price:    product.Price,
		Discount: product.Discount,
		Store:    product.Store,
	}
}

// ToResponseList ürün dilimini cevap dilimine dönüştürür.
func ToResponseList(products []domain.Product) []ProductResponse {
	var productResponseList = []ProductResponse{}
	for _, product := range products {
		productResponseList = append(productResponseList, ToResponse(product))
	}
	return productResponseList
}
