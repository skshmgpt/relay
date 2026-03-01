package task

type Task struct {
	Id             string
	Type           TaskType
	Deps           []string
	Endpoint       string // embeds the method in the string itself eg.GET https://hacker-news.firebaseio.com/topstories.json
	ResponseSchema any
	Output         any
}

type TaskType string

const (
	HTTP TaskType = "http"
)

func NewTask(id string, typ TaskType, endpoint string, deps []string, response_schema any) *Task {
	task := &Task{
		Id:   id,
		Type: typ,
	}
	if endpoint != "" {
		task.Endpoint = endpoint
	}

	if len(deps) != 0 {
		task.Deps = deps
	}

	if response_schema != nil {
		task.ResponseSchema = response_schema
	}
	return task
}
