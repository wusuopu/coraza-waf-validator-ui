package api

import (
	"io/fs"
	"net/http"

	"coraza-lab/internal/examples"
	"coraza-lab/internal/waf"
	"github.com/gin-gonic/gin"
)

func New(assets fs.FS) *gin.Engine {
	router := gin.New()
	router.Use(gin.CustomRecovery(func(c *gin.Context, _ any) {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Unexpected server error; see server logs"})
	}))
	router.GET("/", gin.WrapH(http.FileServer(http.FS(assets))))
	router.StaticFileFS("/styles.css", "styles.css", http.FS(assets))
	router.StaticFS("/js", http.FS(assetsDir(assets, "js")))
	router.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	api := router.Group("/api")
	api.GET("/meta", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"versions": waf.Versions(), "defaults": examples.Defaults()})
	})
	api.GET("/examples", func(c *gin.Context) { c.JSON(http.StatusOK, examples.All()) })
	api.POST("/validate", validate)
	api.POST("/evaluate", evaluate)
	return router
}

func assetsDir(assets fs.FS, dir string) fs.FS {
	sub, err := fs.Sub(assets, dir)
	if err != nil {
		panic(err)
	}
	return sub
}
