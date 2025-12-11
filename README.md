### 执行命令

```
goctl api go -api ./user.api -dir .

goctl rpc protoc user.proto --go_out=./ --go-grpc_out=./ --zrpc_out=./
```