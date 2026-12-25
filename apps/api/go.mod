module api

go 1.27

require task-recommendation v0.0.0

require (
	github.com/lib/pq v1.12.3 // indirect
	llm v0.0.0 // indirect
	tools v0.0.0 // indirect
)

replace (
	llm => ../../packages/llm
	task-recommendation => ../../modules/task-recommendation
	tools => ../../packages/tools
)
