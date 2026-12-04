package router

import (
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
	"os"
	"github.com/guohuiyuan/go-music-api/handler"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/guohuiyuan/go-music-api/docs"
)

func SetupRouter() *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Header("Referrer-Policy", "no-referrer")
		password := os.Getenv("MUSIC_API_PASSWORD")
		if len(password) < 24 {
			c.AbortWithStatus(http.StatusServiceUnavailable)
			return
		}
		user, supplied, ok := c.Request.BasicAuth()
		want, got := sha256.Sum256([]byte(password)), sha256.Sum256([]byte(supplied))
		if !ok || user != "music" || subtle.ConstantTimeCompare(want[:], got[:]) != 1 {
			c.Header("WWW-Authenticate", `Basic realm="Private Music API", charset="UTF-8"`)
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		c.Next()
	})

	// Swagger UI uses the current browser origin instead of localhost.
	docs.SwaggerInfo.Host = ""
	docs.SwaggerInfo.Schemes = []string{}
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// ==========================================
	// 标准化 API 路由 (推荐外部项目接入使用)
	// ==========================================
	api := r.Group("/api/v1")
	{
		// 1. 系统配置
		sys := api.Group("/system")
		{
			sys.GET("/qr_login/sources", handler.GetQRLoginSources)
			sys.POST("/qr_login/:source", handler.CreateQRLogin)
			sys.GET("/qr_login/:source", handler.CheckQRLogin)
		}

		// 2. 单曲相关 (Music)
		music := api.Group("/music")
		{
			music.GET("/search", handler.UnifiedSearch)         // 综合搜索(支持链接解析与多源)
			music.GET("/url", handler.GetMusicUrl)              // 获取音频直链
			music.GET("/stream", handler.StreamMusic)           // 代理音频流(含soda解密) / 下载音频
			music.GET("/inspect", handler.InspectMusic)         // 探测音频大小与码率
			music.GET("/switch", handler.SwitchSource)          // 智能切换可用音源
			music.GET("/lyric", handler.GetLyric)               // 获取 JSON 格式歌词
			music.GET("/lyric/file", handler.DownloadLyricFile) // 下载 .lrc 歌词文件
			music.GET("/cover", handler.ProxyCover)             // 代理/下载封面图防盗链
			music.GET("/qualities", handler.GetAudioQualities)  // 查询平台音质档位与当前账号可用档位
		}

		// 3. 歌单相关 (Playlist)
		playlist := api.Group("/playlist")
		{
			playlist.GET("/detail", handler.GetPlaylistDetail)
			playlist.GET("/recommend", handler.GetRecommendPlaylists)
			playlist.GET("/categories", handler.GetPlaylistCategories)
			playlist.GET("/category", handler.GetCategoryPlaylists)
			playlist.GET("/user", handler.GetUserPlaylists)
		}

		album := api.Group("/album")
		{
			album.GET("/detail", handler.GetAlbumDetail)
		}

		ranking := api.Group("/ranking")
		{
			ranking.GET("/toplists", handler.GetTopLists)
			ranking.GET("/toplist", handler.GetTopListSongs)
			ranking.GET("/hot", handler.GetHotSongs)
		}
	}

	// ==========================================
	// 兼容 server.go 专属路由组
	// ==========================================
	// 改组路由完全模拟了原 server.go 暴露的接口路径，并复用上述增强版 handler。
	// 直接挂载即可无缝衔接原有的网页前端。
	compat := r.Group("/music")
	{
		compat.GET("/qr_login/sources", handler.GetQRLoginSources)
		compat.POST("/qr_login/:source", handler.CreateQRLogin)
		compat.GET("/qr_login/:source", handler.CheckQRLogin)

		compat.GET("/search", handler.UnifiedSearch)            // 对应 server.go 的 /search
		compat.GET("/playlist", handler.GetPlaylistDetail)      // 对应 server.go 的 /playlist
		compat.GET("/album", handler.GetAlbumDetail)            // 对应 server.go 的 /album
		compat.GET("/recommend", handler.GetRecommendPlaylists) // 对应 server.go 的 /recommend
		compat.GET("/playlist_categories", handler.GetPlaylistCategories)
		compat.GET("/category_playlists", handler.GetCategoryPlaylists)
		compat.GET("/user_playlists", handler.GetUserPlaylists)

		compat.GET("/inspect", handler.InspectMusic)           // 对应 server.go 的 /inspect
		compat.GET("/switch_source", handler.SwitchSource)     // 对应 server.go 的 /switch_source
		compat.GET("/download", handler.StreamMusic)           // 对应 server.go 的 /download
		compat.GET("/download_lrc", handler.DownloadLyricFile) // 对应 server.go 的 /download_lrc
		compat.GET("/download_cover", handler.ProxyCover)      // 对应 server.go 的 /download_cover
		compat.GET("/lyric", handler.GetLyricText)             // 对应 server.go 的 /lyric (纯文本返回)
		compat.GET("/toplists", handler.GetTopLists)
		compat.GET("/toplist_songs", handler.GetTopListSongs)
		compat.GET("/hot_songs", handler.GetHotSongs)
		compat.GET("/qualities", handler.GetAudioQualities)
	}

	return r
}
