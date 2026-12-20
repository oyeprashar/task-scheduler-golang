# Task Scheduler Go

### Approach 1 :
* We spawn go routine that runs at a scheduled time
* This is alright for small to mid number of tasks but as the number of tasks increase, this will very fastly exhaust the resourced