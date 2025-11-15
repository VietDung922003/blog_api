package userrepo

import (
	"blog-api/internal/core/dto"
	"blog-api/internal/core/entity"
	"context"

	"gorm.io/gorm"
)

type SQLUserRepository struct {
	db *gorm.DB
}

func NewSQLUserRepository(db *gorm.DB) UserRepository {
	return &SQLUserRepository{
		db: db,
	}
}

func (ur *SQLUserRepository) FindAll() {

}

func (ur *SQLUserRepository) FindById() {

}

func (ur *SQLUserRepository) FindPostsOfUser(ctx context.Context, id string) ([]dto.PostWithUserDTO, error) {
	var posts []dto.PostWithUserDTO

	err := ur.db.Table("posts").
		Select(`
			posts.id,
			posts.title,
			posts.content,
			posts.publish_date,
			posts.user_id,
			users.name as user_name,
			users.email as user_email
		`).
		Joins("JOIN users ON users.id = posts.user_id").
		Where("posts.user_id = ?", id).
		Order("posts.publish_date DESC").
		Scan(&posts).Error

	if err != nil {
		return nil, err
	}
	return posts, nil
}


func (ur *SQLUserRepository) Create(ctx context.Context ,user entity.User) (entity.User, error) {
	if err := gorm.G[entity.User](ur.db).Create(ctx, &user); err != nil {
		return entity.User{}, err
	}
	return user, nil
}

func (ur *SQLUserRepository) Update() {

}

func (ur *SQLUserRepository) Delete() {
	
}

func	(ur *SQLUserRepository) FindByEmail(ctx context.Context, email string) (entity.User, error) {
	user, err := gorm.G[entity.User](ur.db).Where("email = ?", email).First(ctx)

	if err	!= nil {
		return entity.User{}, err
	}
	return user, nil
}