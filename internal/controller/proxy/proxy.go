package proxy

import (
	"educode/internal/consts"
	"educode/internal/controller"
	"educode/internal/dao"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
	"sync"
	"time"

	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcache"
)

var (
	proxyCache     sync.Map
	proxyTransport = &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 60 * time.Second,
		}).DialContext,
		MaxIdleConns:        200,
		MaxIdleConnsPerHost: 100,
		IdleConnTimeout:     90 * time.Second,
	}
	c = gcache.NewWithAdapter(gcache.NewAdapterRedis(g.Redis("proxyAuth")))
)

func ProxyServer(r *ghttp.Request) {
	var (
		proxyToPath  = "/" + r.GetRouter("path").String()
		port         = r.GetRouter("port").String()
		workspaceIdS = r.GetRouter("id").String()
		targetHost   = "workspace-" + workspaceIdS + "-0." + "workspace-" + workspaceIdS + "." + consts.Namespace + ".svc.cluster.local:" + port
		ctx          = r.Context()
		userId       = controller.GetUserIdFromCtx(ctx)
		key          = strconv.Itoa(int(userId)) + targetHost
	)
	if userId == 0 {
		r.Response.WriteStatusExit(http.StatusForbidden)
	}
	v, err := c.Get(ctx, key)
	var ok bool = false
	if err != nil {
		g.Log().Warning(ctx, "auth with cache error: ", err)
	}
	if err == nil && !v.IsNil() {
		ok = v.Bool()
	} else {
		workspaceId, err := strconv.Atoi(workspaceIdS)
		if err != nil {
			g.Log().Warning(ctx, "get workspaceId error: ", err)
		}
		workspace, err := dao.Workspaces.GetWorkspaceById(ctx, uint64(workspaceId))
		if err != nil {
			g.Log().Warning(ctx, "auth with db error: ", err)
		} else if workspace == nil {
			c.Set(ctx, key, ok, time.Second*30)
		} else if workspace.UserId == userId {
			ok = true
			c.Set(ctx, key, ok, time.Hour)
		} else {
			c.Set(ctx, key, ok, time.Hour)
		}
	}
	if !ok {
		r.Response.WriteStatusExit(http.StatusForbidden)
	}

	var proxy *httputil.ReverseProxy
	if p, ok := proxyCache.Load(targetHost); ok {
		proxy = p.(*httputil.ReverseProxy)
	} else {
		targetURL, _ := url.Parse("http://" + targetHost)
		newProxy := httputil.NewSingleHostReverseProxy(targetURL)

		newProxy.Transport = proxyTransport

		p, _ = proxyCache.LoadOrStore(targetHost, newProxy)
		proxy = newProxy
	}

	r.Request.URL.Path = proxyToPath
	g.Log().Debugf(r.Context(), "proxy:%s -> %s%s", r.Request.URL.Path, targetHost, proxyToPath)
	r.MakeBodyRepeatableRead(false)
	proxy.ServeHTTP(r.Response.Writer, r.Request)
}
