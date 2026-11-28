package main

import (
	"fmt"
	"github.com/baihuling2020/gbase"
	_ "github.com/baihuling2020/gbase"
	"github.com/gin-gonic/gin"
	"log"
	"os"
	"path/filepath"
)

func getExecutableDir() (string, error) {
	executablePath, err := os.Executable()
	if err != nil {
		return "", err
	}

	executableDir := filepath.Dir(executablePath)
	return executableDir, nil
}

// 使用go run main.go  启动测试服务
func main() {
	path, _ := os.Getwd()
	gbase.SetProjectPath(path)
	//增加心跳推送
	gbase.SetHeartbeatPush(func() error {
		log.Println("HeartbeatPush")
		return nil
	})

	//增加服务注册
	gbase.SetRegfunc(func() error {
		log.Println("Regfunc")
		return nil
	})
	gbase.Init()
	eb := gbase.GetEbInstance()
	r, err := eb.GetHttpServer()
	//gin 库
	if err != nil {
		log.Panicln(err.Error())
	}

	r.GET("/ping", func(context *gin.Context) {
		value, exists := context.Get("EbaseRequestID")
		if exists {
			fmt.Println("requestID:", value)
		}
	})

	eb.Run()
}
