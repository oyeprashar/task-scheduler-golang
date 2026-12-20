package scheduler

type Task struct {
	Status         string
	Payload        string
	RequiredWorker int
}

type HelloGreetingPayload struct {
	Name string `json:"name"`
}
