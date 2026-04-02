package handlers

import (
	"math"
	"strconv"

	"github.com/gin-gonic/gin"
)

const (
	defaultPage     = 1
	defaultPageSize = 10
	maxPageSize     = 50
)

func getPaginationParams(ctx *gin.Context) (int, int, int) {
	page := defaultPage
	pageSize := defaultPageSize

	if rawPage := ctx.Query("page"); rawPage != "" {
		if parsedPage, err := strconv.Atoi(rawPage); err == nil && parsedPage > 0 {
			page = parsedPage
		}
	}

	if rawPageSize := ctx.Query("pageSize"); rawPageSize != "" {
		if parsedPageSize, err := strconv.Atoi(rawPageSize); err == nil && parsedPageSize > 0 {
			if parsedPageSize > maxPageSize {
				pageSize = maxPageSize
			} else {
				pageSize = parsedPageSize
			}
		}
	}

	offset := (page - 1) * pageSize
	return page, pageSize, offset
}

func newPaginationMeta(page, pageSize int, total int64) gin.H {
	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))
	if totalPages == 0 {
		totalPages = 1
	}

	return gin.H{
		"page":       page,
		"pageSize":   pageSize,
		"total":      total,
		"totalPages": totalPages,
	}
}