module task-recommendation

go 1.27

require (
	llm v0.0.0
	tools v0.0.0
)

replace (
	llm => ../../packages/llm
	tools => ../../packages/tools
)
