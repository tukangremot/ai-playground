package recommendation

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
	"uuid"

	"llm"
	"tools"
	"tools/notion"
	"tools/postgres"
	"tools/shopee"
	"tools/slack"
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
	res, err := RecommendWithUsage(ctx, instruction, nil)
	if err != nil {
		return "", err
	}
	return res.Content, nil
}

func buildTools(ctx context.Context, selected []string) []tools.Tools {
	want := make(map[string]bool, len(selected))
	for _, s := range selected {
		want[strings.ToLower(strings.TrimSpace(s))] = true
	}
	all := len(want) == 0

	var list []tools.Tools
	if all || want["shopee"] {
		list = append(list, shopee.NewShopee(shopee.NewClient(shopee.Config{
			BaseURL:     os.Getenv("SHOPEE_BASE_URL"),
			PartnerID:   1,
			PartnerKey:  os.Getenv("SHOPEE_PARTNER_KEY"),
			ShopID:      1,
			AccessToken: os.Getenv("SHOPEE_ACCESS_TOKEN"),
		})))
	}

	if all || want["postgres"] {
		pgClient, err := postgres.NewClient(postgres.Config{
			Host:     os.Getenv("POSTGRES_HOST"),
			Port:     os.Getenv("POSTGRES_PORT"),
			User:     os.Getenv("POSTGRES_USER"),
			Password: os.Getenv("POSTGRES_PASSWORD"),
			DBName:   os.Getenv("POSTGRES_DB"),
			Schema:   os.Getenv("POSTGRES_SCHEMA"),
			SSLMode:  os.Getenv("POSTGRES_SSLMODE"),
		})
		pgTool := postgres.NewPostgres(pgClient)
		if err != nil {
			log.Printf("postgres: init failed: %v", err)
		} else if pg, ok := pgTool.(*postgres.Postgres); ok {
			schemas := splitCSV(os.Getenv("POSTGRES_SCHEMAS"))
			if len(schemas) == 0 {
				schemas = splitCSV(os.Getenv("POSTGRES_SCHEMA"))
			}
			tables := splitCSV(os.Getenv("POSTGRES_TABLES"))
			if summary := inspectPostgresContext(ctx, pgClient, schemas, tables); summary != "" {
				pg.SetSchemaSummary(summary)
			}
		}
		list = append(list, pgTool)
	}
	if all || want["slack"] {
		list = append(list, slack.NewSlack(slack.NewClient(slack.Config{
			BotToken: os.Getenv("SLACK_BOT_TOKEN"),
		})))
	}
	if all || want["notion"] {
		list = append(list, notion.NewNotion(notion.NewClient(notion.Config{
			APIKey: os.Getenv("NOTION_API_KEY"),
		})))
	}
	return list
}

