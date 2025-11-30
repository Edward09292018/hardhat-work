package server

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"erc20-backend/api"
	"erc20-backend/controller"
	"erc20-backend/mapper"
	"erc20-backend/module"
	"erc20-backend/schedule"
	"erc20-backend/service"
	"erc20-backend/utils"
)

// Server 服务器
type Server struct {
	config               *module.Config
	dbConn               *module.Connection
	bloomFilter          *utils.BloomFilter
	balanceSvc           *service.BalanceService
	pointsSvc            *service.PointsService
	trackerSvc           *service.TrackerService
	userBalanceMapper    *mapper.UserBalanceMapper
	balanceHistoryMapper *mapper.BalanceHistoryMapper
	userPointsMapper     *mapper.UserPointsMapper
	pointsHistoryMapper  *mapper.PointsHistoryMapper
	balanceController    *controller.BalanceController
	pointsController     *controller.PointsController
	trackerController    *controller.TrackerController
	walletController     *controller.WalletController
	tokenController      *controller.TokenController
	walletSvc            *service.WalletService
	tokenSvc             *service.TokenService
	scheduler            *utils.Scheduler
}

// NewServer 创建服务器
func NewServer(cfg *module.Config) (*Server, error) {
	// 初始化 Redis 布隆过滤器
	bloomFilter, err := utils.NewBloomFilter(cfg.Redis)
	if err != nil {
		return nil, fmt.Errorf("初始化布隆过滤器失败: %v", err)
	}
	log.Println("Redis 布隆过滤器连接成功")

	// 初始化数据库
	dbConn, err := utils.NewConnection(cfg.MySQL)
	if err != nil {
		bloomFilter.Close()
		return nil, fmt.Errorf("初始化数据库失败: %v", err)
	}
	log.Println("MySQL 数据库连接成功")

	// 创建 Mapper 层（一张表一个 mapper）
	userBalanceMapper := mapper.NewUserBalanceMapper(dbConn)
	balanceHistoryMapper := mapper.NewBalanceHistoryMapper(dbConn)
	userPointsMapper := mapper.NewUserPointsMapper(dbConn)
	pointsHistoryMapper := mapper.NewPointsHistoryMapper(dbConn)

	// 创建服务层
	balanceSvc := service.NewBalanceService(userBalanceMapper, balanceHistoryMapper)
	pointsSvc := service.NewPointsService(userBalanceMapper, balanceHistoryMapper, userPointsMapper, pointsHistoryMapper)

	// 创建事件追踪服务（同时获取 ethclient 用于链上查询）
	trackerSvc, err := service.NewTrackerService(cfg, balanceSvc, bloomFilter)
	if err != nil {
		dbConn.DB.Close()
		bloomFilter.Close()
		return nil, fmt.Errorf("创建事件追踪服务失败: %v", err)
	}

	// 设置 BalanceService 的合约信息，使其能够从链上查询余额
	// 从 TrackerService 获取 client 和合约地址
	if err := balanceSvc.SetContractInfo(trackerSvc.GetClient(), cfg.ContractAddr); err != nil {
		log.Printf("警告: 设置 BalanceService 合约信息失败: %v", err)
		log.Printf("将无法从链上实时查询余额，只能查询数据库中的记录")
	}

	// 创建钱包服务
	walletSvc, err := service.NewWalletService(cfg.RPCURL, balanceSvc, pointsSvc)
	if err != nil {
		dbConn.DB.Close()
		bloomFilter.Close()
		trackerSvc.Close()
		return nil, fmt.Errorf("创建钱包服务失败: %v", err)
	}

	// 创建代币操作服务
	tokenSvc, err := service.NewTokenService(cfg, trackerSvc.GetClient())
	if err != nil {
		dbConn.DB.Close()
		bloomFilter.Close()
		trackerSvc.Close()
		walletSvc.Close()
		return nil, fmt.Errorf("创建代币操作服务失败: %v", err)
	}

	// 创建控制器层
	balanceController := controller.NewBalanceController(balanceSvc)
	balanceController.SetBalanceHistoryMapper(balanceHistoryMapper) // 设置 Mapper 以支持历史记录查询
	pointsController := controller.NewPointsController(pointsSvc)
	trackerController := controller.NewTrackerController(trackerSvc)
	walletController := controller.NewWalletController(walletSvc)
	tokenController := controller.NewTokenController(tokenSvc)

	return &Server{
		config:               cfg,
		dbConn:               dbConn,
		bloomFilter:          bloomFilter,
		balanceSvc:           balanceSvc,
		pointsSvc:            pointsSvc,
		trackerSvc:           trackerSvc,
		userBalanceMapper:    userBalanceMapper,
		balanceHistoryMapper: balanceHistoryMapper,
		userPointsMapper:     userPointsMapper,
		pointsHistoryMapper:  pointsHistoryMapper,
		balanceController:    balanceController,
		pointsController:     pointsController,
		trackerController:    trackerController,
		walletController:     walletController,
		tokenController:      tokenController,
		walletSvc:             walletSvc,
		tokenSvc:              tokenSvc,
	}, nil
}

