package phpfront

// Process reports a live Claude session and what its process group holds on the machine.
type Process struct {
	ThreadID string `json:"thread_id"`
	Question string `json:"question"`
	PID      int    `json:"pid"`
	RSS      uint64 `json:"rss"`
	Active   bool   `json:"active"`
	UserID   string `json:"user_id"`
	UserName string `json:"user_name"`
	Folder   string `json:"folder"`
	Dir      string `json:"dir"`
	Session  string `json:"session"`
	Idle     string `json:"idle"`
}
