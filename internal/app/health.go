package app

// notePollFailure runs on the main thread. Three consecutive failures turn a
// silent stale UI into an explicit core health state; a successful poll clears
// it again.
func (a *App) notePollFailure(coreAlive bool) {
	if !a.Running {
		return
	}
	a.PollFailures++
	if a.PollFailures < 3 {
		return
	}
	if coreAlive {
		a.CoreError = "内核无响应"
		return
	}
	a.CoreError = "内核已退出"
	a.Running = false
}

// notePollSuccess runs on the main thread.
func (a *App) notePollSuccess() {
	a.PollFailures = 0
	a.CoreError = ""
}
