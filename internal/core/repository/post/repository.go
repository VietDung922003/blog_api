package postrepo

import (
	"blog-api/internal/core/dto"
	"blog-api/internal/core/entity"
	"context"
	"strings"
	"time"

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

func (ur *SQLPostRepository) FindAll(search string, sort string, order string, limit int, offset int, from *time.Time, to *time.Time, publishDate *time.Time)  ([]dto.PostWithUserDTO,int64 ,error){
	var posts []dto.PostWithUserDTO
	var total int64
	query := ur.db.Model(&entity.Post{}).Select(`posts.id,
			posts.title,
			posts.content,
			posts.publish_date,
			posts.user_id, 
			users.name as user_name,
			users.email as user_email
		`).Joins("JOIN users ON users.id = posts.user_id")
	if search != "" {
		query.Where("title LIKE ?","%"+search+"%")
	}

	if publishDate != nil {
		query.Where("DATE(publish_date) = ?", publishDate)
	} else {
		if(from != nil) {
			query.Where("DATE(publish_date) >= ?", from)
		}
		if (to != nil) {
			query.Where("DATE(publish_date) <= ?", to)
		}
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	sortCol := strings.ToLower(sort)
	if sortCol != "publish_date" && sortCol != "from" && sortCol != "to" {
		sortCol = "publish_date"
	}
	order = strings.ToUpper(order)
	if order != "ASC" && order != "DESC" {
        order = "DESC"
    }

	query = query.Order(sortCol + " " + order)

	query = query.Limit(limit).Offset(offset)

	if err := query.Scan(&posts).Error; err != nil {
        return nil, 0, err
    }

    return posts, total, nil
}

func (ur *SQLPostRepository) FindById(ctx context.Context, id string) (dto.PostWithUserDTO, error) {
	var post dto.PostWithUserDTO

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
		Where("posts.id = ?", id).
		Scan(&post).Error;  
	if err != nil {
		return dto.PostWithUserDTO{}, err
	}
	return post, nil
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