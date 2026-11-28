package main

import (
	"context"
	"github.com/baihuling2020/gbase"
	_ "github.com/baihuling2020/gbase"
	"log"
)

// 使用go run main.go  启动测试服务
func main() {

	gbase.Init()
	redisc := gbase.GetRedis("test")
	redisc.Do(context.Background(), "get", "info")
	eb := gbase.GetEbInstance()
	s, err := eb.GetTaskServer()
	//https://github.com/go-co-op/gocron 使用这个库
	if err != nil {
		log.Panicln(err.Error())
	}
	//注册定时任务
	s.Every(1).Minute().Do(func() {
		log.Println(1)
	})
	eb.Run()
}
