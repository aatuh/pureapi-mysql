module github.com/pureapi/pureapi-mysql

go 1.24.0

require (
	github.com/go-sql-driver/mysql v1.9.0
	github.com/pureapi/pureapi-core v1.0.0
	github.com/pureapi/pureapi-framework v0.0.0-00010101000000-000000000000
)

require filippo.io/edwards25519 v1.1.0 // indirect

replace github.com/pureapi/pureapi-core => ../pureapi-core

replace github.com/pureapi/pureapi-framework => ../pureapi-framework
