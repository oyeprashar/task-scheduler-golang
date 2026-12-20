package main

import (
	"encoding/json"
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

/*

	Add the logic to actually run the scheduled tasks
*/

func (ins *InMemoryScheduler) ScheduleTask(task *task, scheduledTime time.Time) error {
	ins.ScheduleTaskTimeAfter(task, scheduledTime)
	return nil
}

func (ins *InMemoryScheduler) ScheduleTaskTimeAfter(task *task, scheduledTime time.Time) {

	task.status = "scheduled"
	seconds := time.Now().Sub(scheduledTime)

	go time.AfterFunc(seconds, func() {
		ins.run(task)
	})

	fmt.Println("successfully scheduled")

}

func (ins *InMemoryScheduler) run(task *task) {

	task.status = "done"

	switch task.requiredWorker {
	case 1:
		sayHelloWithName(task.payload)

	default:
		fmt.Println("log the details of the task and have alerting over this. CRITICAL")

	}

}

func sayHelloWithName(payload string) {

	var greetingPayload helloGreetingPayload
	err := json.Unmarshal([]byte(payload), &greetingPayload)

	if err != nil {
		// log this error as there is no place to return this
		fmt.Println("[[sayHelloWithName] Error while unmarshalling payload :", err)
		return
	}

	// some actual work being done using the payload
	fmt.Println("hello ", greetingPayload.Name)
}
