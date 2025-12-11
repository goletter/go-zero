package model

// IncludeParser 自动解析 query include
type IncludeParser interface {
	ParseInclude(relations any)
}

// Loader 延时加载关系接口
type Loader interface {
	Load(relations map[string][]any, missing ...bool)
}
