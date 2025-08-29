package main

import (
	"flag"
	"fmt"

	"apartner/app/api/internal/config"
	"apartner/app/api/internal/handler"
	"apartner/app/api/internal/svc"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/httpx"
)

var configFile = flag.String("f", "etc/api.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	ctx := svc.NewServiceContext(c)

	server := rest.MustNewServer(c.RestConf,
		rest.WithNotFoundHandler(handler.NotFoundHandler(ctx)),
		rest.WithNotAllowedHandler(handler.NotAllowedHandler(ctx)),
	)
	defer server.Stop()

	handler.RegisterHandlers(server, ctx)
	httpx.SetErrorHandler(handler.ErrorHandler)

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}
