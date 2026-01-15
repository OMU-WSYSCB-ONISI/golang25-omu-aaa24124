package main

import (
	"fmt"
	"math/rand"
	"net/http"
	"time"
)

func main() {
	// Week 03: ここに課題のコードを記述してください
	// 詳細な課題内容はLMSで確認してください

	fmt.Println("Week 03 課題")
	http.HandleFunc("/webfortune", fortunehandler)

	fmt.Println("Launch server...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}
}

func fortunehandler(w http.ResponseWriter, r *http.Request) {
	seed := time.Now().UnixNano()
	d := rand.New(rand.NewSource(seed))
	fortunes := []string{"大吉", "中吉", "吉", "凶"}
	result := fortunes[d.Int31n(int32(len(fortunes)))]
	fmt.Fprintln(w, "今の運勢は", result, "です")
}
