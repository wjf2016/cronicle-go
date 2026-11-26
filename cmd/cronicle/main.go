package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strings"
	"syscall"
	"time"

	croniclego "cronicle-go"
	"cronicle-go/internal/auth"
	"cronicle-go/internal/config"
	"cronicle-go/internal/scheduler"
	"cronicle-go/internal/server"
	"cronicle-go/internal/storage"
)

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "__runner":
			runDetachedSubcommand(os.Args[2:])
			return
		case "version":
			fmt.Printf("cronicle %s (%s/%s)\n", server.AppVersion, runtime.GOOS, runtime.GOARCH)
			return
		}
	}

	var (
		cfgPath    string
		listenAddr string
		port       int
		dataDir    string
		baseURL    string
		tlsCert    string
		tlsKey     string
		noOpen     bool
		debug      bool
		showVer    bool
	)

	fs := flag.NewFlagSet("cronicle", flag.ExitOnError)
	fs.StringVar(&cfgPath, "config", "", "配置文件路径 (支持 .yaml / .yml / .json)")
	fs.StringVar(&cfgPath, "c", "", "配置文件路径 (简写)")
	fs.StringVar(&listenAddr, "listen", "", "监听网卡地址，仅支持 127.0.0.1 或 0.0.0.0")
	fs.StringVar(&listenAddr, "l", "", "监听网卡地址 (简写)")
	fs.IntVar(&port, "port", 0, "HTTP/HTTPS 监听端口")
	fs.IntVar(&port, "p", 0, "监听端口 (简写)")
	fs.StringVar(&dataDir, "data-dir", "", "数据目录路径")
	fs.StringVar(&dataDir, "d", "", "数据目录路径 (简写)")
	fs.StringVar(&baseURL, "base-url", "", "外部访问基地址")
	fs.StringVar(&tlsCert, "tls-cert", "", "TLS 证书路径")
	fs.StringVar(&tlsKey, "tls-key", "", "TLS 私钥路径")
	fs.BoolVar(&noOpen, "no-open", false, "启动后不自动打开浏览器")
	fs.BoolVar(&debug, "debug", false, "启用调试日志")
	fs.BoolVar(&showVer, "version", false, "显示版本信息")
	fs.BoolVar(&showVer, "v", false, "显示版本信息 (简写)")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Cronicle Go %s - 单机定时任务调度与执行平台\n\n用法:\n  cronicle [参数]\n  cronicle version\n\n参数:\n", server.AppVersion)
		fs.PrintDefaults()
	}

	_ = fs.Parse(os.Args[1:])

	if showVer {
		fmt.Printf("cronicle %s (%s/%s)\n", server.AppVersion, runtime.GOOS, runtime.GOARCH)
		return
	}

	cfg, cfgCreated, err := config.LoadOrInit(config.CLIOverrides{
		ConfigPath:  cfgPath,
		ListenAddr:  listenAddr,
		Port:        port,
		DataDir:     dataDir,
		BaseAppURL:  baseURL,
		TLSCertFile: tlsCert,
		TLSKeyFile:  tlsKey,
		NoOpen:      noOpen,
		Debug:       debug,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "配置错误: %v\n", err)
		os.Exit(1)
	}

	logLevel := slog.LevelInfo
	if cfg.DebugLevel >= 8 {
		logLevel = slog.LevelDebug
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: logLevel})))

	if cfgCreated {
		slog.Info("未检测到配置文件，已自动生成默认配置", "path", cfg.ConfigFilePath)
	}

	store, initAdminPass, err := storage.Open(cfg.DBPath, cfg.LogDir, cfg.JobDataExpireDays)
	if err != nil {
		fmt.Fprintf(os.Stderr, "数据库初始化失败: %v\n", err)
		os.Exit(1)
	}
	defer store.Close()

	authMgr := auth.NewManager(store, cfg)
	wsHub := server.NewWSHub(authMgr)
	engine := scheduler.NewEngine(cfg, store, wsHub)

	frontendFS, err := croniclego.FrontendFS()
	if err != nil {
		slog.Warn("加载内嵌前端静态资源失败", "err", err)
	}

	srv := server.New(cfg, store, authMgr, engine, wsHub, frontendFS)

	addr := fmt.Sprintf("%s:%d", cfg.ListenAddr, cfg.HTTPPort)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "端口监听失败 (%s): %v\n", addr, err)
		os.Exit(1)
	}

	if err := engine.Start(); err != nil {
		_ = ln.Close()
		fmt.Fprintf(os.Stderr, "调度引擎启动失败: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("============================================================")
	fmt.Printf("  Cronicle Go %s 已启动\n", server.AppVersion)
	fmt.Printf("  配置文件 : %s\n", cfg.ConfigFilePath)
	fmt.Printf("  数据库   : %s\n", cfg.DBPath)
	fmt.Printf("  监听地址 : %s\n", addr)
	fmt.Printf("  访问地址 : %s\n", cfg.BrowserOpenURL())
	if initAdminPass != "" {
		fmt.Println("------------------------------------------------------------")
		fmt.Println("  首次初始化管理员账号 (请妥善保存并登录后及时修改密码):")
		fmt.Println("  用户名   : admin")
		fmt.Printf("  初始密码 : %s\n", initAdminPass)
	}
	fmt.Println("============================================================")

	if cfg.ShouldOpenBrowser() {
		go func(url string) {
			time.Sleep(300 * time.Millisecond)
			if err := openBrowser(url); err != nil {
				slog.Warn("自动打开浏览器失败", "url", url, "err", err)
			}
		}(cfg.BrowserOpenURL())
	}

	errCh := make(chan error, 1)
	go func() {
		if err := srv.ListenAndServe(ln); err != nil && !strings.Contains(err.Error(), "Server closed") {
			errCh <- err
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-sigCh:
		slog.Info("收到退出信号，正在优雅停机...", "signal", sig.String())
	case err := <-errCh:
		slog.Error("HTTP 服务异常退出", "err", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
	engine.Shutdown(ctx)
	slog.Info("Cronicle Go 已安全退出")
}

func runDetachedSubcommand(args []string) {
	fs := flag.NewFlagSet("__runner", flag.ExitOnError)
	var jobMetaPath, queueDir string
	fs.StringVar(&jobMetaPath, "job", "", "job json file path")
	fs.StringVar(&queueDir, "queue-dir", "", "queue dir path")
	_ = fs.Parse(args)
	if jobMetaPath == "" || queueDir == "" {
		os.Exit(2)
	}
	if err := scheduler.RunDetachedWorker(jobMetaPath, queueDir); err != nil {
		fmt.Fprintf(os.Stderr, "detached worker failed: %v\n", err)
		os.Exit(1)
	}
}

func openBrowser(url string) error {
	switch runtime.GOOS {
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		return exec.Command("open", url).Start()
	default:
		return exec.Command("xdg-open", url).Start()
	}
}
