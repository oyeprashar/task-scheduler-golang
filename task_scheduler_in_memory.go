package task_scheduler_golang

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

type InMemoryScheduler struct {
	taskQueue *[]*task
	maxSize   int
}

func NewInMemoryTaskScheduler(maxSize int) *InMemoryScheduler {
	return &InMemoryScheduler{
		taskQueue: &[]*task{},
		maxSize:   maxSize,
	}
}

func (ins *InMemoryScheduler) ScheduleTask(task *task, time time.Time) error {

	if len(*ins.taskQueue) == ins.maxSize {
		return errors.New("queue is full")
	}

	*ins.taskQueue = append(*ins.taskQueue, task)
	return nil
}

func (ins *InMemoryScheduler) run(task *task) error {

	switch task.requiredWorker {
	case 1:
		sayHelloWithName(task.payload)

	default:

		// this should be logged and alert should be set over such errors
		errors.New("invalid worker id provided")

	}

	return nil
}

func sayHelloWithName(payload string) {

	var greetingPayload helloGreetingPayload
	err := json.Unmarshal([]byte(payload), &greetingPayload)

	if err != nil {
		// log this error as there is no place to return this
	}

	fmt.Println("hello ", greetingPayload.Name)
}
