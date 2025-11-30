package schedule

import (
	"erc20-backend/controller"
	"erc20-backend/module"
	"erc20-backend/service"
	"erc20-backend/utils"
)

// SetupTasks 设置所有定时任务
func SetupTasks(
	scheduler *utils.Scheduler,
	pointsSvc *service.PointsService,
	balanceController *controller.BalanceController,
	pointsController *controller.PointsController,
	dbConn *module.Connection,
	cfg *module.ScheduleConfig,
) error {
	// 任务1: 积分计算任务
	if err := scheduler.AddTask(utils.Task{
		Name:     "积分计算",
		CronExpr: cfg.PointsCalculationCron,
		Enabled:  cfg.EnablePointsCalculation,
		Func: func() error {
			return pointsSvc.CalculatePointsForAllUsers()
		},
	}); err != nil {
		return err
	}

	// 任务2: 打印余额和积分状态
	if err := scheduler.AddTask(utils.Task{
		Name:     "打印余额和积分状态",
		CronExpr: cfg.PrintStatusCron,
		Enabled:  cfg.EnablePrintStatus,
		Func: func() error {
			balanceController.PrintBalances()
			pointsController.PrintAllPoints()
			utils.PrintPoolStats(dbConn)
			return nil
		},
	}); err != nil {
		return err
	}

	return nil
}
