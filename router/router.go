package router

import (
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
	"os"
	"github.com/guohuiyuan/go-music-api/service"
	"github.com/guohuiyuan/go-music-api/handler"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/guohuiyuan/go-music-api/docs"
)

func SetupRouter() *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	// The private API uses explicit Authorization, never ambient cross-origin cookies.
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type")
		c.Header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})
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
	r.GET("/play-test", func(c *gin.Context) {
		c.Header("Content-Security-Policy", "default-src 'self'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data:; media-src https:; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'")
		c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(`<!doctype html><html lang="zh"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>QQ 音乐 Go 测试台</title><style>body{font:16px system-ui;max-width:720px;margin:24px auto;padding:16px;color:#222}section{border:1px solid #ddd;border-radius:12px;padding:16px;margin:14px 0}button,input,select{font:inherit;padding:10px;margin:4px}button{background:#16764d;color:white;border:0;border-radius:7px;cursor:pointer}button:disabled{opacity:.5}input{max-width:90%}pre{white-space:pre-wrap;background:#eef3f0;padding:12px}audio{width:100%}img{max-width:240px}li{padding:5px}a{color:#16764d}</style><h1>Go · QQ 音乐测试台</h1><section><h2>1. 扫码登录</h2><select id="source"><option value="qq">QQ</option><option value="qq_wx">微信</option></select><button id="login">获取二维码</button><button id="stop">停止检测</button><p id="state">等待登录</p><img id="qr" hidden alt="登录二维码"></section><section><h2>2. 搜索歌曲</h2><input id="keyword" value="RIIZE Insomnia"><button id="search">搜索 QQ 音乐</button><p id="searchState"></p><ul id="songs"></ul></section><section><h2>3. 播放测试</h2><input id="mid" value="001dxbD32WNtak" placeholder="歌曲 ID"><button id="play">测试播放</button><p id="track"></p><audio id="audio" controls preload="none"></audio><p><a id="direct" hidden target="_blank" rel="noopener noreferrer">在新标签打开音频</a></p><pre id="diag">等待播放测试</pre><button id="inspect">服务端音频检测</button><pre id="inspection">等待检测</pre></section><section><h2>4. 个人歌单</h2><button id="lists">读取我的歌单</button><p id="listState"></p><ul id="playlists"></ul></section><script>
const $=id=>document.getElementById(id),base='/api/v1';let gen=0,pg=0,selected=null,stage='';const sleep=ms=>new Promise(r=>setTimeout(r,ms));
async function req(path,method='GET'){const r=await fetch(base+path,{method,credentials:'same-origin',cache:'no-store',signal:AbortSignal.timeout(30000)});const j=await r.json().catch(()=>null);if(!r.ok||j?.code!==undefined&&j.code!==200)throw Error('HTTP '+r.status+(typeof j?.msg==='string'?' · '+j.msg:''));if(!j)throw Error('HTTP '+r.status+' · 非 JSON 响应');return j.data??j;}
function stop(){gen++;$('qr').hidden=true;$('qr').removeAttribute('src');$('login').disabled=false;}
$('stop').onclick=()=>{stop();$('state').textContent='已停止检测';};
$('source').onchange=()=>{stop();$('state').textContent='请重新获取二维码';};
$('login').onclick=async()=>{stop();const g=gen,s=$('source').value;$('login').disabled=true;$('state').textContent='正在获取二维码…';try{const d=await req('/system/qr_login/'+s,'POST');if(g!==gen)return;if(!d.key||typeof d.image_url!=='string'||!/^data:image\/(png|jpeg|gif|webp);base64,/i.test(d.image_url))throw Error('没有可显示的二维码');$('qr').src=d.image_url;$('qr').hidden=false;$('state').textContent='请扫码确认';const expiry=Number(d.expires_at)*1000;for(let i=0;i<60&&g===gen;i++){await sleep(2000);if(g!==gen)return;if(expiry>0&&Date.now()>=expiry){$('state').textContent='二维码已过期，请重新获取';return;}const v=await req('/system/qr_login/'+s+'?'+new URLSearchParams({key:d.key}));if(g!==gen)return;const status=String(v.status||'unknown');$('state').textContent='扫码状态：'+status;if(status==='success'){$('state').textContent='登录成功 · '+(v.extra?.cookie_saved==='true'?'凭证已保存':'保存状态未确认');return;}if(['expired','failed','error','cancelled','canceled','refused'].includes(status))return;}$('state').textContent='检测结束，请重新获取二维码';}catch(e){if(g===gen)$('state').textContent='登录检测失败：'+e.message;}finally{if(g===gen){$('qr').hidden=true;$('qr').removeAttribute('src');$('login').disabled=false;}}};
function songRows(list){$('songs').replaceChildren();for(const s of list||[]){if(s.source&&s.source!=='qq')continue;const li=document.createElement('li'),b=document.createElement('button');b.textContent='播放';li.append(document.createTextNode((s.name||s.id)+' · '+(s.artist||'' )+' '),b);b.onclick=()=>{selected=s;$('mid').value=s.id;play();};$('songs').append(li);}}
$('search').onclick=async()=>{$('searchState').textContent='搜索中…';try{const d=await req('/music/search?'+new URLSearchParams({q:$('keyword').value,type:'song',sources:'qq'}));songRows(d.songs);$('searchState').textContent='返回 '+(d.songs||[]).length+' 首';}catch(e){$('searchState').textContent=e.message;}};
$('mid').oninput=()=>{selected=null;};
function params(){const id=$('mid').value.trim();if(!/^[A-Za-z0-9_-]{1,120}$/.test(id))throw Error('歌曲 ID 无效');const q=new URLSearchParams({id,source:'qq',quality:'standard'});if(selected&&String(selected.id)===id){for(const k of ['name','artist','album','album_id','duration','ext'])if(selected[k]!=null)q.set(k,String(selected[k]));if(selected.extra&&typeof selected.extra==='object')q.set('extra',JSON.stringify(selected.extra));}return q;}
async function play(){const g=++pg,a=$('audio');stage='';a.removeAttribute('src');a.load();$('direct').hidden=true;$('play').disabled=true;$('diag').textContent='请求播放链接…';try{const q=params();$('track').textContent=selected?.name||q.get('id');const d=await req('/music/url?'+q);if(g!==pg)return;if(!d.url)throw Error('接口未返回播放链接');const u=new URL(d.url);stage='已获取播放链接 · CDN '+u.hostname+' · 音质 '+(d.quality||'未知');if(u.protocol!=='https:'||u.username||u.password)throw Error('非安全 HTTPS 地址，未加载');$('diag').textContent=stage+'\n加载音频…';$('direct').href=u.href;$('direct').hidden=false;a.src=u.href;try{await a.play();}catch(e){if(g===pg&&!a.error)$('diag').textContent=stage+'\n请手动点击播放 · '+e.name;}}catch(e){if(g===pg)$('diag').textContent=stage+'\n'+e.message;}finally{if(g===pg)$('play').disabled=false;}}
$('play').onclick=play;$('audio').onerror=()=>{if(stage&&$('audio').getAttribute('src'))$('diag').textContent=stage+'\n播放器错误 '+$('audio').error?.code;};$('audio').onplaying=()=>{$('diag').textContent=stage+'\n实际播放成功';};
$('inspect').onclick=async()=>{$('inspect').disabled=true;$('inspection').textContent='检测中…';try{const d=await req('/music/inspect?'+params());$('inspection').textContent='服务端 Range 检测：'+(d.valid?'通过':'未通过')+'\n文件大小：'+(d.size||'未知')+' · 码率：'+(d.bitrate||'未知')+'\n此接口不返回具体 HTTP 状态码';}catch(e){$('inspection').textContent=e.message;}finally{$('inspect').disabled=false;}};
$('lists').onclick=async()=>{$('listState').textContent='读取中…';$('playlists').replaceChildren();try{const d=await req('/playlist/user?source=qq&page=1&limit=30');for(const p of d.playlists||[]){const li=document.createElement('li'),b=document.createElement('button');b.textContent=p.name||p.title||p.id;b.onclick=async()=>{try{const s=await req('/playlist/detail?'+new URLSearchParams({source:'qq',id:p.id}));songRows(s);$('searchState').textContent='歌单歌曲 '+s.length+' 首';$('listState').textContent='已载入歌单，歌曲显示在搜索区域';}catch(e){$('listState').textContent=e.message;}};li.append(b);$('playlists').append(li);}$('listState').textContent='返回 '+(d.playlists||[]).length+' 个歌单';}catch(e){$('listState').textContent=e.message;}};
</script></html>`))
	})


	// ==========================================
	// 标准化 API 路由 (推荐外部项目接入使用)
	// ==========================================
	api := r.Group("/api/v1")
	{
		// 1. 系统配置
		sys := api.Group("/system")
		{
			sys.GET("/qr_login/sources", handler.GetQRLoginSources)
			sys.GET("/qq/status", func(c *gin.Context) {
				c.JSON(200, gin.H{"code": 200, "data": gin.H{"configured": service.CM.Get("qq") != ""}})
			})
			sys.POST("/qq/logout", func(c *gin.Context) {
				service.CM.SetAll(map[string]string{"qq": ""})
				if err := service.CM.Save(); err != nil {
					c.JSON(500, gin.H{"code": 500, "msg": "QQ session persistence failed"})
					return
				}
				c.JSON(200, gin.H{"code": 200})
			})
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
