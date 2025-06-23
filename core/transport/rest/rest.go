package rest

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

func RegisterALLToInternal(engine *gin.Engine, routesInfo gin.RoutesInfo) {
	for _, route := range routesInfo {
		path := insertString(route.Path, "/internal", 4)
		switch route.Method {
		case http.MethodGet:
			engine.GET(path, route.HandlerFunc)
		case http.MethodPost:
			engine.POST(path, route.HandlerFunc)
		case http.MethodPut:
			engine.PUT(path, route.HandlerFunc)
		case http.MethodPatch:
			engine.PATCH(path, route.HandlerFunc)
		case http.MethodDelete:
			engine.DELETE(path, route.HandlerFunc)
		}
	}
}
func insertString(original, insertion string, index int) string {
	if index < 0 || index > len(original) {
		return original
	}
	return original[:index] + insertion + original[index:]
}
