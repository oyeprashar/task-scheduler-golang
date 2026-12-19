package task_scheduler_golang

import "time"

type Scheduler interface {
	ScheduleTask(task any, time time.Time) error
}
