module api

go 1.27

require task-recommendation v0.0.0

require (
	llm v0.0.0 // indirect
	tools v0.0.0 // indirect
)

replace (
	llm => ../../packages/llm
	task-recommendation => ../../research/task-recommendation
	tools => ../../packages/tools
)
