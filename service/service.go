package service

import (
	"crypto/rand"
	"errors"
	"github.com/gin-gonic/gin"
	"main/database"
	"main/model"
)

// take url
// generate shortedned url
// store in db

type Service struct {
	db database.Database
}

const URL = "url/"

func NewService(db database.Database) *Service {
	return &Service{db: db}
}

func (Service Service) Service(c *gin.Context, req model.RequestBody) (model.ResponseBody, error) {

	if req.URL != "" {
		genratedParam := generateUrl()
		c.Request.Context()
		resp, err := Service.db.Store(c.Request.Context(), model.Model{
			Url:          req.URL,
			ShortenedUrl: URL + genratedParam,
		})
		if err != nil {
			return model.ResponseBody{}, err
		}

		if resp == nil {
			return model.ResponseBody{}, err
		}

		return model.ResponseBody{
			ID:  resp.ID,
			URL: resp.ShortenedUrl,
		}, nil
	}

	return model.ResponseBody{}, errors.New("url is empty")
}

func generateUrl() string {
	return rand.Text()
}

func (Service Service) GetShortedUrl(c *gin.Context, url string) (string, error) {
	shortendUrl := URL + url
	actualUrl, err := Service.db.GetByShortenedUrl(c.Request.Context(), shortendUrl)
	if err != nil {
		return "", err
	}

	if actualUrl != "" {
		return actualUrl, nil
	}

	return "", err
}
