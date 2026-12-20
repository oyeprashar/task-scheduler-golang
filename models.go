package main

type task struct {
	status         string
	payload        string
	requiredWorker int
}

type helloGreetingPayload struct {
	Name string `json:"name"`
}
