package main

import (
	"go-gin-curd/handler"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	r.LoadHTMLGlob("templates/*")
	r.Static("/static", "./static")

	r.GET("/", handler.Index)
	r.GET("/api/check/pgsql", handler.CheckPgSQL)
	r.POST("/api/init", handler.InitProject)
	r.POST("/api/clear-cache", handler.ClearCache)
	r.GET("/api/tables", handler.GetTables)
	r.POST("/api/crud/query", handler.QueryRecords)
	r.POST("/api/crud/create", handler.CreateRecord)
	r.POST("/api/crud/update", handler.UpdateRecord)
	r.POST("/api/crud/delete", handler.DeleteRecord)
	r.GET("/api/logs", handler.GetLogs)

	r.Run(":7070")
}
