package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	db, err := sql.Open("sqlite3", "file:f:/vscodeProjects/js/bun_demo/data/scheduler.db?cache=shared&mode=ro")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// 查询任务统计
	var total, active, completed int
	err = db.QueryRow(`
		SELECT 
			COUNT(*) as total,
			SUM(CASE WHEN status='active' THEN 1 ELSE 0 END) as active,
			SUM(CASE WHEN status='completed' THEN 1 ELSE 0 END) as completed
		FROM tasks
	`).Scan(&total, &active, &completed)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("任务统计:\n")
	fmt.Printf("  总数: %d\n", total)
	fmt.Printf("  活跃: %d\n", active)
	fmt.Printf("  完成: %d\n", completed)

	// 查询执行统计
	var totalExec, success, failed int
	err = db.QueryRow(`
		SELECT 
			COUNT(*) as total,
			SUM(CASE WHEN status='success' THEN 1 ELSE 0 END) as success,
			SUM(CASE WHEN status='failed' THEN 1 ELSE 0 END) as failed
		FROM executions
	`).Scan(&totalExec, &success, &failed)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("\n执行统计:\n")
	fmt.Printf("  总数: %d\n", totalExec)
	fmt.Printf("  成功: %d\n", success)
	fmt.Printf("  失败: %d\n", failed)
	fmt.Printf("\n成功率: %.2f%%\n", float64(success)/float64(totalExec)*100)
}
