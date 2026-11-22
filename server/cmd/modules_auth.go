package main

// T2 认证模块自注册入口。
//
// main.go 由 T1 维护且要求只读，因此用独立文件完成空导入：
// 模块包在自己的 init() 中调用 bootstrap.Register("auth", Register)，
// main 里的 bootstrap.Build 会按注册顺序装配路由。
import (
	_ "recruit/server/internal/modules/auth"
)
