// Package tasktimer provides a restartable, serial periodic task runner with
// blocking shutdown and runtime interval changes. It uses only the standard
// library. Tasks must not synchronously call methods on their own timer.
package tasktimer
