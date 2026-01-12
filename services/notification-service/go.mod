module github.com/stevin29-kv/personal-life-orchestrator/services/notification-service

go 1.21

require (
	github.com/stevin29-kv/personal-life-orchestrator/gen/common v0.0.0
	github.com/stevin29-kv/personal-life-orchestrator/gen/notification v0.0.0
	github.com/stevin29-kv/personal-life-orchestrator/pkg v0.0.0
	go.uber.org/zap v1.26.0
)

require (
	go.uber.org/multierr v1.10.0 // indirect
	golang.org/x/net v0.22.0 // indirect
	golang.org/x/sys v0.18.0 // indirect
	golang.org/x/text v0.14.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20240318140521-94a12d6c2237 // indirect
	google.golang.org/grpc v1.64.0 // indirect
	google.golang.org/protobuf v1.33.0 // indirect
)

replace github.com/stevin29-kv/personal-life-orchestrator/pkg => ../../pkg

replace github.com/stevin29-kv/personal-life-orchestrator/gen/notification => ../../gen/notification
replace github.com/stevin29-kv/personal-life-orchestrator/gen/common => ../../gen/common
