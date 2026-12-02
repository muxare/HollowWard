// Package model turns the game's state into view models: plain data that says
// what each screen shows. It imports no engine, so plain `go test` covers it.
// Package game draws view models and wires input; it holds no rules, and
// neither does this package: anything it needs to know it asks of sim, by
// calling a query or by applying a command to a copy of the state.
package model
