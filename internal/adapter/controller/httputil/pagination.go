// Package httputil contains shared HTTP controller helpers.
package httputil

import (
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"
)

func ParsePageQuery(ctx *gin.Context, name string, defaultValue int) (int, error) {
	value, found := ctx.GetQuery(name)
	if !found {
		return defaultValue, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer", name)
	}
	return parsed, nil
}
