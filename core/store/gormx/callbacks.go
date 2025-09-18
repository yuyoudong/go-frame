package gormx

import (
	"gorm.io/gorm"
	"strings"
)

var callbackMap map[string]func(*gorm.DB)

func init() {
	callbackMap = make(map[string]func(*gorm.DB))
	callbackMap[DriveDm] = registerDMCallback
	callbackMap[DriveOracle] = registerOracleCallback
}

func registerCallback(client *gorm.DB) {
	driverName := client.Name()
	if driverName == "dm" {
		driverName = "dm8"
	}
	register, ok := callbackMap[driverName]
	if ok {
		register(client)
	}
}

func registerDMCallback(client *gorm.DB) {
	client.Callback().Create().Before("gorm:create").Register("custom:create_fix", fixMariaDBSQL)
	client.Callback().Update().Before("gorm:update").Register("custom:update_fix", fixMariaDBSQL)
	client.Callback().Delete().Before("gorm:delete").Register("custom:delete_fix", fixMariaDBSQL)
	client.Callback().Query().Before("gorm:query").Register("custom:query_fix", fixMariaDBSQL)
	client.Callback().Raw().Before("gorm:raw").Register("custom:raw_fix", fixMariaDBSQL)
	client.Callback().Row().Before("gorm:row").Register("custom:row_fix", fixMariaDBSQL)
}

func registerOracleCallback(client *gorm.DB) {
	client.Callback().Create().Before("gorm:create").Register("custom:create_fix", fixMariaDBSQL)
	client.Callback().Update().Before("gorm:update").Register("custom:update_fix", fixMariaDBSQL)
	client.Callback().Delete().Before("gorm:delete").Register("custom:delete_fix", fixMariaDBSQL)
	client.Callback().Query().Before("gorm:query").Register("custom:query_fix", fixMariaDBSQL)
	client.Callback().Raw().Before("gorm:raw").Register("custom:raw_fix", fixMariaDBSQL)
	client.Callback().Row().Before("gorm:row").Register("custom:row_fix", fixMariaDBSQL)
}

func fixMariaDBSQL(db *gorm.DB) {
	rawSQL := db.Statement.SQL.String()
	convertedSQL := strings.ReplaceAll(rawSQL, "`", "\"")
	sqlBuilder := strings.Builder{}
	sqlBuilder.WriteString(convertedSQL)
	db.Statement.SQL = sqlBuilder
}
