//go:build !windows

package main

// acquireSingleInstance is only needed on Windows, where a second GUI process
// would start a second core and grab its own ports. Elsewhere MyGo's own lock
// is enough.
func acquireSingleInstance() bool { return true }
