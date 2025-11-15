package port

import (
	postrepo "blog-api/internal/core/repository/post"
	userrepo "blog-api/internal/core/repository/user"

	"gorm.io/gorm"
)

type Repository struct {
	PostRepository postrepo.PostRepository
	UserRepository userrepo.UserRepository
}

func NewRepository(db *gorm.DB) Repository {
	return Repository{
		PostRepository: postrepo.NewSQLPostRepository(db),
		UserRepository: userrepo.NewSQLUserRepository(db),
	}
} 