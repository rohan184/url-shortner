package main

//two api
//API 1 -  shorten url
// - store shortened and actual url
// - no auth needed
// req - actual url, timeout(if its there else take 3 years by default)

//res - 201 created,
// shortened url

//API 2 -  redirect user shortened URL -> actual
// original url
// where shortened_url = ?

//db -> mysql
//table -> id, actual_url, shortened_url, timeout, metadata(creation, updation, deleted)

// string generator
// 10char string
//

//https://tinyurl.com/9a9r8yrz

//DB connection - init done
// api -
// service -
// repo -

import (
	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
	"main/database"
	"main/model"
	"main/service"
	"net/http"
)

//type Service struct {
//	db *sql.DB
//}

// wire g

func main() {

	dsn := "user:123456@tcp(127.0.0.1:3306)/auth_db?charset=utf8"
	db, err := database.Conn(dsn)
	if err != nil {
		panic(err)
	}

	service := service.NewService(db)

	// Create a Gin router with default middleware (logger and recovery)
	r := gin.Default()

	// Define a simple GET endpoint
	r.GET("/ping", func(c *gin.Context) {
		// Return JSON response
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	r.POST("api/v1/url/shortener", func(c *gin.Context) {
		// Return JSON response
		var req model.RequestBody
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"err": err,
			})
		}

		resp, err := service.Service(c, req)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"err": err,
			})
		}

		c.JSON(http.StatusCreated, gin.H{
			"response": resp,
		})
	})

	r.GET("url/:name", func(c *gin.Context) {

		key := c.Param("name")
		if key == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"err": "invalid endpoint",
			})
		}

		url, err := service.GetShortedUrl(c, key)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"err": "wrong shortened url",
			})
		}
		c.Redirect(http.StatusFound, url)
		return
	})

	// Start server on port 8080 (default)
	// Server will listen on 0.0.0.0:8080 (localhost:8080 on Windows)
	r.Run()
}
