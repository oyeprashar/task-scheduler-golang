package task_scheduler_golang

type task struct {
	status int
	payload string
	requiredWorker int
}


type helloGreetingPayload struct {
	Name string `json:"name"`
}