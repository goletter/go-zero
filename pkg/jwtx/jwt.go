package jwtx

import (
	"github.com/golang-jwt/jwt"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/httpx"
	"go-zero/pkg/response"
	"net/http"
)

func GetToken(secretKey string, iat, seconds, uid int64) (string, error) {
	claims := make(jwt.MapClaims)
	claims["exp"] = iat + seconds
	claims["iat"] = iat
	claims["uid"] = uid
	token := jwt.New(jwt.SigningMethodHS256)
	token.Claims = claims
	return token.SignedString([]byte(secretKey))
}

func JwtUnauthorizedResult(w http.ResponseWriter, r *http.Request, err error) {
	resp := &response.JsonResponse{
		Success: false,
		Code:    response.CodeUnauthorized,
		Data:    nil,
		Message: "鉴权失败",
	}
	httpx.OkJson(w, resp)
}

// WithJwtCallback 返回 JWT 鉴权失败回调配置选项
// 使用方式：rest.MustNewServer(c.RestConf, jwtx.WithJwtCallback())
func WithJwtCallback() rest.RunOption {
	return rest.WithUnauthorizedCallback(JwtUnauthorizedResult)
}

// NewServer 创建 REST 服务器，自动配置 JWT 鉴权失败回调
// 使用此函数替代 rest.MustNewServer，可以自动设置 JWT 鉴权回调
// 使用方式：server := rest.MustNewServer(c.RestConf, rest.WithUnauthorizedCallback(jwtx.JwtUnauthorizedResult))
// 或者传入其他选项：server := jwtx.NewServer(c.RestConf, rest.WithCors(), ...)
func NewServer(c rest.RestConf, opts ...rest.RunOption) *rest.Server {
	opts = append([]rest.RunOption{WithJwtCallback()}, opts...)
	return rest.MustNewServer(c, opts...)
}
