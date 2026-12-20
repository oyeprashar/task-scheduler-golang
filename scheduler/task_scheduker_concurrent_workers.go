package scheduler

import (
	"fmt"
	"time"
)

type SchedulerConcurrentWorkers struct {
	taskQueue            *[]*Task
	maxConcurrentWorkers int
	readyChan            chan *Task
}

func NewSchedulerConcurrentWorkers(maxConcurrentWorkers int) *SchedulerConcurrentWorkers {
	scheduler := &SchedulerConcurrentWorkers{
		taskQueue:            &[]*Task{},
		maxConcurrentWorkers: maxConcurrentWorkers,
		readyChan:            make(chan *Task),
	}

	return scheduler

}

func (cs *SchedulerConcurrentWorkers) startWorkers() {

	for range cs.maxConcurrentWorkers {
		go func() {
			for readyTask := range cs.readyChan {
				cs.run(readyTask)
			}
		}()
	}
}

/*

	Add the logic to actually run the scheduled tasks
*/

func (cs *SchedulerConcurrentWorkers) ScheduleTask(task *Task, scheduledTime time.Time) error {
	cs.ScheduleTaskTimeAfter(task, scheduledTime)
	return nil
}

func (cs *SchedulerConcurrentWorkers) ScheduleTaskTimeAfter(task *Task, scheduledTime time.Time) {

	task.Status = "scheduled"
	seconds := scheduledTime.Sub(time.Now())

	time.AfterFunc(seconds, func() {
		cs.run(task)
	})

	fmt.Println("successfully scheduled")
}

func (cs *SchedulerConcurrentWorkers) run(task *Task) {

	task.Status = "done"

	switch task.RequiredWorker {
	case 1:
		sayHelloWithName(task.Payload)

	default:
		fmt.Println("log the details of the task and have alerting over this. CRITICAL")

	}
}

//func sayHelloWithName(payload string) {
//
//	var greetingPayload helloGreetingPayload
//	err := json.Unmarshal([]byte(payload), &greetingPayload)
//
//	if err != nil {
//		// log this error as there is no place to return this
//		fmt.Println("[[sayHelloWithName] Error while unmarshalling payload :", err)
//		return
//	}
//
//	// some actual work being done using the payload
//	fmt.Println("hello ", greetingPayload.Name)
//}
