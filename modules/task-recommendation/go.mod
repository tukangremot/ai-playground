module task-recommendation

go 1.27

require (
	llm v0.0.0
	tools v0.0.0
)

require github.com/lib/pq v1.12.3 // indirect

replace (
	llm => ../../packages/llm
	tools => ../../packages/tools
)
