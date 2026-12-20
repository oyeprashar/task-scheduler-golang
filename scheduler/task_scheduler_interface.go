package scheduler

import "time"

type Scheduler interface {
	ScheduleTask(task *Task, scheduledTime time.Time) error
}
