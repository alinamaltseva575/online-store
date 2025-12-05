package repository

import (
	"database/sql"
	"online-store/internal/models"
)

type CategoryRepository struct {
	db *sql.DB
}

func NewCategoryRepository(db *sql.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

func (r *CategoryRepository) GetAllCategories() ([]models.Category, error) {
	query := `SELECT id, name, slug, description, parent_id, image_url, created_at FROM categories ORDER BY name`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var c models.Category
		err := rows.Scan(&c.ID, &c.Name, &c.Slug, &c.Description, &c.ParentID, &c.ImageURL, &c.CreatedAt)
		if err != nil {
			continue
		}
		categories = append(categories, c)
	}

	return categories, nil
}

func (r *CategoryRepository) CreateCategory(category *models.CreateCategoryRequest) (int, error) {
	var id int
	query := `INSERT INTO categories (name, slug, description, parent_id, image_url)
			  VALUES ($1, $2, $3, $4, $5) RETURNING id`

	err := r.db.QueryRow(query,
		category.Name,
		category.Slug,
		category.Description,
		category.ParentID,
		category.ImageURL,
	).Scan(&id)

	return id, err
}

func (r *CategoryRepository) UpdateCategory(id int, category *models.CreateCategoryRequest) error {
	query := `UPDATE categories
			  SET name = $1, slug = $2, description = $3, parent_id = $4, image_url = $5
			  WHERE id = $6`

	_, err := r.db.Exec(query,
		category.Name,
		category.Slug,
		category.Description,
		category.ParentID,
		category.ImageURL,
		id,
	)

	return err
}

func (r *CategoryRepository) DeleteCategory(id int) error {
	query := `DELETE FROM categories WHERE id = $1`
	_, err := r.db.Exec(query, id)
	return err
}
