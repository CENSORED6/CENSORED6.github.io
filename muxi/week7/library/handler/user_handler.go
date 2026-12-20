package handler

import (
	"errors"
	"net/http"
	"strconv"

	"library/model"
	"library/response"
	"library/service"

	"github.com/gin-gonic/gin"
)

type Userhandler struct {
	repo *service.Userservice
}

func NewUserhandler(repo *service.Userservice) *Userhandler {
	return &Userhandler{
		repo: repo,
	}
}

type UserRequest struct {
	Username string `json:"username" binding:"required"`
	Name     string `json:"name" binding:"required"`
	Password string `json:"password" binding:"required"`
}
type UpdateUserRequest struct {
	Name     string `json:"name" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// POST /users
func (r *Userhandler) CreatNewUser(c *gin.Context) {
	var req UserRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Some words are wrong")
		return
	}

	user, err := r.repo.CreatUser(req.Username, req.Name, req.Password)
	if err != nil {
		response.BadRequest(c, "CreatUser wrong")
		return
	}

	response.Created(c, "Creat user successfully", user)
}

func (r *Userhandler) FindAllUsers(c *gin.Context) {
	users, err := r.repo.FindAllUsers()
	if err != nil {
		response.BadRequest(c, "FindAllUsers wrong")
		return
	}
	response.Success(c, "Find all Users successfully", users)
}

func (r *Userhandler) Findbyiduser(c *gin.Context) {

	ids := c.Param("id")

	id, err := strconv.ParseUint(
		ids,
		10,
		strconv.IntSize,
	)

	if err != nil || id == 0 {
		response.BadRequest(c, "ID is wrong")
		return
	}

	user, err := r.repo.Findbyiduser(uint(id))
	if errors.Is(err, service.ErrUserNotFound) {
		response.Fail(c, http.StatusNotFound, "user is not found")
		return
	}
	if err != nil {
		response.BadRequest(c, "Error with the user")
		return
	}
	response.Success(c, "Found user successfully", user)

}

func (r *Userhandler) Findbyusername(c *gin.Context) {
	username := c.Query("username")
	if username == "" {
		response.Fail(c, http.StatusNotFound, "Username can not empty")
		return
	}

	user, err := r.repo.Findbyusername(username)

	if errors.Is(err, service.ErrUserNotFound) {
		response.Fail(c, http.StatusNotFound, "user is not found")
		return
	}
	if err != nil {
		response.BadRequest(c, "Error with the user")
		return
	}
	response.Success(c, "Found user successfully", user)
}

func (r *Userhandler) Updateuser(c *gin.Context) {
	var req UpdateUserRequest

	Id, err := strconv.ParseUint(
		c.Param("id"),
		10,
		strconv.IntSize,
	)
	if err != nil || Id == 0 {
		response.BadRequest(c, "ID is wrong")
		return
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Some words are wrong")
		return
	}

	user, err := r.repo.Updateuser(uint(Id), req.Name, req.Password)
	if err != nil {
		response.BadRequest(c, "Update user wrong")
		return
	}
	response.Success(c, "Update user successfully", user)
}

func (r *Userhandler) UpadateStatus(c *gin.Context) {
	Id, err := strconv.ParseUint(
		c.Param("id"),
		10,
		strconv.IntSize,
	)
	if err != nil || Id == 0 {
		response.BadRequest(c, "ID is wrong")
		return
	}

	status := c.Query("status")
	if status == "" {
		response.BadRequest(c, "status can't empty")
	}
	if status != "active" {
		if status != "disabled" {
			response.BadRequest(c, "status is wrong")
		}
	}

	err = r.repo.UpdateStatus(uint(Id), model.UserStatus(status))
	if err != nil {
		response.BadRequest(c, "Update fail")
		return
	}

	response.Success(c, "Update successfully", status)

}
