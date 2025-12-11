package response

import (
	"fmt"
	"github.com/zeromicro/go-zero/rest/httpx"
	"go-zero/pkg/xerr"
	"net/http"
)

type Body struct {
	Code int    `json:"code"`
	Data any    `json:"data"`
	Msg  string `json:"msg"`
}

func Response(r *http.Request, w http.ResponseWriter, res any, err error) {
	if err != nil {
		body := Body{
			Code: 10086,
			Data: nil,
			Msg:  "错误",
		}
		httpx.WriteJson(w, http.StatusOK, body)
		return
	}
	body := Body{
		Code: 0,
		Data: res,
		Msg:  "成功",
	}
	httpx.WriteJson(w, http.StatusOK, body)
}

// ParamErrorResult http 参数错误返回
func ParamErrorResult(r *http.Request, w http.ResponseWriter, err error) {
	errMsg := fmt.Sprintf("%s ,%s", xerr.MapErrMsg(xerr.REUQEST_PARAM_ERROR), err.Error())
	httpx.WriteJson(w, http.StatusBadRequest, JsonResponse{
		Code:    Code(xerr.REUQEST_PARAM_ERROR),
		Message: errMsg,
	})
}
