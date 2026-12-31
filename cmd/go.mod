module github.com/jhonsferg/corelog/cmd

go 1.27.5

require (
	github.com/go-chi/chi/v5 v5.5.0
	github.com/google/uuid v1.6.0
	github.com/jhonsferg/corelog/modules/apitoken v0.0.0
	github.com/jhonsferg/corelog/modules/audit v0.0.0
	github.com/jhonsferg/corelog/modules/authorization v0.0.0
	github.com/jhonsferg/corelog/modules/automation v0.0.0
	github.com/jhonsferg/corelog/modules/board v0.0.0
	github.com/jhonsferg/corelog/modules/calendar v0.0.0
	github.com/jhonsferg/corelog/modules/dashboard v0.0.0
	github.com/jhonsferg/corelog/modules/favorite v0.0.0
	github.com/jhonsferg/corelog/modules/importexport v0.0.0
	github.com/jhonsferg/corelog/modules/issue v0.0.0
	github.com/jhonsferg/corelog/modules/kanban v0.0.0
	github.com/jhonsferg/corelog/modules/meeting v0.0.0
	github.com/jhonsferg/corelog/modules/document v0.0.0
	github.com/jhonsferg/corelog/modules/chat v0.0.0
	github.com/jhonsferg/corelog/modules/legal v0.0.0
	github.com/jhonsferg/corelog/modules/note v0.0.0
	github.com/jhonsferg/corelog/modules/notification v0.0.0
	github.com/jhonsferg/corelog/modules/organization v0.0.0
	github.com/jhonsferg/corelog/modules/project v0.0.0
	github.com/jhonsferg/corelog/modules/release v0.0.0
	github.com/jhonsferg/corelog/modules/report v0.0.0
	github.com/jhonsferg/corelog/modules/roadmap v0.0.0
	github.com/jhonsferg/corelog/modules/search v0.0.0
	github.com/jhonsferg/corelog/modules/sprint v0.0.0
	github.com/jhonsferg/corelog/modules/team v0.0.0
	github.com/jhonsferg/corelog/modules/user v0.0.0
	github.com/jhonsferg/corelog/modules/webhook v0.0.0
	github.com/jhonsferg/corelog/modules/workflow v0.0.0
	github.com/jhonsferg/corelog/modules/worklog v0.0.0
	github.com/jhonsferg/corelog/platform v0.0.0
	github.com/jmoiron/sqlx v1.4.0
	golang.org/x/crypto v0.62.0
	gopkg.in/yaml.v3 v3.0.1
)

require (
	github.com/caarlos0/env/v11 v11.4.2 // indirect
	github.com/cenkalti/backoff/v7 v7.0.3 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/gabriel-vasile/mimetype v1.4.16 // indirect
	github.com/go-chi/cors v1.2.2 // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	github.com/go-playground/locales v0.14.2 // indirect
	github.com/go-playground/universal-translator v0.18.2 // indirect
	github.com/go-playground/validator/v10 v10.30.6 // indirect
	github.com/golang-jwt/jwt/v5 v5.4.0 // indirect
	github.com/grpc-ecosystem/grpc-gateway/v2 v2.34.0 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/pgx/v5 v5.14.1 // indirect
	github.com/jackc/puddle/v2 v2.2.4 // indirect
	github.com/joho/godotenv v1.5.1 // indirect
	github.com/kr/text v0.2.0 // indirect
	github.com/leodido/go-urn v1.5.0 // indirect
	github.com/rogpeppe/go-internal v1.16.0 // indirect
	go.opentelemetry.io/auto/sdk v1.2.2 // indirect
	go.opentelemetry.io/contrib/instrumentation/runtime v0.73.0 // indirect
	go.opentelemetry.io/otel v1.48.0 // indirect
	go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp v1.48.0 // indirect
	go.opentelemetry.io/otel/exporters/otlp/otlptrace v1.48.0 // indirect
	go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp v1.48.0 // indirect
	go.opentelemetry.io/otel/log v1.48.0 // indirect
	go.opentelemetry.io/otel/metric v1.48.0 // indirect
	go.opentelemetry.io/otel/metric/x v0.70.0 // indirect
	go.opentelemetry.io/otel/sdk v1.48.0 // indirect
	go.opentelemetry.io/otel/sdk/metric v1.48.0 // indirect
	go.opentelemetry.io/otel/trace v1.48.0 // indirect
	go.opentelemetry.io/proto/otlp v1.11.0 // indirect
	go.opentelemetry.io/proto/slim/otlp v1.11.1 // indirect
	golang.org/x/image v0.49.0 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	google.golang.org/genproto/googleapis/api v0.0.0-20261202194610-22e8acf14972 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20261202194610-22e8acf14972 // indirect
	google.golang.org/grpc v1.85.0 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
)

replace github.com/jhonsferg/corelog/platform => ../platform

replace github.com/jhonsferg/corelog/modules/apitoken => ../modules/apitoken

replace github.com/jhonsferg/corelog/modules/audit => ../modules/audit

replace github.com/jhonsferg/corelog/modules/authorization => ../modules/authorization

replace github.com/jhonsferg/corelog/modules/automation => ../modules/automation

replace github.com/jhonsferg/corelog/modules/board => ../modules/board

replace github.com/jhonsferg/corelog/modules/calendar => ../modules/calendar

replace github.com/jhonsferg/corelog/modules/dashboard => ../modules/dashboard

replace github.com/jhonsferg/corelog/modules/favorite => ../modules/favorite

replace github.com/jhonsferg/corelog/modules/kanban => ../modules/kanban

replace github.com/jhonsferg/corelog/modules/importexport => ../modules/importexport

replace github.com/jhonsferg/corelog/modules/issue => ../modules/issue

replace github.com/jhonsferg/corelog/modules/legal => ../modules/legal

replace github.com/jhonsferg/corelog/modules/note => ../modules/note

replace github.com/jhonsferg/corelog/modules/notification => ../modules/notification

replace github.com/jhonsferg/corelog/modules/organization => ../modules/organization

replace github.com/jhonsferg/corelog/modules/project => ../modules/project

replace github.com/jhonsferg/corelog/modules/release => ../modules/release

replace github.com/jhonsferg/corelog/modules/report => ../modules/report

replace github.com/jhonsferg/corelog/modules/roadmap => ../modules/roadmap

replace github.com/jhonsferg/corelog/modules/search => ../modules/search

replace github.com/jhonsferg/corelog/modules/sprint => ../modules/sprint

replace github.com/jhonsferg/corelog/modules/team => ../modules/team

replace github.com/jhonsferg/corelog/modules/user => ../modules/user

replace github.com/jhonsferg/corelog/modules/webhook => ../modules/webhook

replace github.com/jhonsferg/corelog/modules/workflow => ../modules/workflow

replace github.com/jhonsferg/corelog/modules/worklog => ../modules/worklog

replace github.com/jhonsferg/corelog/modules/chat => ../modules/chat

replace github.com/jhonsferg/corelog/modules/document => ../modules/document

replace github.com/jhonsferg/corelog/modules/meeting => ../modules/meeting
