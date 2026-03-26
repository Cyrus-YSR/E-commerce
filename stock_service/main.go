package main

import (
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"

	"stock_service/config"
	"stock_service/dao/mysql"
	"stock_service/dao/redis"
	"stock_service/handler"
	"stock_service/logger"
	"stock_service/proto"
	"stock_service/registry"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
)

func main() {
	var cfn string
	flag.StringVar(&cfn, "conf", "./conf/config.yaml", "指定配置文件路径")
	flag.Parse()
	err := config.Init(cfn)
	if err != nil {
		panic(err)
	}
	err = logger.Init(config.Conf.LogConfig, config.Conf.Mode)
	if err != nil {
		panic(err)
	}
	err = mysql.Init(config.Conf.MySQLConfig)
	if err != nil {
		panic(err)
	}
	err = redis.Init(config.Conf.RedisConfig)
	if err != nil {
		panic(err)
	}
	err = registry.Init(config.Conf.ConsulConfig.Addr)
	if err != nil {
		panic(err)
	}

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", config.Conf.Port))
	if err != nil {
		panic(err)
	}
	s := grpc.NewServer()
	grpc_health_v1.RegisterHealthServer(s, health.NewServer())
	proto.RegisterStockServer(s, &handler.StockSrv{})
	go func() {
		err = s.Serve(lis)
		if err != nil {
			panic(err)
		}
	}()

	registry.Reg.RegisterService(config.Conf.Name, config.Conf.IP, config.Conf.Port, nil)
	zap.L().Info("service start...")

	quit := make(chan os.Signal)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)
	<-quit
	serviceId := fmt.Sprintf("%s-%s-%d", config.Conf.Name, config.Conf.IP, config.Conf.Port)
	registry.Reg.Deregister(serviceId)
}
