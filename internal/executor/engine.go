package executor

import (
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"

	"github.com/skshmgpt/relay/internal/task"
)

type ExecutionEngine struct {
	Tasks    map[string]*task.Task
	Registry CallbackRegistry
	Store    ResultStore
}

func NewExecutionEngine(tasks map[string]*task.Task, registry CallbackRegistry, store ResultStore) *ExecutionEngine {
	return &ExecutionEngine{
		Tasks:    tasks,
		Registry: registry,
		Store:    store,
	}
}

func (e *ExecutionEngine) Execute() {
	inDegree := make(map[string]int) // tells on how much tasks a task depends on

	for _, t := range e.Tasks {
		inDegree[t.Id] = len(t.Deps)
	}

	taskQueue := []string{}

	// seeding with 0 degree tasks
	for id, deg := range inDegree {
		if deg == 0 {
			taskQueue = append(taskQueue, id)
		}
	}

	for len(taskQueue) > 0 {
		id := taskQueue[0]
		task := e.Tasks[id]
		taskQueue = taskQueue[1:]

		if task.Type == "http" {
			e.handleHttpTemplateResolution(task)
		}

		fmt.Printf("executing task %s\n", id)
		executor, ok := e.Registry[task.Type]
		if !ok {
			fmt.Printf("no executor found for task=%s , type=%s\n", id, task.Type)
		}
		res, err := executor.Run(task)
		if err != nil {
			fmt.Printf("error executing task=%s\n", id)
		}
		e.Store[id] = res

		for depId, t := range e.Tasks {
			for _, dep := range t.Deps {
				if dep == id {
					inDegree[depId]--
					if inDegree[depId] == 0 {
						taskQueue = append(taskQueue, depId)
					}
				}
			}
		}
	}

}

func (e *ExecutionEngine) handleHttpTemplateResolution(task *task.Task) {
	var re = regexp.MustCompile(`\{\{(.*?)\}\}`)
	matches := re.FindAllStringSubmatch(task.Endpoint, -1)
	var full string
	var inner string

	if len(matches) != 0 {
		fmt.Println(task.Endpoint)

		for _, m := range matches {
			full = m[0]
			inner = m[1]
		}
		fmt.Printf("full match : %s\n", full)
		fmt.Printf("inner match : %s\n", inner)

		val := e.resolveTemplate(inner)
		fmt.Printf("val after resolving : %v type=%T\n", val, val)

		task.Endpoint = strings.Replace(task.Endpoint, full, fmt.Sprintf("%v", val), 1)
	}
}

func (e *ExecutionEngine) resolveTemplate(expression string) any {
	//eg. getHNTopStories.Output[idx]
	// eg. getHNTopStories.Output.ID // output is a struct in this case
	// output can be map/array, struct, primitive value

	parts := strings.SplitN(expression, ".", 2) // [taskname, field]
	if len(parts) < 2 {
		return nil
	}
	taskName := parts[0]
	field := parts[1]

	task, ok := e.Tasks[taskName]
	if !ok || task.Output == nil {
		return nil
	}

	v := reflect.ValueOf(task.Output)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	indexRe := regexp.MustCompile(`^Output\[(\d+)\]$`)
	fieldRe := regexp.MustCompile(`^Output\.([a-zA-Z0-9_]+)$`)
	plainRe := regexp.MustCompile(`^Output$`)

	if matches := indexRe.FindStringSubmatch(field); matches != nil {
		if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
			return nil
		}
		idx, _ := strconv.Atoi(matches[1])
		if idx >= v.Len() {
			return nil
		}
		return v.Index(idx).Interface()
	}

	if matches := fieldRe.FindStringSubmatch(field); matches != nil {
		fieldName := matches[1]

		if v.Kind() != reflect.Struct {
			return nil
		}
		field := v.FieldByName(fieldName)
		if field.IsValid() {
			return field.Interface()
		}
	}

	if plainRe.MatchString(field) {
		return v.Interface()
	}

	return nil
}

type Executor interface {
	Run(t *task.Task) (any, error)
}

type CallbackRegistry map[task.TaskType]Executor
type ResultStore map[string]any
