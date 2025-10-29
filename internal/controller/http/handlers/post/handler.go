package post

import (
	"blog-api/internal/core/dto"
	"blog-api/internal/core/service/post"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type PostHandler struct {
	service post.PostService 
}



func NewPostHandler(service post.PostService) *PostHandler {
	return &PostHandler{
		service: service,
	}
}

type GetPostByIdParams struct {
	ID string `uri:"id" binding:"uuid"`
}

func (ph *PostHandler) GetPostById(ctx *gin.Context) {
	var params GetPostByIdParams
	if err := ctx.ShouldBindUri(&params); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	postId, err := uuid.Parse(params.ID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	postItem, err := ph.service.GetPostsById(ctx, postId.String())
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	postDTO := dto.MapPostToDTO(postItem)

	ctx.JSON(http.StatusOK, postDTO)
}

func (ph *PostHandler) CreatePost(ctx *gin.Context) {
	var input dto.CreatePostInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}
	post := input.MapCreateInputToEntity()

	createdPost, err := ph.service.CreatePost(ctx, post)

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	postDTO := dto.MapPostToDTO(createdPost)

	ctx.JSON(http.StatusCreated, postDTO)
}



func (ph *PostHandler) UpdatePost(ctx *gin.Context) {
	var params GetPostByIdParams
	if err := ctx.ShouldBindUri(&params); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	postId, err := uuid.Parse(params.ID)
	
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var input dto.UpdatePostInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}

	updateMap := make(map[string]interface{})
	if input.Title != nil {
		updateMap["title"] = *input.Title
	}
	if input.Content != nil {
		updateMap["content"] = *input.Content
	}

	updatedPost, err := ph.service.UpdatePost(ctx, postId.String(), updateMap)

	//updatedPost, err := ph.service.CreatePost(ctx, post)

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	postDTO := dto.MapPostToDTO(updatedPost)


	ctx.JSON(http.StatusCreated, postDTO)

}


func (ph *PostHandler)  DeletePost(ctx *gin.Context) {
	var params GetPostByIdParams
	if err := ctx.ShouldBindUri(&params); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	postId, err := uuid.Parse(params.ID)
	
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	err = ph.service.DeletePost(ctx, postId.String()) 

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusNoContent, nil)
}