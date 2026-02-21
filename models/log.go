package models

import "time"

type LogEntry struct {
	Time   string
	Actor  string
	Action string
}

var Logs []LogEntry

func AddLog(actor, action string) {
	if actor == "" {
		actor = "unknown"
	}
	Logs = append(Logs, LogEntry{
		Time:   time.Now().Format("2006-01-02 15:04:05"),
		Actor:  actor,
		Action: action,
	})
}
