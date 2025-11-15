package user

import (
	"blog-api/internal/core/dto"
	"blog-api/internal/core/entity"
	"blog-api/internal/core/service/user"
	"blog-api/internal/core/utils"
	"net/http"

	"github.com/gin-gonic/gin"
) 

type UserHandler struct {
	service user.UserService
}

func NewUserHandler(service user.UserService) *UserHandler {
	return &UserHandler{
		service: service,
	}
} 

func (uh *UserHandler) GetAllUser(ctx *gin.Context) {}
func (uh *UserHandler) GetUserById(ctx *gin.Context) {}

func (uh *UserHandler) GetUserPosts(ctx *gin.Context) {
	var params dto.GetUserPostsRequest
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

	posts, err := uh.service.GetUserPosts(ctx, params.UserId)

	if err != nil {
		ctx.JSON(500, entity.Response{
			Error: utils.WrapError(err, "handler: Not any posts").Error(),
		})
		return
	}
	
	utils.ResponseSuccess(ctx, http.StatusOK, "Get all posts of user", posts)

}
func (uh *UserHandler) CreateUser(ctx *gin.Context) {
	var input dto.CreateUserInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(400, entity.Response{
		Error: utils.WrapError(err, "handler: bind json failed").Error(),
		})
	}

	if err := input.Validate(); err != nil {
		ctx.JSON(400, entity.Response{
			Error: utils.WrapError(err, "handler: validate input failed").Error(),
		})
		return
	}

	user := input.MapCreateInputToEntity()
	createdUser, err := uh.service.CreateUser(ctx ,user)

	if err != nil {
		ctx.JSON(500, entity.Response{
			Error: utils.WrapError(err, "handler: create user failed").Error(),
		})
		return
	}

	userDTO := dto.MapUserToDTO(createdUser)

	ctx.JSON(http.StatusCreated, userDTO)
}
func (uh *UserHandler) UpdateUser(ctx *gin.Context) {}
func (uh *UserHandler) DeleteUser(ctx *gin.Context) {}