func splitCSV(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	var out []string
	for _, p := range parts {
		if s := strings.TrimSpace(p); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func inspectPostgresContext(ctx context.Context, pgClient *postgres.Client, schemas, tables []string) string {
	if os.Getenv("POSTGRES_DB") == "" {
		return ""
	}
	info, err := pgClient.InspectDatabase(ctx, postgres.InspectDatabaseRequest{
		Schemas: schemas,
		Tables:  tables,
	})
	if err != nil {
		log.Printf("postgres: inspection failed: %v", err)
		return ""
	}
	if len(info.Tables) == 0 {
		return fmt.Sprintf("Schemas: %v\nNo tables found.", info.Schemas)
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Schemas: %s\nTables:\n", strings.Join(info.Schemas, ", "))
	for _, t := range info.Tables {
		fmt.Fprintf(&b, "- %s.%s (%s)\n", t.Schema, t.Name, t.Type)
		for _, c := range t.Columns {
			nullable := "NOT NULL"
			if c.IsNullable {
				nullable = "NULL"
			}
			fmt.Fprintf(&b, "  - %s (%s, %s)\n", c.Name, c.DataType, nullable)
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

// DebugStep records a single function call's input, output, and duration.
type DebugStep struct {
	Function   string `json:"function"`
	Input      any    `json:"input"`
	Output     any    `json:"output"`
	DurationMs int64  `json:"duration_ms"`
}

// RecommendResult holds the LLM response, usage metadata, and final prompt.
type RecommendResult struct {
	Content string
	Usage   llm.Usage
	Prompt  string
	Debug   []DebugStep
}

// RecommendWithUsage runs task recommendation and returns content, LLM usage, and final prompt.
func RecommendWithUsage(ctx context.Context, instruction string, selectedTools []string) (RecommendResult, error) {
	return RecommendWithMethod(ctx, instruction, selectedTools, FilterNone)
}

// RecommendWithMethod runs task recommendation after filtering tools with the specified method.
func RecommendWithMethod(ctx context.Context, instruction string, selectedTools []string, method FilterMethod) (RecommendResult, error) {
	var debug []DebugStep

	llmClient := llm.NewOpenAI(llm.Config{
		BaseURL: os.Getenv("OPENAI_BASE_URL"),
		APIKey:  os.Getenv("OPENAI_API_KEY"),
		Model:   os.Getenv("OPENAI_MODEL"),
	})

	t0 := time.Now()
	allTools := buildTools(ctx, selectedTools, )
	toolSummary := make(map[string]int, len(allTools))
	for _, t := range allTools {
		toolSummary[t.Name()] = len(t.Describe())
	}
	debug = append(debug, DebugStep{
		Function:   "buildTools",
		Input:      map[string]any{"selectedTools": selectedTools},
		Output:     map[string]any{"capabilitiesByTool": toolSummary},
		DurationMs: time.Since(t0).Milliseconds(),
	})

	t1 := time.Now()
	filteredTools, filterMeta, err := FilterTools(ctx, allTools, instruction, method, llmClient, &debug)
	if err != nil {
		return RecommendResult{}, err
	}
	filteredSummary := make(map[string][]string, len(filteredTools))
	for _, t := range filteredTools {
		names := make([]string, 0, len(t.Describe()))
		for _, c := range t.Describe() {
			names = append(names, c.Name)
		}
		filteredSummary[t.Name()] = names
	}
	filterOut := map[string]any{"keptCapabilities": filteredSummary}
	if filterMeta != nil {
		filterOut["details"] = filterMeta
	}
	debug = append(debug, DebugStep{
		Function:   fmt.Sprintf("FilterTools(%s)", method),
		Input:      map[string]any{"instruction": instruction, "method": method, "tools": toolSummary},
		Output:     filterOut,
		DurationMs: time.Since(t1).Milliseconds(),
	})

	task := &Task{
		ID:              uuid.New(),
		UserInstruction: instruction,
		Tools:           filteredTools,
	}

	t2 := time.Now()
	prompt, err := BuildPrompt(task, defaultPromptPath())
	if err != nil {
		return RecommendResult{}, err
	}
	debug = append(debug, DebugStep{
		Function:   "BuildPrompt",
		Input:      map[string]any{"taskID": task.ID.String(), "toolsCount": len(filteredTools)},
		Output:     map[string]any{"promptChars": len(prompt)},
		DurationMs: time.Since(t2).Milliseconds(),
	})

	chatRes, err := llmClient.ChatWithUsage(ctx, prompt)
	if err != nil {
		return RecommendResult{}, err
	}
	debug = append(debug, DebugStep{
		Function:   "llmClient.ChatWithUsage",
		Input:      map[string]any{"promptChars": len(prompt), "prompt": prompt},
		Output:     chatRes.Usage,
		DurationMs: chatRes.Usage.DurationMs,
	})

	return RecommendResult{
		Content: chatRes.Content,
		Usage:   chatRes.Usage,
		Prompt:  prompt,
		Debug:   debug,
	}, nil
}
