package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"gorm.io/driver/mysql"
	"gorm.io/gen"
	"gorm.io/gorm"
)

var (
	servicePath string // 需要生成model的服务路径
	configPath  string // 服务配置文件路径
	sqlPath     string // sql文件路径
	multiple    string // 是否为多个数据库

	fieldMap = map[string]func(columnType gorm.ColumnType) (dataType string){
		"int": func(columnType gorm.ColumnType) (dataType string) {
			if n, ok := columnType.Nullable(); ok && n {
				return "*int64"
			}
			return "int64"
		},
		`json`: func(columnType gorm.ColumnType) (dataType string) {
			if n, ok := columnType.Nullable(); ok && n {
				return "*string"
			}
			return "string"
		},
		"datetime": func(columnType gorm.ColumnType) (dataType string) {
			if n, ok := columnType.Nullable(); ok && n {
				return "sql.NullTime"
			}
			return "time.Time"
		},
		"tinyint": func(columnType gorm.ColumnType) (dataType string) {
			ct, _ := columnType.ColumnType()
			if strings.HasPrefix(ct, "tinyint(1)") {
				return "*bool"
			}
			return "int32"
		},
	}
)

var gormGenCmd = &cobra.Command{
	Use:   "gen-model",
	Short: "生成gorm-gen代码",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("running gorm-gen...", servicePath)

		var gormdbs []*gorm.DB
		if sqlPath != "" {
			gormdbs = append(gormdbs, newGormdbFromSql())
		} else {
			if multiple == "1" {
				gormdbs = append(gormdbs, newGormdbFromConnects()...)
			} else {
				gormdbs = append(gormdbs, newGormdbFromConnect())
			}
		}

		queryPath := servicePath + "/db/query"
		modelPath := servicePath + "/db/models"

		g := gen.NewGenerator(gen.Config{
			OutPath:      queryPath,
			Mode:         gen.WithDefaultQuery | gen.WithQueryInterface | gen.WithoutContext,
			ModelPkgPath: modelPath,
		})

		for _, gormdb := range gormdbs {
			g.UseDB(gormdb)

			// 设置字段映射
			g.WithDataTypeMap(fieldMap)

			//softDeleteField :=
			fieldOpts := []gen.ModelOpt{
				gen.FieldType("deleted_at", "gorm.DeletedAt"),
				// gen.FieldGORMTag("deleted", func(tag field.GormTag) field.GormTag {
				// 	tag.Set("column", "deleted")
				// 	tag.Set("softDelete", "flag")
				// 	return tag
				// }),
			}
			models := g.GenerateAllTable(fieldOpts...)
			g.ApplyBasic(models...)
			g.Execute()
		}
	},
}

func newGormdbFromConnect() *gorm.DB {
	if configPath == "" {
		configPath = servicePath + "/etc/dev.yaml"
		viper.AddConfigPath(servicePath + "/etc")
		viper.SetConfigName("dev")
	} else {
		viper.SetConfigFile(configPath)
	}
	if !dirExist(configPath) {
		fmt.Println("无法获取到服务配置文件")
		os.Exit(1)
	}

	if err := viper.ReadInConfig(); err != nil {
		fmt.Printf("读取配置文件失败: %+v \n", err)
		os.Exit(1)
	}

	dsn := viper.Get("Database.DSN")
	gormdb, err := gorm.Open(mysql.Open(dsn.(string)))
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}

	fmt.Println("running gorm-gen DB:", dsn)
	return gormdb
}

func newGormdbFromConnects() []*gorm.DB {
	if configPath == "" {
		configPath = servicePath + "/etc/dev.yaml"
		viper.AddConfigPath(servicePath + "/etc")
		viper.SetConfigName("dev")
	} else {
		viper.SetConfigFile(configPath)
	}
	if !dirExist(configPath) {
		fmt.Println("无法获取到服务配置文件")
		os.Exit(1)
	}

	if err := viper.ReadInConfig(); err != nil {
		fmt.Printf("读取配置文件失败: %+v \n", err)
		os.Exit(1)
	}

	dbs := viper.Get("Databases")
	var gormdbs []*gorm.DB
	for _, db := range dbs.([]interface{}) {
		item := db.(map[string]interface{})
		dsn := item["dsn"]
		gormdb, err := gorm.Open(mysql.Open(dsn.(string)))
		if err != nil {
			fmt.Println(err.Error())
			os.Exit(1)
		}

		fmt.Println("running gorm-gen DB:", gormdb)
		gormdbs = append(gormdbs, gormdb)
	}
	return gormdbs
}

func newGormdbFromSql() *gorm.DB {

	return nil

	// gormdb, _ := gorm.Open(rawsql.New(rawsql.Config{
	// 	FilePath: []string{
	// 		sqlPath,
	// 	},
	// }))

	// fmt.Println("running gorm-gen DB:", sqlPath)

	// return gormdb
}

func dirExist(path string) bool {
	_, err := os.Stat(path)
	if err != nil {
		if os.IsExist(err) {
			return true
		}
		return false
	}
	return true
}

func init() {
	gormGenCmd.Flags().StringVarP(&servicePath, "path", "p", "", "需要生成model的服务路径")
	_ = gormGenCmd.MarkFlagRequired("path")
	gormGenCmd.Flags().StringVarP(&configPath, "config", "c", "", "服务配置文件路径")
	gormGenCmd.Flags().StringVarP(&sqlPath, "sql", "s", "", "SQL文件路径")
	gormGenCmd.Flags().StringVarP(&multiple, "multiple", "m", "0", "是否为多个数据库")
	//gormGenCmd.Flags().StringArrayVarP(&tables, "tables", "t", []string{}, "指定生成的数据库表")
}

func main() {
	if err := gormGenCmd.Execute(); err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}
}
