package recommendation

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"uuid"

	"llm"
	"tools"
	"tools/shopee"
)

// Task represents a raw incoming task before recommendation.
type Task struct {
	ID              uuid.UUID
	UserInstruction string
	Tools           []tools.Tools
}

// LoadEnv loads key=value pairs from a .env file into process environment variables.
func LoadEnv(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.Trim(strings.TrimSpace(v), `"'`)
		if k != "" && os.Getenv(k) == "" {
			_ = os.Setenv(k, v)
		}
	}
}

// BuildPrompt loads the prompt template and populates task and tool placeholders.
func BuildPrompt(task *Task, promptPath string) (string, error) {
	tmpl, err := os.ReadFile(promptPath)
	if err != nil {
		return "", fmt.Errorf("read prompt template: %w", err)
	}

	replacer := strings.NewReplacer(
		"{{TASK_ID}}", task.ID.String(),
		"{{USER_INSTRUCTION}}", task.UserInstruction,
		"{{AVAILABLE_TOOLS}}", tools.FormatToolsList(task.Tools),
	)
	return replacer.Replace(string(tmpl)), nil
}

func defaultPromptPath() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "prompt/01-task-recommendation.txt"
	}
	return filepath.Join(filepath.Dir(file), "..", "prompt", "01-task-recommendation.txt")
}

// Recommend runs task recommendation for the given instruction using the configured LLM.
func Recommend(ctx context.Context, instruction string) (string, error) {
	res, err := RecommendWithUsage(ctx, instruction)
	if err != nil {
		return "", err
	}
	return res.Content, nil
}

// RecommendWithUsage runs task recommendation and returns both content and LLM usage metadata.
func RecommendWithUsage(ctx context.Context, instruction string) (llm.ChatResult, error) {
	task := &Task{
		ID:              uuid.New(),
		UserInstruction: instruction,
		Tools: []tools.Tools{
			shopee.NewShopee(shopee.NewClient(shopee.Config{
				BaseURL:     os.Getenv("SHOPEE_BASE_URL"),
				PartnerID:   1,
				PartnerKey:  os.Getenv("SHOPEE_PARTNER_KEY"),
				ShopID:      1,
				AccessToken: os.Getenv("SHOPEE_ACCESS_TOKEN"),
			})),
		},
	}

	prompt, err := BuildPrompt(task, defaultPromptPath())
	if err != nil {
		return llm.ChatResult{}, err
	}

	llmClient := llm.NewOpenAI(llm.Config{
		BaseURL: os.Getenv("OPENAI_BASE_URL"),
		APIKey:  os.Getenv("OPENAI_API_KEY"),
		Model:   os.Getenv("OPENAI_MODEL"),
	})
	return llmClient.ChatWithUsage(ctx, prompt)
}
