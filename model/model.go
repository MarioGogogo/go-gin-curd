package model

import "time"

// InitRequest 接收前端传来的初始化配置
type InitRequest struct {
	PgSQL1 HostConfig `json:"pgsql1"`
}

type HostConfig struct {
	Host     string `json:"host"`
	User     string `json:"user"`
	Password string `json:"password"`
	DBName   string `json:"db_name"`
}

// 数据库实体定义
type Menu struct {
	ID        uint      `gorm:"primaryKey" json:"id" label:"ID"`
	Name      string    `gorm:"size:100;not null" json:"name" label:"名称"`
	Path      string    `gorm:"size:200" json:"path" label:"路径"`
	CreatedAt time.Time `json:"created_at" label:"创建时间"`
}

type Admin struct {
	ID        uint      `gorm:"primaryKey" json:"id" label:"ID"`
	Username  string    `gorm:"size:50;unique;not null" json:"username" label:"用户名"`
	Password  string    `gorm:"size:100;not null" json:"-" label:"密码"`
	Role      string    `gorm:"size:20" json:"role" label:"角色"`
	CreatedAt time.Time `json:"created_at" label:"创建时间"`
}

type CronTask struct {
	ID      uint   `gorm:"primaryKey" json:"id" label:"ID"`
	Name    string `gorm:"size:100" json:"name" label:"任务名称"`
	Spec    string `gorm:"size:50" json:"spec" label:"Cron表达式"`
	Command string `json:"command" label:"命令"`
}

type AuthorizedApi struct {
	ID     uint   `gorm:"primaryKey" json:"id" label:"ID"`
	Name   string `gorm:"size:100" json:"name" label:"名称"`
	Path   string `gorm:"size:200" json:"path" label:"路径"`
	Method string `gorm:"size:10" json:"method" label:"请求方法"`
}

type LogMessage struct {
	Type    string `json:"type"` // success, error, info
	Message string `json:"message"`
}

type ApiResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// ---- 新增结构体 ----

type FieldInfo struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Editable bool   `json:"editable"`
	Hidden   bool   `json:"hidden"`
	Label    string `json:"label"`
}

type TableInfo struct {
	Name   string      `json:"name"`
	Label  string      `json:"label"`
	Fields []FieldInfo `json:"fields"`
}

type QueryRequest struct {
	Table  string `json:"table"`
	Page   int    `json:"page"`
	Size   int    `json:"size"`
	Search string `json:"search,omitempty"`
}

type CreateRequest struct {
	Table  string                 `json:"table"`
	Fields map[string]interface{} `json:"fields"`
}

type UpdateRequest struct {
	Table  string                 `json:"table"`
	ID     uint                   `json:"id"`
	Fields map[string]interface{} `json:"fields"`
}

type DeleteRequest struct {
	Table string `json:"table"`
	ID    uint   `json:"id"`
}

type QueryResponse struct {
	List  []map[string]interface{} `json:"list"`
	Total int64                    `json:"total"`
	Page  int                      `json:"page"`
	Size  int                      `json:"size"`
}
