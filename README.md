# Task Scheduler Go

### Running the tasks on their scheduled time:
* We spawn go routine that runs at a scheduled time
* This is alright for small to mid number of tasks but as the number of tasks increase, this will very quickly exhaust the resources

### Controlling the number of concurrent execution 
* There is a channel that contains the tasks due for execution
* We fire 4 worker goroutines that listens to this channel 
* Each worker goroutine is executing tasks sequentially,  but they are concurrent to each other
* Hence, at once 4 tasks are executed