package utils

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/robfig/cron/v3"
)

// TaskFunc 任务函数类型
type TaskFunc func() error

// Task 定时任务
type Task struct {
	Name     string   // 任务名称
	CronExpr string   // Crontab 表达式
	Func     TaskFunc // 任务函数
	Enabled  bool     // 是否启用
}

// Scheduler 任务调度器
type Scheduler struct {
	cron  *cron.Cron
	tasks map[string]cron.EntryID
}

// NewScheduler 创建任务调度器
func NewScheduler() *Scheduler {
	// 使用秒级精度（支持6位cron表达式：秒 分 时 日 月 周）
	// 或者使用标准5位（分 时 日 月 周）
	c := cron.New(cron.WithSeconds())
	return &Scheduler{
		cron:  c,
		tasks: make(map[string]cron.EntryID),
	}
}

// AddTask 添加定时任务
func (s *Scheduler) AddTask(task Task) error {
	if !task.Enabled {
		log.Printf("任务 %s 已禁用，跳过", task.Name)
		return nil
	}

	// 验证 cron 表达式
	if err := s.validateCronExpr(task.CronExpr); err != nil {
		return fmt.Errorf("任务 %s 的 cron 表达式无效: %v", task.Name, err)
	}

	// 如果是5位cron表达式，转换为6位（在前面加秒）
	cronExpr := task.CronExpr
	parts := strings.Fields(task.CronExpr)
	if len(parts) == 5 {
		cronExpr = "0 " + task.CronExpr
	}

	entryID, err := s.cron.AddFunc(cronExpr, func() {
		log.Printf("执行定时任务: %s", task.Name)
		startTime := time.Now()

		if err := task.Func(); err != nil {
			log.Printf("任务 %s 执行失败: %v", task.Name, err)
		} else {
			duration := time.Since(startTime)
			log.Printf("任务 %s 执行完成，耗时: %v", task.Name, duration)
		}
	})

	if err != nil {
		return fmt.Errorf("添加任务 %s 失败: %v", task.Name, err)
	}

	s.tasks[task.Name] = entryID
	log.Printf("已添加定时任务: %s, Cron: %s", task.Name, task.CronExpr)
	return nil
}

// Start 启动调度器
func (s *Scheduler) Start(ctx context.Context) {
	log.Println("启动任务调度器...")
	s.cron.Start()

	// 等待上下文取消
	go func() {
		<-ctx.Done()
		log.Println("停止任务调度器...")
		s.Stop()
	}()
}

// Stop 停止调度器
func (s *Scheduler) Stop() {
	ctx := s.cron.Stop()
	<-ctx.Done()
	log.Println("任务调度器已停止")
}

// validateCronExpr 验证 cron 表达式
// 支持标准5位格式：分 时 日 月 周
// 例如：0 * * * * 表示每小时的第0分钟执行
func (s *Scheduler) validateCronExpr(expr string) error {
	parts := strings.Fields(expr)

	// 支持5位（分 时 日 月 周）或6位（秒 分 时 日 月 周）
	if len(parts) != 5 && len(parts) != 6 {
		return fmt.Errorf("cron 表达式必须是5位或6位，当前: %d位", len(parts))
	}

	// 如果是5位，转换为6位（在前面加秒）
	testExpr := expr
	if len(parts) == 5 {
		testExpr = "0 " + expr
	}

	// 使用 robfig/cron 验证
	_, err := cron.ParseStandard(testExpr)
	return err
}

// ParseCronExpr 解析 cron 表达式为可读格式
func ParseCronExpr(expr string) string {
	parts := strings.Fields(expr)

	// 如果是5位，转换为6位
	if len(parts) == 5 {
		expr = "0 " + expr
		parts = strings.Fields(expr)
	}

	if len(parts) != 6 {
		return "无效的 cron 表达式"
	}

	// 解析各个字段
	second := parts[0]
	minute := parts[1]
	hour := parts[2]
	day := parts[3]
	month := parts[4]
	weekday := parts[5]

	desc := []string{}

	// 秒
	if second != "*" {
		desc = append(desc, fmt.Sprintf("第%s秒", second))
	}

	// 分
	if minute != "*" {
		if minute == "0" {
			desc = append(desc, "整点")
		} else {
			desc = append(desc, fmt.Sprintf("第%s分钟", minute))
		}
	}

	// 时
	if hour != "*" {
		desc = append(desc, fmt.Sprintf("%s点", hour))
	}

	// 日
	if day != "*" {
		desc = append(desc, fmt.Sprintf("每月%s日", day))
	}

	// 月
	if month != "*" {
		months := []string{"", "一月", "二月", "三月", "四月", "五月", "六月", "七月", "八月", "九月", "十月", "十一月", "十二月"}
		if m, err := strconv.Atoi(month); err == nil && m >= 1 && m <= 12 {
			desc = append(desc, months[m])
		}
	}

	// 周
	if weekday != "*" {
		weeks := []string{"", "周日", "周一", "周二", "周三", "周四", "周五", "周六"}
		if w, err := strconv.Atoi(weekday); err == nil && w >= 0 && w <= 6 {
			desc = append(desc, weeks[w])
		}
	}

	if len(desc) == 0 {
		return "每秒钟执行"
	}

	return strings.Join(desc, " ")
}
