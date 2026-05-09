package handler

import (
	"encoding/json"
	"fmt"
	"go-gin-curd/config"
	"go-gin-curd/model"
	"net/http"
	"reflect"
	"runtime"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	globalDB *gorm.DB
	logs     []model.LogMessage
)

// 表注册表：表名 -> struct 工厂函数
var tableRegistry = map[string]struct {
	Label   string
	Factory func() interface{}
}{
	"menu":           {Label: "菜单", Factory: func() interface{} { return &model.Menu{} }},
	"admin":          {Label: "管理员", Factory: func() interface{} { return &model.Admin{} }},
	"cron_task":      {Label: "定时任务", Factory: func() interface{} { return &model.CronTask{} }},
	"authorized_api": {Label: "授权API", Factory: func() interface{} { return &model.AuthorizedApi{} }},
}

func Index(c *gin.Context) {
	c.HTML(http.StatusOK, "index.html", gin.H{
		"Config":    config.DefaultConfig,
		"GoVersion": runtime.Version(),
	})
}

func InitProject(c *gin.Context) {
	var req model.InitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.ApiResponse{
			Code:    1,
			Message: "解析配置失败: " + err.Error(),
		})
		return
	}

	logs = nil
	addLog("info", "开始初始化项目...")

	hostParts := strings.Split(req.PgSQL1.Host, ":")
	host := hostParts[0]
	port := "5432"
	if len(hostParts) > 1 {
		port = hostParts[1]
	}

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Shanghai",
		host, req.PgSQL1.User, req.PgSQL1.Password, req.PgSQL1.DBName, port)

	addLog("info", fmt.Sprintf("正在尝试连接数据库 %s:%s...", host, port))

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		if strings.Contains(err.Error(), "does not exist") || strings.Contains(err.Error(), "3D000") {
			addLog("info", fmt.Sprintf("数据库 %s 不存在，正在尝试自动创建...", req.PgSQL1.DBName))

			defaultDsn := fmt.Sprintf("host=%s user=%s password=%s dbname=postgres port=%s sslmode=disable TimeZone=Asia/Shanghai",
				host, req.PgSQL1.User, req.PgSQL1.Password, port)

			defaultDb, defaultErr := gorm.Open(postgres.Open(defaultDsn), &gorm.Config{})
			if defaultErr != nil {
				addLog("error", "连接默认数据库(postgres)失败，无法自动创建: "+defaultErr.Error())
				c.JSON(http.StatusOK, model.ApiResponse{Code: 1, Message: "数据库连接失败", Data: logs})
				return
			}

			createDbSql := fmt.Sprintf("CREATE DATABASE %s", req.PgSQL1.DBName)
			if err := defaultDb.Exec(createDbSql).Error; err != nil {
				addLog("error", "自动创建数据库失败: "+err.Error())
				c.JSON(http.StatusOK, model.ApiResponse{Code: 1, Message: "自动创建数据库失败", Data: logs})
				return
			}
			addLog("success", fmt.Sprintf("数据库 %s 创建成功！正在重新连接...", req.PgSQL1.DBName))

			db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
			if err != nil {
				addLog("error", "重新连接新数据库失败: "+err.Error())
				c.JSON(http.StatusOK, model.ApiResponse{Code: 1, Message: "数据库连接失败", Data: logs})
				return
			}
		} else {
			addLog("error", "连接数据库失败: "+err.Error())
			c.JSON(http.StatusOK, model.ApiResponse{
				Code:    1,
				Message: "数据库连接失败",
				Data:    logs,
			})
			return
		}
	}

	globalDB = db
	addLog("success", "数据库连接成功！")

	addLog("info", "开始同步数据表结构 (AutoMigrate)...")
	err = db.AutoMigrate(
		&model.Menu{},
		&model.Admin{},
		&model.CronTask{},
		&model.AuthorizedApi{},
	)

	if err != nil {
		addLog("error", "同步表结构失败: "+err.Error())
		c.JSON(http.StatusOK, model.ApiResponse{
			Code:    1,
			Message: "同步表结构失败",
			Data:    logs,
		})
		return
	}

	addLog("success", "初始化 PostgreSQL 数据表 menu 成功。")
	addLog("success", "初始化 PostgreSQL 数据表 admin 成功。")
	addLog("success", "初始化 PostgreSQL 数据表 cron_task 成功。")
	addLog("success", "初始化 PostgreSQL 数据表 authorized_api 成功。")
	addLog("success", "项目初始化完成！")

	c.JSON(http.StatusOK, model.ApiResponse{
		Code:    0,
		Message: "初始化完成",
		Data:    logs,
	})
}

// ---- 新增 CRUD Handler ----

