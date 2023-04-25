package agerrors_test

import (
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/errorx/agcodes"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/errorx/agerrors"
	"fmt"
)

func ExampleNewCode() {

	err := agerrors.NewCode(
		//agcodes.New("10000", "", "", "", nil, ""),
		agcodes.CodeInvalidParameter,
		"My Error")

	fmt.Println(err.Error())
	fmt.Println(agerrors.Code(err))
	//Output:
	//My Error
	//Public.InvalidParameter:调用服务 [serviceName] 接口 [interfaceName] 参数值 [params] 校验不通过。

}
