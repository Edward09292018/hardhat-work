package api

import (
	"strconv"

	"erc20-backend/controller"
	"erc20-backend/module"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// SetupRouter 设置路由
func SetupRouter(
	balanceController *controller.BalanceController,
	pointsController *controller.PointsController,
	trackerController *controller.TrackerController,
	walletController *controller.WalletController,
	tokenController *controller.TokenController,
	config *module.Config,
) *gin.Engine {
	// 设置 Gin 模式
	gin.SetMode(gin.ReleaseMode)

	router := gin.Default()

	// 配置 CORS，允许前端跨域访问
	corsConfig := cors.DefaultConfig()
	corsConfig.AllowAllOrigins = true
	corsConfig.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	corsConfig.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization"}
	router.Use(cors.New(corsConfig))

	// API 路由组
	api := router.Group("/api/v1")
	{
		// 余额相关接口
		balance := api.Group("/balance")
		{
			balance.GET("/:address", func(c *gin.Context) {
				address := c.Param("address")
				balance, err := balanceController.GetBalance(address)
				if err != nil {
					c.JSON(500, gin.H{"error": err.Error()})
					return
				}
				c.JSON(200, gin.H{
					"address": address,
					"balance": balance.String(),
				})
			})
			balance.GET("/all", func(c *gin.Context) {
				balances, err := balanceController.GetAllBalances()
				if err != nil {
					c.JSON(500, gin.H{"error": err.Error()})
					return
				}
				// 转换为字符串格式
				result := make(map[string]string)
				for addr, bal := range balances {
					result[addr] = bal.String()
				}
				c.JSON(200, gin.H{"balances": result})
			})
			balance.GET("/history/:address", func(c *gin.Context) {
				address := c.Param("address")
				limitStr := c.DefaultQuery("limit", "100")
				limit, err := strconv.Atoi(limitStr)
				if err != nil {
					limit = 100
				}
				// 从 DAO 层获取历史记录
				history, err := balanceController.GetBalanceHistory(address, limit)
				if err != nil {
					c.JSON(500, gin.H{"error": err.Error()})
					return
				}
				// 转换为 JSON 格式
				historyList := make([]gin.H, 0, len(history))
				for _, record := range history {
					historyList = append(historyList, gin.H{
						"address":          record.Address,
						"block_number":     record.BlockNumber,
						"transaction_hash": record.TransactionHash,
						"from_address":     record.FromAddress,
						"to_address":       record.ToAddress,
						"amount":           record.Amount.String(),
						"operation_type":   record.OperationType,
						"balance_before":   record.BalanceBefore.String(),
						"balance_after":    record.BalanceAfter.String(),
						"created_at":       record.CreatedAt.Format("2006-01-02 15:04:05"),
					})
				}
				c.JSON(200, gin.H{
					"address": address,
					"limit":   limit,
					"count":   len(historyList),
					"history": historyList,
				})
			})
		}

		// 积分相关接口
		points := api.Group("/points")
		{
			points.GET("/:address", func(c *gin.Context) {
				address := c.Param("address")
				points, err := pointsController.GetUserPoints(address)
				if err != nil {
					c.JSON(500, gin.H{"error": err.Error()})
					return
				}
				c.JSON(200, gin.H{
					"address": address,
					"points":  points.String(),
				})
			})
			points.GET("/all", func(c *gin.Context) {
				points, err := pointsController.GetAllUserPoints()
				if err != nil {
					c.JSON(500, gin.H{"error": err.Error()})
					return
				}
				// 转换为字符串格式
				result := make(map[string]string)
				for addr, pts := range points {
					result[addr] = pts.String()
				}
				c.JSON(200, gin.H{"points": result})
			})
			points.POST("/calculate/:address", func(c *gin.Context) {
				address := c.Param("address")
				points, err := pointsController.CalculatePointsForUser(address)
				if err != nil {
					c.JSON(500, gin.H{"error": err.Error()})
					return
				}
				c.JSON(200, gin.H{
					"address": address,
					"points":  points.String(),
				})
			})
		}

		// 钱包信息接口（整合余额和积分）
		wallet := api.Group("/wallet")
		{
			wallet.GET("/:address", func(c *gin.Context) {
				address := c.Param("address")
				info, err := walletController.GetWalletInfo(c.Request.Context(), address)
				if err != nil {
					c.JSON(500, gin.H{"error": err.Error()})
					return
				}
				c.JSON(200, info)
			})
			wallet.POST("/:address/save", func(c *gin.Context) {
				address := c.Param("address")
				info, err := walletController.SaveWalletInfo(c.Request.Context(), address)
				if err != nil {
					c.JSON(500, gin.H{"error": err.Error()})
					return
				}
				c.JSON(200, info)
			})
		}

		// 健康检查
		api.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{"status": "ok"})
		})

		// 配置信息接口（返回合约地址等配置）
		api.GET("/config", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"contract_addr": config.ContractAddr,
				"chain_id":      config.ChainID,
				"rpc_url":       config.RPCURL,
			})
		})

		// 代币操作接口
		token := api.Group("/token")
		{
			// 获取代币信息
			token.GET("/info", func(c *gin.Context) {
				info, err := tokenController.GetTokenInfo(c.Request.Context())
				if err != nil {
					c.JSON(500, gin.H{"error": err.Error()})
					return
				}
				c.JSON(200, info)
			})

			// 获取地址的代币余额
			token.GET("/balance/:address", func(c *gin.Context) {
				address := c.Param("address")
				balance, err := tokenController.GetBalance(c.Request.Context(), address)
				if err != nil {
					c.JSON(500, gin.H{"error": err.Error()})
					return
				}
				c.JSON(200, gin.H{
					"address": address,
					"balance": balance.String(),
				})
			})

			// 准备 mint 交易（返回交易数据，由前端签名）
			token.POST("/prepare/mint", func(c *gin.Context) {
				var req struct {
					To     string `json:"to" binding:"required"`
					Amount string `json:"amount" binding:"required"`
				}
				if err := c.ShouldBindJSON(&req); err != nil {
					c.JSON(400, gin.H{"error": err.Error()})
					return
				}
				txData, err := tokenController.PrepareMint(c.Request.Context(), req.To, req.Amount)
				if err != nil {
					c.JSON(500, gin.H{"error": err.Error()})
					return
				}
				c.JSON(200, txData)
			})

			// 准备 transfer 交易
			token.POST("/prepare/transfer", func(c *gin.Context) {
				var req struct {
					To     string `json:"to" binding:"required"`
					Amount string `json:"amount" binding:"required"`
				}
				if err := c.ShouldBindJSON(&req); err != nil {
					c.JSON(400, gin.H{"error": err.Error()})
					return
				}
				txData, err := tokenController.PrepareTransfer(c.Request.Context(), req.To, req.Amount)
				if err != nil {
					c.JSON(500, gin.H{"error": err.Error()})
					return
				}
				c.JSON(200, txData)
			})

			// 准备 burn 交易
			token.POST("/prepare/burn", func(c *gin.Context) {
				var req struct {
					Amount string `json:"amount" binding:"required"`
				}
				if err := c.ShouldBindJSON(&req); err != nil {
					c.JSON(400, gin.H{"error": err.Error()})
					return
				}
				txData, err := tokenController.PrepareBurn(c.Request.Context(), req.Amount)
				if err != nil {
					c.JSON(500, gin.H{"error": err.Error()})
					return
				}
				c.JSON(200, txData)
			})

			// 获取合约所有者地址
			token.GET("/owner", func(c *gin.Context) {
				owner, err := tokenController.GetOwner(c.Request.Context())
				if err != nil {
					c.JSON(500, gin.H{"error": err.Error()})
					return
				}
				c.JSON(200, gin.H{"owner": owner})
			})
		}
	}

	return router
}