// getTableFields 反射读取 struct 的 tag，返回字段元信息
func getTableFields(tableName string) ([]model.FieldInfo, error) {
	entry, ok := tableRegistry[tableName]
	if !ok {
		return nil, fmt.Errorf("unknown table: %s", tableName)
	}

	instance := entry.Factory()
	t := reflect.TypeOf(instance)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	var fields []model.FieldInfo
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)

		jsonTag := field.Tag.Get("json")
		if jsonTag == "-" || jsonTag == "" {
			continue
		}
		jsonName := strings.Split(jsonTag, ",")[0]

		label := field.Tag.Get("label")
		if label == "" {
			label = jsonName
		}

		gormTag := field.Tag.Get("gorm")
		isPrimaryKey := strings.Contains(gormTag, "primaryKey")

		fieldType := "string"
		switch field.Type.Kind() {
		case reflect.Uint, reflect.Uint32, reflect.Uint64, reflect.Int, reflect.Int32, reflect.Int64:
			fieldType = "number"
		}
		if field.Type.String() == "time.Time" {
			fieldType = "time"
		}

		// json:"-" 的字段不在这里（已跳过），但 password 在 json tag 中用 "-"
		// 需要处理：hidden 字段（如 password）需要单独加入
		isHidden := false

		editable := !isPrimaryKey && jsonName != "created_at"

		fields = append(fields, model.FieldInfo{
			Name:     jsonName,
			Type:     fieldType,
			Editable: editable,
			Hidden:   isHidden,
			Label:    label,
		})
	}

	// 特殊处理 admin 表的 password 字段（json:"-" 被跳过了，但创建时需要）
	if tableName == "admin" {
		// 在 fields 中插入 password 字段
		pwdField := model.FieldInfo{
			Name:     "password",
			Type:     "string",
			Editable: true,
			Hidden:   true,
			Label:    "密码",
		}
		// 插入到 username 后面
		for i, f := range fields {
			if f.Name == "username" {
				newFields := append(fields[:i+1], append([]model.FieldInfo{pwdField}, fields[i+1:]...)...)
				return newFields, nil
			}
		}
		fields = append(fields, pwdField)
	}

	return fields, nil
}

// GetTables 返回所有表的字段元信息
func GetTables(c *gin.Context) {
	if globalDB == nil {
		c.JSON(http.StatusOK, model.ApiResponse{
			Code:    1,
			Message: "请先完成数据库初始化连接",
		})
		return
	}

	var tables []model.TableInfo
	for name, entry := range tableRegistry {
		fields, err := getTableFields(name)
		if err != nil {
			continue
		}
		tables = append(tables, model.TableInfo{
			Name:   name,
			Label:  entry.Label,
			Fields: fields,
		})
	}

	c.JSON(http.StatusOK, model.ApiResponse{
		Code:    0,
		Message: "success",
		Data:    tables,
	})
}

// QueryRecords 分页查询记录
func QueryRecords(c *gin.Context) {
	if globalDB == nil {
		c.JSON(http.StatusOK, model.ApiResponse{Code: 1, Message: "请先完成数据库初始化连接"})
		return
	}

	var req model.QueryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.ApiResponse{Code: 1, Message: "参数错误: " + err.Error()})
		return
	}

	entry, ok := tableRegistry[req.Table]
	if !ok {
		c.JSON(http.StatusOK, model.ApiResponse{Code: 1, Message: "无效的表名"})
		return
	}

	if req.Page < 1 {
		req.Page = 1
	}
	if req.Size < 1 {
		req.Size = 10
	}

	modelInstance := entry.Factory()
	query := globalDB.Model(modelInstance)

	// 模糊搜索：仅对 string 类型字段
	if req.Search != "" {
		fields, _ := getTableFields(req.Table)
		var conditions []string
		var args []interface{}
		for _, f := range fields {
			if f.Type == "string" && !f.Hidden {
				conditions = append(conditions, fmt.Sprintf("%s ILIKE ?", f.Name))
				args = append(args, "%"+req.Search+"%")
			}
		}
		if len(conditions) > 0 {
			query = query.Where(strings.Join(conditions, " OR "), args...)
		}
	}

	var total int64
	query.Count(&total)

	var results []map[string]interface{}
	offset := (req.Page - 1) * req.Size
	query.Offset(offset).Limit(req.Size).Find(&results)

	c.JSON(http.StatusOK, model.ApiResponse{
		Code:    0,
		Message: "success",
		Data: model.QueryResponse{
			List:  results,
			Total: total,
			Page:  req.Page,
			Size:  req.Size,
		},
	})
}

