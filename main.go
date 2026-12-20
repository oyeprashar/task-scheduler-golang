package main

import (
	"encoding/json"
	"time"
)

func main() {

	scheduler := NewInMemoryTaskScheduler(100)
	greetingTask := helloGreetingPayload{Name: "shubham"}
	payload, err := json.Marshal(&greetingTask)

	if err != nil {
		panic(err)
	}

	newTask := task{
		payload:        string(payload),
		requiredWorker: 1,
	}

	err = scheduler.ScheduleTask(&newTask, time.Now().Add(3*time.Second))

	if err != nil {
		panic(err)
	}

	time.Sleep(4 * time.Second)

}