// Start 启动服务器
func (s *Server) Start(rebuildOnly bool) error {
	// 创建上下文
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 处理中断信号
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// 从历史区块重建余额
	if err := s.trackerController.RebuildBalancesFromHistory(ctx, s.config.StartBlock); err != nil {
		log.Printf("重建余额失败: %v", err)
	}

	// 打印当前余额
	s.balanceController.PrintBalances()

	// 打印当前积分
	s.pointsController.PrintAllPoints()

	// 如果只是重建，则退出
	if rebuildOnly {
		fmt.Println("\n余额重建完成，退出程序")
		return nil
	}

	// 启动监听新事件的 goroutine
	go func() {
		if err := s.trackerController.WatchNewEvents(ctx); err != nil {
			log.Printf("监听事件失败: %v", err)
		}
	}()

	// 初始化任务调度器
	s.scheduler = utils.NewScheduler()

	// 设置定时任务
	if err := schedule.SetupTasks(
		s.scheduler,
		s.pointsSvc,
		s.balanceController,
		s.pointsController,
		s.dbConn,
		&s.config.Schedule,
	); err != nil {
		log.Printf("设置定时任务失败: %v", err)
	} else {
		// 启动任务调度器
		s.scheduler.Start(ctx)
		log.Println("任务调度器已启动")
	}

	// 启动 HTTP API 服务器
	router := api.SetupRouter(s.balanceController, s.pointsController, s.trackerController, s.walletController, s.tokenController, s.config)
	apiPort := ":8080"
	go func() {
		log.Printf("HTTP API 服务器启动在端口 %s", apiPort)
		log.Printf("API 文档: http://localhost%s/api/v1/health", apiPort)
		if err := http.ListenAndServe(apiPort, router); err != nil && err != http.ErrServerClosed {
			log.Printf("HTTP 服务器启动失败: %v", err)
		}
	}()

	// 注意：定期打印余额和积分的任务已移到 schedule 中，通过配置文件控制

	fmt.Println("\n服务运行中，按 Ctrl+C 退出...")
	fmt.Println("功能说明：")
	fmt.Println("  - 实时追踪 ERC20 Transfer 事件")
	fmt.Println("  - 记录所有余额变化到数据库")
	fmt.Println("  - 每小时自动计算用户积分（余额 * 0.05）")

	// 等待中断信号
	<-sigChan
	fmt.Println("\n正在关闭服务...")
	cancel()

	// 最终打印余额和积分
	fmt.Println("\n=== 最终余额状态 ===")
	s.balanceController.PrintBalances()
	fmt.Println("\n=== 最终积分状态 ===")
	s.pointsController.PrintAllPoints()

	return nil
}

// Close 关闭服务器
func (s *Server) Close() {
	if s.scheduler != nil {
		s.scheduler.Stop()
	}
	if s.walletSvc != nil {
		s.walletSvc.Close()
	}
	if s.trackerSvc != nil {
		s.trackerSvc.Close()
	}
	if s.dbConn != nil {
		s.dbConn.DB.Close()
	}
	if s.bloomFilter != nil {
		s.bloomFilter.Close()
	}
}