// CreateRecord 新增记录
func CreateRecord(c *gin.Context) {
	if globalDB == nil {
		c.JSON(http.StatusOK, model.ApiResponse{Code: 1, Message: "请先完成数据库初始化连接"})
		return
	}

	var req model.CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.ApiResponse{Code: 1, Message: "参数错误: " + err.Error()})
		return
	}

	entry, ok := tableRegistry[req.Table]
	if !ok {
		c.JSON(http.StatusOK, model.ApiResponse{Code: 1, Message: "无效的表名"})
		return
	}

	modelInstance := entry.Factory()

	// 特殊处理 admin 表：需要把 password 字段从 fields 中取出
	if req.Table == "admin" {
		admin := modelInstance.(*model.Admin)
		if v, ok := req.Fields["username"]; ok {
			admin.Username = fmt.Sprintf("%v", v)
		}
		if v, ok := req.Fields["password"]; ok {
			admin.Password = fmt.Sprintf("%v", v)
		}
		if v, ok := req.Fields["role"]; ok {
			admin.Role = fmt.Sprintf("%v", v)
		}
	} else {
		jsonBytes, _ := json.Marshal(req.Fields)
		json.Unmarshal(jsonBytes, modelInstance)
	}

	if err := globalDB.Create(modelInstance).Error; err != nil {
		c.JSON(http.StatusOK, model.ApiResponse{Code: 1, Message: "创建失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.ApiResponse{
		Code:    0,
		Message: "创建成功",
		Data:    modelInstance,
	})
}

// UpdateRecord 更新记录
func UpdateRecord(c *gin.Context) {
	if globalDB == nil {
		c.JSON(http.StatusOK, model.ApiResponse{Code: 1, Message: "请先完成数据库初始化连接"})
		return
	}

	var req model.UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.ApiResponse{Code: 1, Message: "参数错误: " + err.Error()})
		return
	}

	entry, ok := tableRegistry[req.Table]
	if !ok {
		c.JSON(http.StatusOK, model.ApiResponse{Code: 1, Message: "无效的表名"})
		return
	}

	if req.ID == 0 {
		c.JSON(http.StatusOK, model.ApiResponse{Code: 1, Message: "缺少记录ID"})
		return
	}

	modelInstance := entry.Factory()
	result := globalDB.Model(modelInstance).Where("id = ?", req.ID).Updates(req.Fields)
	if result.Error != nil {
		c.JSON(http.StatusOK, model.ApiResponse{Code: 1, Message: "更新失败: " + result.Error.Error()})
		return
	}

	c.JSON(http.StatusOK, model.ApiResponse{
		Code:    0,
		Message: "更新成功",
		Data:    map[string]interface{}{"rows_affected": result.RowsAffected},
	})
}

// DeleteRecord 删除记录
func DeleteRecord(c *gin.Context) {
	if globalDB == nil {
		c.JSON(http.StatusOK, model.ApiResponse{Code: 1, Message: "请先完成数据库初始化连接"})
		return
	}

	var req model.DeleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.ApiResponse{Code: 1, Message: "参数错误: " + err.Error()})
		return
	}

	entry, ok := tableRegistry[req.Table]
	if !ok {
		c.JSON(http.StatusOK, model.ApiResponse{Code: 1, Message: "无效的表名"})
		return
	}

	if req.ID == 0 {
		c.JSON(http.StatusOK, model.ApiResponse{Code: 1, Message: "缺少记录ID"})
		return
	}

	modelInstance := entry.Factory()
	result := globalDB.Where("id = ?", req.ID).Delete(modelInstance)
	if result.Error != nil {
		c.JSON(http.StatusOK, model.ApiResponse{Code: 1, Message: "删除失败: " + result.Error.Error()})
		return
	}

	c.JSON(http.StatusOK, model.ApiResponse{
		Code:    0,
		Message: "删除成功",
		Data:    map[string]interface{}{"rows_affected": result.RowsAffected},
	})
}

// ---- 保留原有 handler ----

func CheckPgSQL(c *gin.Context) {
	c.JSON(http.StatusOK, model.ApiResponse{Code: 0, Message: "请直接使用初始化功能进行连接测试"})
}

func ClearCache(c *gin.Context) {
	addLog("info", "正在清除本地缓存...")
	addLog("success", "本地缓存已清除。")
	c.JSON(http.StatusOK, model.ApiResponse{Code: 0, Message: "缓存已清除", Data: logs})
}

func GetLogs(c *gin.Context) {
	c.JSON(http.StatusOK, model.ApiResponse{Code: 0, Message: "success", Data: logs})
}

func addLog(logType, message string) {
	logs = append(logs, model.LogMessage{
		Type:    logType,
		Message: message,
	})
}
