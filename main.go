package main

import (
	"encoding/json"
	scheduler2 "task-scheduler-go/scheduler"
	"time"
)

func main() {

	scheduler := scheduler2.NewInMemoryTaskScheduler(100)
	greetingTask := scheduler2.HelloGreetingPayload{Name: "shubham"}
	payload, err := json.Marshal(&greetingTask)

	if err != nil {
		panic(err)
	}

	newTask := scheduler2.Task{
		Payload:        string(payload),
		RequiredWorker: 1,
	}

	err = scheduler.ScheduleTask(&newTask, time.Now().Add(3*time.Second))

	if err != nil {
		panic(err)
	}

	time.Sleep(4 * time.Second)
}
