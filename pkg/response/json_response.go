package response

import (
	"context"
	"go-zero/model"
	"go-zero/pkg/pagination"
	"net/http"
	"reflect"

	"github.com/zeromicro/go-zero/rest/httpx"
)

type Code int

type JsonResponse struct {
	Success    bool                `json:"success"`
	Code       Code                `json:"code"`
	Data       any                 `json:"data,omitempty"`
	Cursor     *pagination.Cursor  `json:"cursor,omitempty"`
	Total      int64               `json:"total,omitempty"`
	Message    string              `json:"message"`
	Errors     map[string][]string `json:"errors,omitempty"`
	StatusCode int                 `json:"-"`
}

const (
	CodeOK                    Code = 200001
	CodeBadRequest            Code = 400001
	CodeUnauthorized          Code = 401001
	CodeAccessDenied          Code = 403001
	CodeNotFound              Code = 404001
	CodeModelNotFound         Code = 404002
	CodeParameterError        Code = 422001
	CodeTooManyAttemptsCode   Code = 429001
	CodeSystemError           Code = 500001
	CodeSystemUnavailableCode Code = 500002
)

// Json 统一输出
// 支持调用方式：
// 1. Json(ctx, w, res, err) - handler 层：自动从 res 提取字段映射到 JsonResponse，支持错误处理，写入 ResponseWriter
// 2. Json(ctx, w, params...) - handler 层：返回 JsonResponse 格式，原有功能，写入 ResponseWriter
// 3. Json(ctx, data, total) - logic 层：直接返回 *JsonResponse（不需要 ResponseWriter）
func Json(ctx context.Context, params ...any) *JsonResponse {
	// 检测第一个参数是否是 ResponseWriter
	if len(params) > 0 {
		if w, ok := params[0].(http.ResponseWriter); ok {
			// 这是 handler 层的调用方式，需要写入 ResponseWriter
			return jsonToWriter(ctx, w, params[1:]...)
		}
	}

	// 这是 logic 层的调用方式，直接返回 JsonResponse
	return NewJsonResponse(ctx, params...)
}

// jsonToWriter 将 JsonResponse 写入 ResponseWriter（handler 层使用）
func jsonToWriter(ctx context.Context, w http.ResponseWriter, params ...any) *JsonResponse {
	// 检测是否是 res, err 风格的调用：2个参数，第二个是 error
	if len(params) == 2 {
		if err, ok := params[1].(error); ok {
			// 错误处理
			if err != nil {
				r := &JsonResponse{
					Success: false,
					Code:    CodeSystemError,
					Data:    nil,
					Message: "错误",
				}
				httpx.OkJson(w, r)
				return r
			}

			// 从 res 提取字段并映射到 JsonResponse
			r := extractFieldsToJsonResponse(params[0])
			r.Success = true
			r.Code = CodeOK
			if r.Message == "" {
				r.Message = "OK"
			}

			// include 处理
			if v, ok := r.Data.(model.IncludeParser); ok {
				if include, ok := ctx.Value("include").(string); ok && include != "" {
					v.ParseInclude(include)
				}
			}

			httpx.OkJson(w, r)
			return r
		}
	}

	// 原有的 JsonResponse 格式处理
	r := makeJsonResponse(params...)

	if r.Code == 0 {
		r.Code = CodeOK
	}

	if r.Message == "" {
		r.Message = http.StatusText(http.StatusOK)
	}

	// include 处理
	if v, ok := r.Data.(model.IncludeParser); ok {
		if include, ok := ctx.Value("include").(string); ok && include != "" {
			v.ParseInclude(include)
		}
	}

	httpx.OkJson(w, r)
	return r
}

