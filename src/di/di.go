package di

import (
    "go.uber.org/fx"
    
    "datasource"
    "domain/service"
    "web/webmodel"
)

var App = fx.Options(
    fx.Provide(sourcemodel.NewStorage),
    fx.Provide(service.NewService),
    fx.Provide(webmodel.NewWeb),
    fx.Invoke(webmodel.RunWeb),
)