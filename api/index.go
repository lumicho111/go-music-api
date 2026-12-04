package handler

import (
 "net/http"
 "sync"
 "github.com/guohuiyuan/go-music-api/router"
)
var once sync.Once
var app http.Handler
func Handler(w http.ResponseWriter, r *http.Request) {
 once.Do(func(){app=router.SetupRouter()})
 app.ServeHTTP(w,r)
}
