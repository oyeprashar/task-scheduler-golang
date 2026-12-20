package main

import "time"

type Scheduler interface {
	ScheduleTask(task *task, scheduledTime time.Time) error
}
