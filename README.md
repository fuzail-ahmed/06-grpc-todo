# README

```Shell
protoc -I=proto -I="C:\protoc\include" --go_out=paths=source_relative:./proto --go-grpc_out=paths=source_relative:./proto proto/todo.proto
```
