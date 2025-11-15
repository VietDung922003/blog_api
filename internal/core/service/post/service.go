package post

import (
	"blog-api/internal/core/dto"
	"blog-api/internal/core/entity"
	postrepo "blog-api/internal/core/repository/post"
	"math"
	"time"

	"github.com/gin-gonic/gin"
)

type postService struct {
	repo postrepo.PostRepository
}

func NewPostService(repo postrepo.PostRepository) PostService {
	return &postService{repo: repo}
}

func (ps *postService) GetAllPosts(search, sort, order string, limit, page int, fromStr, toStr, publishDateStr string) ([]dto.PostWithUserDTO, int64, int, error) {
	var from, to, publishDate *time.Time

	layout := "2006-01-02"

	if fromStr != "" {
		if t, err := time.Parse(layout, fromStr); err == nil {
			from = &t
		}
	}

	if toStr != "" {
		if t, err := time.Parse(layout, toStr); err == nil {
			to = &t 
		}
	}

	if publishDateStr != "" {
		if t, err := time.Parse(layout, publishDateStr); err == nil {
			publishDate = &t 
		}
	}

	if limit <= 0 {
		limit = 10
	}

	if page <= 0 {
		page = 1
	}

	offset := (page - 1) * limit

	posts, totalCount, err := ps.repo.FindAll(search, sort, order, limit, offset, from, to, publishDate)
	if err != nil {
		return nil, 0, 0, err
	}
	totalPages := int(math.Ceil(float64(totalCount) / float64(limit)))
	
	return  posts, totalCount, totalPages, nil
}

func (ps *postService) GetPostsById(ctx *gin.Context, id string) (dto.PostWithUserDTO, error) {
	context := ctx.Request.Context()
	postItem, err := ps.repo.FindById(context, id)

	if err != nil {
		ctx.Error(err)
		return dto.PostWithUserDTO{}, err
	}
	return postItem, nil
}

func (ps *postService) CreatePost(ctx *gin.Context, post entity.Post) (entity.Post, error) {
	context := ctx.Request.Context()
	createdPost, err := ps.repo.Create(context, post)

	if err != nil {
		ctx.Error(err)
		return entity.Post{}, err
	}
	return createdPost, nil
}

func (ps *postService) UpdatePost(ctx *gin.Context, input dto.UpdatePostRequest) (entity.Post, error) {
	context := ctx.Request.Context()

	updateMap := input.ToUpdateMap()

	post, err := ps.repo.Update(context, input.ID ,updateMap) 
	if err != nil {
		ctx.Error(err)
		return entity.Post{}, err
	}
	return post, nil
}

func (ps *postService) DeletePost(ctx *gin.Context, id string) error {
	context := ctx.Request.Context()

	err := ps.repo.Delete(context, id)
	if err != nil {
		ctx.Error(err)
		return err
	}
	return nil
}