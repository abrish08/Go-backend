package repositories
import (
	"go-app/internal/models"	
	"gorm.io/gorm"
)

type ProductRepository struct {
	db *gorm.DB
}
func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{db: db}
}
func (r *ProductRepository) CreateProduct(product *models.Product) error {
	return r.db.Create(product).Error
}
func (r *ProductRepository) GetProductByID(id int) (*models.Product, error) {
	var product models.Product
	if err := r.db.First(&product, id).Error; err != nil {
		return nil, err
	}	
	return &product, nil
}
func (r *ProductRepository) UpdateProduct(product *models.Product) error {
	return r.db.Save(product).Error
}
func (r *ProductRepository) DeleteProduct(id int) error {
	return r.db.Delete(&models.Product{}, id).Error
}
func (r *ProductRepository) ListProducts() ([]models.Product, error) {
	var products []models.Product
	if err := r.db.Find(&products).Error; err != nil {
		return nil, err
	}
	return products, nil
}


