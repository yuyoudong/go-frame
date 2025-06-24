package  {{ .PackageName}}

import (
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/transport/rest/ginx"
	"github.com/gin-gonic/gin"
)


var permissionResources []*PermissionResource

type PermissionResource struct {
	ServiceName    string `json:"service_name"`
	Path           string `json:"path"`
	Method         string `json:"method"`
	Action         string `json:"action"`
	PermissionName string `json:"permission_name"`
	Scope          string `json:"scope"`
}

func ServiceAC(rs []*PermissionResource) gin.HandlerFunc {
	return func(c *gin.Context) {
		ginx.ResOKJson(c, rs)
	}
}

func init(){
    {{ range .Annos }}
    permissionResources = append(permissionResources, &PermissionResource{
    	ServiceName:    "{{- .ServiceName}}",
    	Path:           "{{- .Path}}",
    	Method:         "{{- .Method}}",
    	PermissionName: "{{- .PermissionName}}",
    	Action:         "{{- .Action}}",
    	Scope:          "{{- .Scope}}",
    })
    {{ end}}
}
