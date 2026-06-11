package export

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"lawsearch/pkg/models"
)

func Results(results []models.SearchResult, format string, file string) error {
	var payload []byte
	var err error
	switch format {
	case "json":
		payload, err = json.MarshalIndent(results, "", "  ")
	default:
		lines := []string{"| 法规 | 条款 | 内容 |", "| --- | --- | --- |"}
		for _, result := range results {
			content := strings.ReplaceAll(result.Snippet, "\n", "<br>")
			lines = append(lines, fmt.Sprintf("| %s | 第%d条 | %s |", result.LawName, result.Article.Number, content))
		}
		payload = []byte(strings.Join(lines, "\n") + "\n")
	}
	if err != nil {
		return err
	}
	return os.WriteFile(file, payload, 0644)
}

func Compare(law1, law2 string, items []models.CompareItem, file string) error {
	lines := []string{
		fmt.Sprintf("# 法规对比：%s vs %s", law1, law2),
		"",
		fmt.Sprintf("| 条款 | %s | %s | 差异 |", law1, law2),
		fmt.Sprintf("| --- | --- | --- | --- |"),
	}
	for _, item := range items {
		c1 := strings.ReplaceAll(item.Content1, "\n", "<br>")
		c2 := strings.ReplaceAll(item.Content2, "\n", "<br>")
		lines = append(lines, fmt.Sprintf("| 第%d条 | %s | %s | %s |", item.Number, c1, c2, item.Diff))
	}
	lines = append(lines, "")
	payload := []byte(strings.Join(lines, "\n"))
	return os.WriteFile(file, payload, 0644)
}
