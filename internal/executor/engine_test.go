package executor

import (
	"fmt"
	"testing"

	"github.com/skshmgpt/relay/internal/task"
)

func linearChain() map[string]*task.Task {
	return map[string]*task.Task{
		"A": {Id: "A", Deps: []string{}, Type: "http", Endpoint: "https://jsonplaceholder.typicode.com/todos/1"},
		"B": {Id: "B", Deps: []string{"A"}, Type: "http", Endpoint: "https://jsonplaceholder.typicode.com/todos/1"},
		"C": {Id: "C", Deps: []string{"B"}, Type: "http", Endpoint: "https://jsonplaceholder.typicode.com/todos/1"},
	}
}

type mockHttpExecutor struct{}

func (mh *mockHttpExecutor) Run(t *task.Task) (any, error) {
	fmt.Printf("executing http call for %s\n", t.Id)
	return nil, nil
}

func TestExecution(t *testing.T) {

	tasks := linearChain()
	registry := CallbackRegistry{
		"http": &mockHttpExecutor{},
	}
	store := ResultStore{}
	engine := NewExecutionEngine(tasks, registry, store)

	engine.Execute()
}
