package repository

import (
	"database/sql"

	"online-store/internal/models"
)

type ProductRepository struct {
	db *sql.DB
}

func NewProductRepository(db *sql.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) GetAllProducts() ([]models.Product, error) {
	query := `
		SELECT p.id, p.name, p.slug, p.description, p.price,
			   p.category_id, c.name as category_name, p.stock,
			   p.main_image_url, p.is_active, p.created_at, p.updated_at
		FROM products p
		JOIN categories c ON p.category_id = c.id
		WHERE p.is_active = true
		ORDER BY p.created_at DESC
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []models.Product
	for rows.Next() {
		var p models.Product
		err := rows.Scan(
			&p.ID, &p.Name, &p.Slug, &p.Description, &p.Price,
			&p.CategoryID, &p.CategoryName, &p.Stock,
			&p.MainImageURL, &p.IsActive, &p.CreatedAt, &p.UpdatedAt,
		)
		if err != nil {
			continue
		}
		products = append(products, p)
	}

	return products, nil
}

func (r *ProductRepository) GetProductByID(id int) (*models.Product, error) {
	query := `
		SELECT p.id, p.name, p.slug, p.description, p.price,
			   p.category_id, c.name as category_name, p.stock,
			   p.main_image_url, p.is_active, p.created_at, p.updated_at
		FROM products p
		JOIN categories c ON p.category_id = c.id
		WHERE p.id = $1
	`

	var product models.Product
	err := r.db.QueryRow(query, id).Scan(
		&product.ID, &product.Name, &product.Slug, &product.Description, &product.Price,
		&product.CategoryID, &product.CategoryName, &product.Stock,
		&product.MainImageURL, &product.IsActive, &product.CreatedAt, &product.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	// Получаем атрибуты товара
	attrQuery := `
		SELECT pav.id, pav.attribute_id, pa.name as attribute_name,
			   pa.slug as attribute_slug, pav.value, pav.display_order
		FROM product_attribute_values pav
		JOIN product_attributes pa ON pav.attribute_id = pa.id
		WHERE pav.product_id = $1
		ORDER BY pav.display_order
	`

	attrRows, err := r.db.Query(attrQuery, id)
	if err == nil {
		defer attrRows.Close()

		for attrRows.Next() {
			var attr models.ProductAttributeValue
			err := attrRows.Scan(
				&attr.ID, &attr.AttributeID, &attr.AttributeName,
				&attr.AttributeSlug, &attr.Value, &attr.DisplayOrder,
			)
			if err == nil {
				product.Attributes = append(product.Attributes, attr)
			}
		}
	}

	return &product, err
}

func (r *ProductRepository) CreateProduct(product *models.CreateProductRequest) (int, error) {
	var id int
	query := `
		INSERT INTO products (name, slug, description, price, category_id, stock, main_image_url)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`

	err := r.db.QueryRow(query,
		product.Name, product.Slug, product.Description, product.Price,
		product.CategoryID, product.Stock, product.MainImageURL,
	).Scan(&id)

	return id, err
}

func (r *ProductRepository) UpdateProduct(id int, product *models.UpdateProductRequest) error {
	query := `
		UPDATE products
		SET name = $1, description = $2, price = $3, stock = $4,
			main_image_url = $5, is_active = $6, updated_at = CURRENT_TIMESTAMP
		WHERE id = $7
	`

	_, err := r.db.Exec(query,
		product.Name, product.Description, product.Price, product.Stock,
		product.MainImageURL, product.IsActive, id,
	)

	return err
}

func (r *ProductRepository) DeleteProduct(id int) error {
	query := `DELETE FROM products WHERE id = $1`
	_, err := r.db.Exec(query, id)
	return err
}
