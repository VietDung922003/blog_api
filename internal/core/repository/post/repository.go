package postrepo

import (
	"blog-api/internal/core/entity"
	"context"

	"gorm.io/gorm"
)

type SQLPostRepository struct {
	db *gorm.DB
}

func NewSQLPostRepository(db *gorm.DB) PostRepository {
	return &SQLPostRepository{
		db:db,
	}
}

func (ur *SQLPostRepository) FindAll()  ([]entity.Post, error){
	var posts []entity.Post
	result := ur.db.Find(&posts)
	return posts, result.Error
}

func (ur *SQLPostRepository) FindById(ctx context.Context, id string) (entity.Post, error) {
	res, err := gorm.G[entity.Post](ur.db).Where("id = ?", id).First(ctx);  
	if err != nil {
		return entity.Post{}, err
	}
	return res, nil
}

func (ur *SQLPostRepository) Create(ctx context.Context ,post entity.Post) (entity.Post, error){
	if err := gorm.G[entity.Post](ur.db).Create(ctx, &post); err != nil {
		return entity.Post{}, err
	}
	return post, nil
}

func (ur *SQLPostRepository) Update(ctx context.Context,id string, updateMap map[string]interface{}) (entity.Post, error) {
	rows := ur.db.WithContext(ctx).Model(&entity.Post{}).Where("id = ?", id).Updates(updateMap)

	if rows.Error != nil {
		return entity.Post{}, rows.Error
	}
	if rows.RowsAffected == 0 {
		return entity.Post{}, gorm.ErrRecordNotFound
	}

	post, err := gorm.G[entity.Post](ur.db).Where("id = ?", id).First(ctx)
	if err != nil {
		return entity.Post{}, err
	}
	return post, nil
}

func (ur *SQLPostRepository) Delete(ctx context.Context, id string) error {
	_, err := gorm.G[entity.Post](ur.db).Where("id = ?", id).Delete(ctx)
	return err
}