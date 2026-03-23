// persistence: Veritabanı erişim katmanı; SQL ile products şemasındaki tabloya yazar/okur.
package persistence

import (
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v4"
	"github.com/jackc/pgx/v4/pgxpool"
	"github.com/labstack/gommon/log"
	"product-app/domain"
	"product-app/persistence/common"
)

// IProductRepository ürün CRUD işlemleri için sözleşme (testlerde sahte implementasyon taklit edilebilir).
type IProductRepository interface {
	GetAllProducts() []domain.Product
	GetAllProductsByStore(storeName string) []domain.Product
	AddProduct(product domain.Product) error
	GetById(productId int64) (domain.Product, error)
	DeleteById(productId int64) error
	UpdatePrice(productId int64, newPrice float32) error
}

// ProductRepository gerçek PostgreSQL erişimini pgx havuzu üzerinden yapar.
type ProductRepository struct {
	dbPool *pgxpool.Pool
}

// NewProductRepository yeni bir depo örneği oluşturur.
func NewProductRepository(dbPool *pgxpool.Pool) IProductRepository {
	return &ProductRepository{
		dbPool: dbPool,
	}
}

// GetAllProducts tüm ürün satırlarını döndürür; hata olursa boş dilim ve log yazar.
func (productRepository *ProductRepository) GetAllProducts() []domain.Product {
	ctx := context.Background()
	productRows, err := productRepository.dbPool.Query(ctx, "Select * from products.products")

	if err != nil {
		log.Error("Error while getting all products %v", err)
		return []domain.Product{}
	}
	return extractProductsFromRows(productRows)
}

// GetAllProductsByStore belirtilen mağaza adına göre filtrelenmiş ürünleri getirir.
func (productRepository *ProductRepository) GetAllProductsByStore(storeName string) []domain.Product {
	ctx := context.Background()

	getProductsByStoreNameSql := `Select * from products.products where store = $1`

	productRows, err := productRepository.dbPool.Query(ctx, getProductsByStoreNameSql, storeName)

	if err != nil {
		log.Error("Error while getting all products %v", err)
		return []domain.Product{}
	}
	return extractProductsFromRows(productRows)
}

// AddProduct yeni bir ürün satırı ekler.
func (productRepository *ProductRepository) AddProduct(product domain.Product) error {
	ctx := context.Background()

	insert_sql := `Insert into products.products (name,price,discount,store) VALUES ($1,$2,$3,$4)`

	addNewProduct, err := productRepository.dbPool.Exec(ctx, insert_sql, product.Name, product.Price, product.Discount, product.Store)

	if err != nil {
		log.Error("Failed to add new product", err)
		return err
	}
	log.Info(fmt.Printf("Product added with %v", addNewProduct))
	return nil
}

// extractProductsFromRows sorgu sonucundaki satırları domain.Product dilimine dönüştürür.
func extractProductsFromRows(productRows pgx.Rows) []domain.Product {
	var products = []domain.Product{}
	var id int64
	var name string
	var price float32
	var discount float32
	var store string

	for productRows.Next() {
		productRows.Scan(&id, &name, &price, &discount, &store)
		products = append(products, domain.Product{
			Id:       id,
			Name:     name,
			Price:    price,
			Discount: discount,
			Store:    store,
		})
	}
	return products
}

// GetById verilen kimliğe sahip ürünü döndürür; yoksa hata verir.
func (productRepository *ProductRepository) GetById(productId int64) (domain.Product, error) {
	ctx := context.Background()

	getByIdSql := `Select * from products.products where id = $1`

	queryRow := productRepository.dbPool.QueryRow(ctx, getByIdSql, productId)

	var id int64
	var name string
	var price float32
	var discount float32
	var store string

	scanErr := queryRow.Scan(&id, &name, &price, &discount, &store)

	if scanErr != nil && scanErr.Error() == common.NOT_FOUND {
		return domain.Product{}, errors.New(fmt.Sprintf("Product not found with id %d", productId))
	}
	if scanErr != nil {
		return domain.Product{}, errors.New(fmt.Sprintf("Error while getting product with id %d", productId))
	}

	return domain.Product{
		Id:       id,
		Name:     name,
		Price:    price,
		Discount: discount,
		Store:    store,
	}, nil
}

// DeleteById ürünü önce var mı diye kontrol eder, sonra siler.
func (productRepository *ProductRepository) DeleteById(productId int64) error {
	ctx := context.Background()

	_, getErr := productRepository.GetById(productId)

	if getErr != nil {
		return errors.New("Product not found")
	}

	deleteSql := `Delete from products.products where id = $1`

	_, err := productRepository.dbPool.Exec(ctx, deleteSql, productId)
	if err != nil {
		return errors.New(fmt.Sprintf("Error while deleting product with id %d", productId))
	}
	log.Info("Product deleted")
	return nil
}

// UpdatePrice ilgili ürünün fiyat alanını günceller.
func (productRepository *ProductRepository) UpdatePrice(productId int64, newPrice float32) error {
	ctx := context.Background()

	updateSql := `Update products.products set price = $1 where id = $2`

	_, err := productRepository.dbPool.Exec(ctx, updateSql, newPrice, productId)

	if err != nil {
		return errors.New(fmt.Sprintf("Error while updating product with id : %d", productId))
	}
	log.Info("Product %d price updated with new price %v", productId, newPrice)
	return nil
}
