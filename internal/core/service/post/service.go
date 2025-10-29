package post

import (
	"blog-api/internal/core/entity"
	postrepo "blog-api/internal/core/repository/post"

	"github.com/gin-gonic/gin"
)

type postService struct {
	repo postrepo.PostRepository
}

func NewPostService(repo postrepo.PostRepository) PostService {
	return &postService{repo: repo}
}

func (ps *postService) GetAllPosts() {
	ps.repo.FindAll()
}

func (ps *postService) GetPostsById(ctx *gin.Context, id string) (entity.Post, error) {
	context := ctx.Request.Context()
	postItem, err := ps.repo.FindById(context, id)

	if err != nil {
		ctx.Error(err)
		return entity.Post{}, err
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

func (ps *postService) UpdatePost(ctx *gin.Context, id string, updateMap map[string]interface{}) (entity.Post, error) {
	context := ctx.Request.Context()

	post, err := ps.repo.Update(context, id, updateMap) 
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