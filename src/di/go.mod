module di

go 1.25.5

require (
	datasource v0.0.0
	domain v0.0.0
	go.uber.org/fx v1.24.0
	web v0.0.0
)

require (
	go.uber.org/dig v1.19.0 // indirect
	go.uber.org/multierr v1.11.0 // indirect
	go.uber.org/zap v1.27.1 // indirect
	golang.org/x/sys v0.41.0 // indirect
)

replace (
	datasource => ../datasource
	domain => ../domain
	web => ../web
)
