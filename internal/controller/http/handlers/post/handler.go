package post

import (
	"blog-api/internal/core/dto"
	"blog-api/internal/core/entity"
	"blog-api/internal/core/service/post"
	"blog-api/internal/core/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)


type PostHandler struct {
	service post.PostService 
}



func NewPostHandler(service post.PostService) *PostHandler {
	return &PostHandler{
		service: service,
	}
}



func (ph *PostHandler) GetAllPost(ctx *gin.Context) {
	var params dto.GetPostQuery 
	if err := ctx.ShouldBindQuery(&params); err != nil {
		ctx.JSON(http.StatusBadRequest,entity.Response{
			Error: utils.WrapError(err, "handler: bind query failed").Error(),
		})
		return
	}

	if err := params.Validate(); err != nil {
		ctx.JSON(http.StatusBadRequest,entity.Response{
			Error: utils.WrapError(err, "handler: validate query failed").Error(),
		})
		return
	}

	posts, totalCount, totalPages, err := ph.service.GetAllPosts(params.Search, params.Sort, params.Order, params.Limit, params.Page, params.From, params.To, params.PublishDate)
	 if err != nil {
        ctx.JSON(http.StatusInternalServerError,entity.Response{
			Error: utils.WrapError(err, "handler: get all posts failed").Error(),
		})
        return
    }

	data :=  entity.PagedResponse{
        Data:        posts,
        Page:         params.Page,
        Limit:       params.Limit,
        TotalCount:  totalCount,
        TotalPages:  totalPages,
    }

	utils.ResponseSuccess(ctx, http.StatusOK, "Get posts success", data)
	


}

func (ph *PostHandler) GetPostById(ctx *gin.Context) {
	var params dto.GetPostByIdParams
	if err := ctx.ShouldBindUri(&params); err != nil {
		ctx.JSON(http.StatusBadRequest, entity.Response{
			Error: utils.WrapError(err, "handler: bind uri failed").Error(),
		})
		return
	}

	if err := params.Validate(); err != nil {
		ctx.JSON(http.StatusBadRequest, entity.Response{
			Error: utils.WrapError(err, "handler: validate uri failed").Error(),
		})
		return
	}
	
	
	
	postItem, err := ph.service.GetPostsById(ctx, params.ID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, entity.Response{
			Error: utils.WrapError(err, "handler: get post by id failed").Error(),
		})
		return
	}

	utils.ResponseSuccess(ctx, http.StatusOK, "get post succes", postItem)
}

func (ph *PostHandler) CreatePost(ctx *gin.Context) {
	var input dto.CreatePostInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, entity.Response{
			Error: utils.WrapError(err, "handler: bind json failed").Error(),
		})
	}

	if err := input.Validate(); err != nil {
		ctx.JSON(http.StatusBadRequest, entity.Response{
			Error: utils.WrapError(err, "handler: validate uri failed").Error(),
		})
		return
	}

	post := input.MapCreateInputToEntity()

	createdPost, err := ph.service.CreatePost(ctx, post)

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, entity.Response{
			Error: utils.WrapError(err, "handler: create post failed").Error(),
		})
		return
	}

	postDTO := dto.MapPostToDTO(createdPost)

	utils.ResponseSuccess(ctx, http.StatusCreated, "create post success", postDTO)
}



func (ph *PostHandler) UpdatePost(ctx *gin.Context) {
	var req dto.UpdatePostRequest
	if err := ctx.ShouldBindUri(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, entity.Response{
			Error: utils.WrapError(err, "handler: bind uri failed").Error(),
		})
		return
	}

	
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, entity.Response{
			Error: utils.WrapError(err, "handler: bind json failed").Error(),
		})
	}

	if err := req.Validate(); err != nil {
		ctx.JSON(http.StatusBadRequest, entity.Response{
			Error: utils.WrapError(err, "handler: validate failed").Error(),
		})
		return
	}

	updatedPost, err := ph.service.UpdatePost(ctx, req)


	if err != nil {
		ctx.JSON(http.StatusInternalServerError, entity.Response{
			Error: utils.WrapError(err, "handler: update post failed").Error(),
		})
		return
	}

	postDTO := dto.MapPostToDTO(updatedPost)


	utils.ResponseSuccess(ctx, http.StatusCreated, "update post success", postDTO)

}


func (ph *PostHandler)  DeletePost(ctx *gin.Context) {
	var params dto.GetPostByIdParams
	if err := ctx.ShouldBindUri(&params); err != nil {
		ctx.JSON(http.StatusBadRequest, entity.Response{
			Error: utils.WrapError(err, "handler: bind uri failed").Error(),
		})
		return
	}

	if err := params.Validate(); err != nil {
		ctx.JSON(http.StatusBadRequest, entity.Response{
			Error: utils.WrapError(err, "handler: validate uri failed").Error(),
		})
		return
	}
	

	err := ph.service.DeletePost(ctx, params.ID) 

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, entity.Response{
			Error: utils.WrapError(err, "handler: delete post failed").Error(),
		})
		return
	}
	utils.ResponseSuccess(ctx, http.StatusNoContent, "delete post success",  entity.Response{})
}