module github.com/stevin29-kv/personal-life-orchestrator/services/calendar-service

go 1.21

require (
	github.com/google/uuid v1.6.0
	github.com/stevin29-kv/personal-life-orchestrator/gen/calendar v0.0.0
	github.com/stevin29-kv/personal-life-orchestrator/pkg v0.0.0
	go.uber.org/zap v1.26.0
	google.golang.org/grpc v1.64.0
	gorm.io/gorm v1.31.1
)

require (
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/pgx/v5 v5.6.0 // indirect
	github.com/jackc/puddle/v2 v2.2.2 // indirect
	github.com/jinzhu/inflection v1.0.0 // indirect
	github.com/jinzhu/now v1.1.5 // indirect
	github.com/mattn/go-sqlite3 v1.14.22 // indirect
	github.com/stevin29-kv/personal-life-orchestrator/gen/common v0.0.0 // indirect
	go.uber.org/multierr v1.10.0 // indirect
	golang.org/x/crypto v0.31.0 // indirect
	golang.org/x/net v0.22.0 // indirect
	golang.org/x/sync v0.10.0 // indirect
	golang.org/x/sys v0.28.0 // indirect
	golang.org/x/text v0.21.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20240318140521-94a12d6c2237 // indirect
	google.golang.org/protobuf v1.33.0 // indirect
	gorm.io/driver/postgres v1.6.0 // indirect
	gorm.io/driver/sqlite v1.6.0 // indirect
)

replace github.com/stevin29-kv/personal-life-orchestrator/pkg => ../../pkg

replace github.com/stevin29-kv/personal-life-orchestrator/gen/calendar => ../../gen/calendar

replace github.com/stevin29-kv/personal-life-orchestrator/gen/common => ../../gen/common
