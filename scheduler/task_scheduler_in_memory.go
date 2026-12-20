package scheduler

import (
	"encoding/json"
	"fmt"
	"time"
)

type InMemoryScheduler struct {
	taskQueue *[]*Task
	maxSize   int
}

func NewInMemoryTaskScheduler(maxSize int) *InMemoryScheduler {
	return &InMemoryScheduler{
		taskQueue: &[]*Task{},
		maxSize:   maxSize,
	}
}

/*

	Add the logic to actually run the scheduled tasks
*/

func (ins *InMemoryScheduler) ScheduleTask(task *Task, scheduledTime time.Time) error {
	ins.ScheduleTaskTimeAfter(task, scheduledTime)
	return nil
}

func (ins *InMemoryScheduler) ScheduleTaskTimeAfter(task *Task, scheduledTime time.Time) {

	task.Status = "scheduled"
	seconds := scheduledTime.Sub(time.Now())

	time.AfterFunc(seconds, func() {
		ins.run(task)
	})

	fmt.Println("successfully scheduled")
}

func (ins *InMemoryScheduler) run(task *Task) {

	task.Status = "done"

	switch task.RequiredWorker {
	case 1:
		sayHelloWithName(task.Payload)

	default:
		fmt.Println("log the details of the task and have alerting over this. CRITICAL")

	}
}

func sayHelloWithName(payload string) {

	var greetingPayload HelloGreetingPayload
	err := json.Unmarshal([]byte(payload), &greetingPayload)

	if err != nil {
		// log this error as there is no place to return this
		fmt.Println("[[sayHelloWithName] Error while unmarshalling payload :", err)
		return
	}

	// some actual work being done using the payload
	fmt.Println("hello ", greetingPayload.Name)
}
