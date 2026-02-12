module local.com/di

go 1.25.5

require (
	go.uber.org/fx v1.24.0
	local.com/datasource v0.0.0
	local.com/domain v0.0.0
	local.com/web v0.0.0
)

require (
	go.uber.org/dig v1.19.0 // indirect
	go.uber.org/multierr v1.11.0 // indirect
	go.uber.org/zap v1.27.1 // indirect
	golang.org/x/sys v0.41.0 // indirect
)

replace (
	local.com/datasource => ../datasource
	local.com/domain => ../domain
	local.com/web => ../web
)
