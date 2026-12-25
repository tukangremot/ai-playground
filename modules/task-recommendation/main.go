package main

import (
	"context"
	"fmt"

	"task-recommendation/recommendation"
)

func main() {
	recommendation.LoadEnv(".env")

	res, err := recommendation.Recommend(
		context.Background(),
		"Rekap data penjualan dari shopee ke database",
	)
	if err != nil {
		fmt.Printf("llm error: %v\n", err)
		return
	}
	fmt.Println(res)
}
