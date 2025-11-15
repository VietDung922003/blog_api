package user

import (
	"blog-api/internal/core/dto"
	"blog-api/internal/core/entity"
	userrepo "blog-api/internal/core/repository/user"
	"errors"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type userService struct {
	repo userrepo.UserRepository
}

func NewUserService(repo userrepo.UserRepository) UserService {
	return &userService {
		repo: repo,
	}
}

func (us *userService) GetAllUser() {

}

func (us *userService) GetUserById() {

}

func (us *userService)	GetUserPosts(ctx *gin.Context, userId string) ([]dto.PostWithUserDTO, error) {
	posts, err := us.repo.FindPostsOfUser(ctx, userId)
	if err != nil {
		return nil, err
	}
	return posts, nil
}

func (us *userService) CreateUser(ctx *gin.Context, user entity.User) (entity.User, error) {
	context := ctx.Request.Context()

	exist, _ := us.repo.FindByEmail(context, user.Email)

	if exist.Id != "" { 
		return entity.User{}, errors.New("email đã tồn tại")
	}

	hased, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)

	if err != nil {
		ctx.Error(err)
		return entity.User{}, err
	}

	user.Password = string(hased)

	createdUser, err := us.repo.Create(context, user)

	if err	!= nil {
		ctx.Error(err)
		return entity.User{}, err
	}

	return createdUser, nil
}

func (us *userService) UpdateUser() {

}

func (us *userService) DeleteUser() {

}