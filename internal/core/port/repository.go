package port

import (
	postrepo "blog-api/internal/core/repository/post"

	"gorm.io/gorm"
)

type Repository struct {
	PostRepository postrepo.PostRepository
}

func NewRepository(db *gorm.DB) Repository {
	return Repository{
		PostRepository: postrepo.NewSQLPostRepository(db),
	}
} 