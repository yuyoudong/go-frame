package  example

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
    
    permissionResources = append(permissionResources, &PermissionResource{
    	ServiceName:    "data-view",
    	Path:           "/api/data-view/v1/form_view",
    	Method:         "GET",
    	PermissionName: "管理逻辑视图",
    	Action:         "读取",
    	Scope:          "全部&本部门",
    })
    
    permissionResources = append(permissionResources, &PermissionResource{
    	ServiceName:    "data-view",
    	Path:           "/api/data-view/v1/form_view/:id",
    	Method:         "POST",
    	PermissionName: "管理逻辑视图",
    	Action:         "管理",
    	Scope:          "全部",
    })
    
    permissionResources = append(permissionResources, &PermissionResource{
    	ServiceName:    "data-view",
    	Path:           "/api/data-view/v1/form_view/:id",
    	Method:         "POST",
    	PermissionName: "管理数据质量",
    	Action:         "管理",
    	Scope:          "全部",
    })
    
}