// NewJsonResponse 创建 JsonResponse，支持在 logic 层直接调用
// 支持调用方式：
// 1. NewJsonResponse(ctx, data, total) - data 是数据，total 是总数
// 2. NewJsonResponse(ctx, data) - 从 data 结构体中提取字段
func NewJsonResponse(ctx context.Context, params ...any) *JsonResponse {
	r := &JsonResponse{
		Success: true,
		Code:    CodeOK,
		Message: "OK",
	}

	if len(params) == 0 {
		return r
	}

	data := params[0]

	// 如果第二个参数是 int64，作为 total
	if len(params) >= 2 {
		if total, ok := params[1].(int64); ok {
			r.Total = total
		} else if total, ok := params[1].(*int64); ok {
			r.Total = *total
		}
	}

	// 从 data 提取字段
	if data != nil {
		v := reflect.ValueOf(data)
		originalV := v
		if v.Kind() == reflect.Ptr {
			v = v.Elem()
		}

		if v.IsValid() && v.Kind() == reflect.Struct {
			// 提取 Total 字段（如果还没有设置）
			if r.Total == 0 {
				if totalField := v.FieldByName("Total"); totalField.IsValid() && totalField.CanInterface() {
					if totalVal, ok := totalField.Interface().(int64); ok {
						r.Total = totalVal
					}
				}
			}

			// 提取 Cursor 字段
			if cursorField := v.FieldByName("Cursor"); cursorField.IsValid() && cursorField.CanInterface() {
				if cursorVal, ok := cursorField.Interface().(*pagination.Cursor); ok {
					r.Cursor = cursorVal
				} else if cursorVal, ok := cursorField.Interface().(pagination.Cursor); ok {
					r.Cursor = &cursorVal
				}
			}

			// 提取 Data 或 List 字段
			if dataField := v.FieldByName("Data"); dataField.IsValid() && dataField.CanInterface() {
				r.Data = dataField.Interface()
			} else if listField := v.FieldByName("List"); listField.IsValid() && listField.CanInterface() {
				r.Data = listField.Interface()
			} else {
				r.Data = originalV.Interface()
			}
		} else {
			r.Data = originalV.Interface()
		}

		// include 处理
		if v, ok := r.Data.(model.IncludeParser); ok {
			if include, ok := ctx.Value("include").(string); ok && include != "" {
				v.ParseInclude(include)
			}
		}

		// 强制转换为指针类型
		if r.Data != nil {
			dataV := reflect.ValueOf(r.Data)
			if dataV.Kind() != reflect.Ptr {
				if dataV.CanAddr() {
					r.Data = dataV.Addr().Interface()
				} else {
					ptr := reflect.New(dataV.Type())
					ptr.Elem().Set(dataV)
					r.Data = ptr.Interface()
				}
			}
		}
	}

	return r
}

// extractFieldsToJsonResponse 从数据中提取字段并映射到 JsonResponse
func extractFieldsToJsonResponse(data any) *JsonResponse {
	r := &JsonResponse{
		Success: true,
	}

	if data == nil {
		return r
	}

	// 使用反射提取字段并映射到 JsonResponse
	v := reflect.ValueOf(data)
	originalV := v
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	if v.IsValid() && v.Kind() == reflect.Struct {
		// 提取 Total 字段
		if totalField := v.FieldByName("Total"); totalField.IsValid() && totalField.CanInterface() {
			if totalVal, ok := totalField.Interface().(int64); ok {
				r.Total = totalVal
			}
		}

		// 提取 Cursor 字段
		if cursorField := v.FieldByName("Cursor"); cursorField.IsValid() && cursorField.CanInterface() {
			if cursorVal, ok := cursorField.Interface().(*pagination.Cursor); ok {
				r.Cursor = cursorVal
			} else if cursorVal, ok := cursorField.Interface().(pagination.Cursor); ok {
				r.Cursor = &cursorVal
			}
		}

		// 提取 Data 字段（如果存在），否则使用 List 字段，否则使用整个结构体
		if dataField := v.FieldByName("Data"); dataField.IsValid() && dataField.CanInterface() {
			r.Data = dataField.Interface()
		} else if listField := v.FieldByName("List"); listField.IsValid() && listField.CanInterface() {
			// 如果有 List 字段，使用 List 作为 Data
			r.Data = listField.Interface()
		} else {
			// 否则使用整个数据
			r.Data = originalV.Interface()
		}
	} else {
		// 如果不是结构体，直接使用作为 Data
		r.Data = originalV.Interface()
	}

	// 强制转换为指针类型，便于 Resource 转换器
	if r.Data != nil {
		dataV := reflect.ValueOf(r.Data)
		if dataV.Kind() != reflect.Ptr {
			if dataV.CanAddr() {
				r.Data = dataV.Addr().Interface()
			} else {
				ptr := reflect.New(dataV.Type())
				ptr.Elem().Set(dataV)
				r.Data = ptr.Interface()
			}
		}
	}

	return r
}

func makeJsonResponse(params ...any) (r *JsonResponse) {
	r = &JsonResponse{
		Success: true,
	}

	for i, param := range params {
		switch i {
		case 0:
			switch v := param.(type) {
			case *JsonResponse:
				r = v
			case JsonResponse:
				r = &v
			default:
				r.Data = param
			}
		default:
			switch v := param.(type) {
			case bool:
				r.Success = v
			case *Code:
				r.Code = *v
			case Code:
				r.Code = v
			case int64:
				r.Total = v
			case *int64:
				r.Total = *v
			case string:
				r.Message = v
			case *pagination.Cursor:
				r.Cursor = v
			case pagination.Cursor:
				r.Cursor = &v
			case map[string][]string:
				r.Errors = v
			}
		}
	}

	if r.Data == nil {
		return
	}

	// 强制转换为指针类型，便于 Resource 转换器
	v := reflect.ValueOf(r.Data)
	if v.Kind() != reflect.Ptr {
		if v.CanAddr() {
			r.Data = v.Addr().Interface()
		} else {
			ptr := reflect.New(v.Type())
			ptr.Elem().Set(v)
			r.Data = ptr.Interface()
		}
	}

	return
}
