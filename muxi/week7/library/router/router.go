package router

import (
	"library/handler"
	"library/repository"
	"library/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Setup(db *gorm.DB) *gin.Engine {
	r := gin.Default()
	r.GET("/welcome", handler.Welcome)
	//初始化
	book_repository := repository.NewBookrepository(db)
	book_service := service.NewBookservice(book_repository)
	book_handler := handler.NewBookhandler(book_service)

	user_repository := repository.NewUserrepository(db)
	user_service := service.NewUserservice(user_repository)
	user_handler := handler.NewUserhandler(user_service)

	//图书路由  /books
	books := r.Group("/books")

	books.POST("", book_handler.CreatNewBook)     //	/books
	books.GET("", book_handler.FindAllBooks)      //    /books
	books.GET("/id/:id", book_handler.Findbyid)   //   /books/id/1
	books.GET("/title", book_handler.Findbytitle) //  /books/title?title=XXX
	books.PUT("/:id", book_handler.Upadate)       //  /books/1

	books.GET("/search", book_handler.Searchbytitle) //books/search?title=

	books.DELETE("/:id", book_handler.Delete) //  /books/1

	//用户路由 /users

	users := r.Group("/users")

	users.POST("", user_handler.CreatNewUser)
	users.GET("", user_handler.FindAllUsers)
	users.GET("/id/:id", user_handler.Findbyiduser)
	users.GET("/username", user_handler.Findbyusername)
	users.PUT("/:id", user_handler.Updateuser)
	users.PUT("/change/:id", user_handler.UpadateStatus)

	return r
}
