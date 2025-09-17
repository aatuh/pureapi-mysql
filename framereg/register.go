package framereg

import (
	"github.com/aatuh/envvar"
	"github.com/aatuh/pureapi-core/database"
	"github.com/aatuh/pureapi-framework/db"
	"github.com/aatuh/pureapi-framework/defaults"
	mysqlconfig "github.com/aatuh/pureapi-mysql/config"
	mysqlerrors "github.com/aatuh/pureapi-mysql/errorchecker"
	mysqlquery "github.com/aatuh/pureapi-mysql/query"
)

func init() { // register MySQL with the framework defaults registry
	defaults.RegisterDriver(defaults.MySQL, defaults.DriverProvider{
		NewConfigFromEnv: func(env defaults.DatabaseEnvConfig) *database.ConnectConfig {
			useUnix := envvar.MustGetBool(env.MySQLUseUnix)
			if useUnix {
				return mysqlconfig.DefaultUnixConfig(
					envvar.MustGet(env.MySQLUser),
					envvar.MustGet(env.MySQLPassword),
					envvar.MustGet(env.MySQLDatabase),
					envvar.MustGet(env.MySQLSocketDir),
					envvar.MustGet(env.MySQLSocketName),
				)
			}
			cfg := mysqlconfig.DefaultTCPConfig(
				envvar.MustGet(env.MySQLUser),
				envvar.MustGet(env.MySQLPassword),
				envvar.MustGet(env.MySQLDatabase),
			)
			cfg.Host = envvar.MustGet(env.MySQLHost)
			cfg.Port = envvar.MustGetInt(env.MySQLPort)
			if cfg.Parameters == "" {
				cfg.Parameters = "parseTime=true"
			}
			return cfg
		},
		DSN: mysqlconfig.DSN,
	})

	defaults.RegisterQueryFactory(defaults.MySQL, func() db.Query {
		return &mysqlquery.Query{}
	})

	defaults.RegisterErrorCheckerFactory(
		defaults.MySQL,
		func() database.ErrorChecker { return mysqlerrors.NewErrorChecker() },
	)
}
