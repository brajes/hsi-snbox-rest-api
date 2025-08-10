package user

import (
	"net/http"
	"strconv"

	"github.com/brajes/hsi-snbox-rest-api/handler/user/request"
	"github.com/brajes/hsi-snbox-rest-api/handler/user/response"
	"github.com/brajes/hsi-snbox-rest-api/service/user"
	"github.com/brajes/hsi-snbox-rest-api/service/user/model"
	"github.com/labstack/echo/v4"
)

type Handler struct {
	UserService user.Service
}

func NewHandler(userService user.Service) *Handler {
	return &Handler{userService}
}

func (h *Handler) RegisterPath(e *echo.Group) {
	e.POST("/users", h.CreateUser)
	e.GET("/users", h.GetAllUsers)
	e.PUT("/users/:id", h.UpdateUser)
}

func (h *Handler) CreateUser(c echo.Context) error {
	var userInput request.UserInput
	if err := c.Bind(&userInput); err != nil {
		return c.JSON(400, map[string]string{"error": "Invalid input"})
	}

	newUser := model.User{
		Fullname: userInput.Fullname,
		Email:    userInput.Email,
	}

	if err := h.UserService.CreateUser(newUser); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to create user"})
	}

	return nil
}

func (h *Handler) GetAllUsers(c echo.Context) error {
	users, err := h.UserService.GetAllUsers()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to retrieve user"})
	}

	if len(users) == 0 {
		return c.JSON(http.StatusNoContent, nil)
	}

	var userList []response.User
	for _, item := range users {
		userList = append(userList, response.User{
			ID:       item.ID,
			Fullname: item.Fullname,
			Email:    item.Email,
		})
	}

	return c.JSON(200, userList)
}

func (h *Handler) UpdateUser(c echo.Context) error {

	var userInput request.UserInput
	if err := c.Bind(&userInput); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Invalid params"})
	}
	users, _ := h.UserService.GetAllUsers()
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	for i := 0; i < len(users); i++ {
		if users[i].ID == id {
			userModel := &users[i]
			userModel.Fullname = userInput.Fullname
			userModel.Email = userInput.Email
			break
		}
	}

	return nil
}
