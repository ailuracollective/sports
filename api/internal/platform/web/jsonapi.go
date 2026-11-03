package web

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/manyminds/api2go/jsonapi"
)

// JSONAPI writes data as a JSON:API document with the given status code.
// Resources must implement jsonapi.MarshalIdentifier (and EntityNamer when the
// default pluralized type is not the desired one).
func JSONAPI(c *gin.Context, status int, data any) {
	body, err := jsonapi.Marshal(data)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"errors": []gin.H{{"status": "500", "title": "Internal Server Error"}},
		})
		return
	}

	c.Data(status, "application/vnd.api+json", body)
}
