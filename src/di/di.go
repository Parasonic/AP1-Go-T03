package di

import (
	"go.uber.org/fx"
	"local.com/datasource/repository"
	"local.com/domain/service"
    "local.com/web/routes"
	"local.com/web/webmodel"
    "local.com/web/webinterface"
)


var App = fx.Options(

    fx.Provide(
        fx.Annotate(
            repository.NewStorage,
            fx.As(new(service.Repo)),
        ),
    ),

    fx.Provide(
        fx.Annotate(
            service.NewService,
            fx.As(new(webinterface.Service)),
        ),
    ),
    
    fx.Provide(webmodel.NewWeb),

    fx.Invoke(routes.RunWeb),
)