// request: HTTP istek gövdelerinin JSON alanları ve modele dönüşümü.
package request

import "product-app/service/model"

// AddProductRequest POST /api/v1/products için JSON yapısı; etiketler serileştirme için kullanılır.
type AddProductRequest struct {
	Name     string  `json:"name"`
	Price    float32 `json:"price"`
	Discount float32 `json:"discount"`
	Store    string  `json:"store"`
}

// ToModel servis katmanının beklediği ProductCreate tipine çevirir.
func (addProductRequest AddProductRequest) ToModel() model.ProductCreate {
	return model.ProductCreate{
		Name:     addProductRequest.Name,
		Price:    addProductRequest.Price,
		Discount: addProductRequest.Discount,
		Store:    addProductRequest.Store,
	}
}
