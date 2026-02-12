package di

import (
    "go.uber.org/fx"
    
    "local.com/datasource"
    "local.com/domain/service"
    "local.com/web/webmodel"
)

// var App = fx.Options(
//     fx.Provide(sourcemodel.NewStorage),
//     fx.Provide(service.NewService),
//     fx.Provide(webmodel.NewWeb),
//     fx.Invoke(webmodel.RunWeb),
// )

var App = fx.Options(
    // Провайдеры конкретных типов
    // fx.Provide(datasource.NewStorage),      // *datasource.Storage
    // fx.Provide(service.NewService),          // *service.Service

    fx.Provide(
        fx.Annotate(
            datasource.NewStorage,
            fx.As(new(service.Repo)), // Теперь NewWeb получит интерфейс
        ),
    ),

    
    // ПРИВЯЗКА: *service.Service -> webmodel.GameService
    fx.Provide(
        fx.Annotate(
            service.NewService,
            fx.As(new(webmodel.Service)), // Теперь NewWeb получит интерфейс
        ),
    ),
    
    // NewWeb принимает webmodel.GameService (интерфейс)
    fx.Provide(webmodel.NewWeb),
    // Запуск - функция, не метод!
    fx.Invoke(webmodel.RunWeb),
)