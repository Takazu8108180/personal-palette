package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/takazu8108180/personal-palette/backend/adapter/web/model"
	"github.com/takazu8108180/personal-palette/backend/adapter/web/presenter"
	"github.com/takazu8108180/personal-palette/backend/domain"
	"github.com/takazu8108180/personal-palette/backend/usecase"
	"github.com/takazu8108180/personal-palette/backend/usecase/request"
)

var _ ContentController = (*ContentControllerImpl)(nil)

type ContentController interface {
	Create(c *gin.Context)
	List(c *gin.Context)
	GetByID(c *gin.Context)
	Update(c *gin.Context)
	Delete(c *gin.Context)
}

type ContentControllerImpl struct {
	usecase   usecase.ContentUsecase
	presenter presenter.ContentPresenter
}

func NewContentController(u usecase.ContentUsecase, p presenter.ContentPresenter) ContentController {
	return &ContentControllerImpl{
		usecase:   u,
		presenter: p,
	}
}

func (c *ContentControllerImpl) Create(ctx *gin.Context) {
	var requestData model.ContentCreateRequestData
	if err := ctx.ShouldBindJSON(&requestData); err != nil {
		c.presenter.PresentError(ctx, http.StatusBadRequest, "Invalid request data")
		return
	}

	usecaseInput := &request.ContentCreateInput{
		Title:  requestData.Title,
		Genre:  requestData.Genre,
		Review: requestData.Review,
		Notes:  requestData.Notes,
		Tag:    requestData.Tag,
		Score:  requestData.Score,
	}

	outputData, err := c.usecase.Create(ctx, usecaseInput)
	if err != nil {
		c.presenter.PresentError(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	c.presenter.Create(ctx, outputData)
}

func (c *ContentControllerImpl) List(ctx *gin.Context) {
	outputData, err := c.usecase.List(ctx)
	if err != nil {
		c.presenter.PresentError(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	c.presenter.List(ctx, outputData)
}

func (c *ContentControllerImpl) GetByID(ctx *gin.Context) {
	id := ctx.Param("id")
	outputData, err := c.usecase.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			c.presenter.PresentError(ctx, http.StatusNotFound, "content not found")
			return
		}
		c.presenter.PresentError(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	c.presenter.GetByID(ctx, outputData)
}

func (c *ContentControllerImpl) Update(ctx *gin.Context) {
	var requestData model.ContentUpdateRequestData
	if err := ctx.ShouldBindJSON(&requestData); err != nil {
		c.presenter.PresentError(ctx, http.StatusBadRequest, "Invalid request data")
		return
	}

	usecaseInput := &request.ContentUpdateInput{
		ID:     ctx.Param("id"),
		Title:  requestData.Title,
		Genre:  requestData.Genre,
		Review: requestData.Review,
		Notes:  requestData.Notes,
		Tag:    requestData.Tag,
		Score:  requestData.Score,
	}

	outputData, err := c.usecase.Update(ctx, usecaseInput)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			c.presenter.PresentError(ctx, http.StatusNotFound, "content not found")
			return
		}
		c.presenter.PresentError(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	c.presenter.Update(ctx, outputData)
}

func (c *ContentControllerImpl) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	err := c.usecase.Delete(ctx, id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			c.presenter.PresentError(ctx, http.StatusNotFound, "content not found")
			return
		}
		c.presenter.PresentError(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	c.presenter.Delete(ctx)
}
