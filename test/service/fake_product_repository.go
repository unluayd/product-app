package service

// Bu dosyadaki tipler birim testlerinde gerçek PostgreSQL yerine bellek içi IProductRepository sağlar.

import (
	"product-app/domain"
	"product-app/persistence"
)

// FakeProductRepository gerçek SQL yerine slice kullanır; bazı metodlar henüz tam implemente değil.
type FakeProductRepository struct {
	products []domain.Product
}

// NewFakeProductRepository başlangıç ürün listesiyle sahte depo oluşturur.
func NewFakeProductRepository(initialProducts []domain.Product) persistence.IProductRepository {
	return &FakeProductRepository{
		products: initialProducts,
	}
}

// GetAllProducts bellekteki tüm ürünleri döndürür.
func (fakeRepository *FakeProductRepository) GetAllProducts() []domain.Product {
	return fakeRepository.products
}

// GetAllProductsByStore şimdilik boş dilim (ileride mağazaya göre filtre eklenebilir).
func (fakeRepository *FakeProductRepository) GetAllProductsByStore(storeName string) []domain.Product {
	// todo: your turn
	return []domain.Product{}
}

// AddProduct listeye yeni id atayarak ekler.
func (fakeRepository *FakeProductRepository) AddProduct(product domain.Product) error {
	fakeRepository.products = append(fakeRepository.products, domain.Product{
		Id:       int64(len(fakeRepository.products)) + 1,
		Name:     product.Name,
		Price:    product.Price,
		Discount: product.Discount,
		Store:    product.Store,
	})
	return nil
}

// GetById şimdilik stub (todo).
func (fakeRepository *FakeProductRepository) GetById(productId int64) (domain.Product, error) {
	// todo: your turn
	return domain.Product{}, nil
}

// DeleteById şimdilik no-op.
func (fakeRepository *FakeProductRepository) DeleteById(productId int64) error {
	return nil
}

// UpdatePrice şimdilik no-op.
func (fakeRepository *FakeProductRepository) UpdatePrice(productId int64, newPrice float32) error {
	return nil
}
