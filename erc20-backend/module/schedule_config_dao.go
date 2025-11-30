package module

// ScheduleConfig 定时任务配置
type ScheduleConfig struct {
	// 积分计算任务配置
	EnablePointsCalculation bool   `json:"enable_points_calculation"` // 是否启用积分计算任务
	PointsCalculationCron   string `json:"points_calculation_cron"`   // 积分计算任务的 cron 表达式（格式：分 时 日 月 周）

	// 打印状态任务配置
	EnablePrintStatus bool   `json:"enable_print_status"` // 是否启用打印状态任务
	PrintStatusCron   string `json:"print_status_cron"`   // 打印状态任务的 cron 表达式（格式：分 时 日 月 周）
}

