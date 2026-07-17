package router

import (
	"github.com/gin-gonic/gin"
	"github.com/lejianwen/rustdesk-api/v2/global"
	"github.com/lejianwen/rustdesk-api/v2/http/controller/web"
	"net/http"
)

func WebInit(g *gin.Engine) {
	i := &web.Index{}

	if global.Config.App.WebClient == 1 {
		g.GET("/webclient-config/index.js", i.ConfigJs)
	}

	if global.Config.App.WebClient == 1 {
		g.StaticFS("/webclient", http.Dir(global.Config.Gin.ResourcesPath+"/web"))
		g.StaticFS("/webclient2", http.Dir(global.Config.Gin.ResourcesPath+"/web2"))
	}

	// Панель раздаётся с корня: https://host/ -> admin SPA.
	// Ассеты собраны с base './' -> лежат в /static, иконка в /favicon.ico.
	// /_admin оставлен для обратной совместимости (старые ссылки).
	adminDir := global.Config.Gin.ResourcesPath + "/admin"
	g.StaticFS("/_admin", http.Dir(adminDir))
	g.StaticFS("/static", http.Dir(adminDir+"/static"))
	g.StaticFile("/favicon.ico", adminDir+"/favicon.ico")
	g.GET("/", func(c *gin.Context) {
		c.File(adminDir + "/index.html")
	})
}
