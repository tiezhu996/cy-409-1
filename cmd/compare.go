package cmd

import (
	"fmt"
	"os"

	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"

	exporter "lawsearch/internal/export"
	"lawsearch/internal/store"
	"lawsearch/pkg/models"
)

var compareLaw1 string
var compareLaw2 string
var compareFrom int
var compareTo int
var compareFile string

var compareCmd = &cobra.Command{
	Use:   "compare",
	Short: "对比两部法规条款差异",
	Long:  "输入两部法规名称和条款号范围，并排显示差异并导出 Markdown",
	RunE: func(cmd *cobra.Command, args []string) error {
		s, err := store.Open(dbPath)
		if err != nil {
			return err
		}
		defer s.Close()

		law1, err := s.LawByName(compareLaw1)
		if err != nil {
			return err
		}
		law2, err := s.LawByName(compareLaw2)
		if err != nil {
			return err
		}

		articles1, err := s.ArticlesByRange(law1.ID, compareFrom, compareTo)
		if err != nil {
			return err
		}
		articles2, err := s.ArticlesByRange(law2.ID, compareFrom, compareTo)
		if err != nil {
			return err
		}

		map1 := make(map[int]string)
		for _, a := range articles1 {
			map1[a.Number] = a.Content
		}
		map2 := make(map[int]string)
		for _, a := range articles2 {
			map2[a.Number] = a.Content
		}

		numberSet := make(map[int]bool)
		for n := range map1 {
			numberSet[n] = true
		}
		for n := range map2 {
			numberSet[n] = true
		}

		var numbers []int
		for n := range numberSet {
			numbers = append(numbers, n)
		}
		for i := 0; i < len(numbers); i++ {
			for j := i + 1; j < len(numbers); j++ {
				if numbers[i] > numbers[j] {
					numbers[i], numbers[j] = numbers[j], numbers[i]
				}
			}
		}

		var items []models.CompareItem
		for _, n := range numbers {
			c1, ok1 := map1[n]
			c2, ok2 := map2[n]
			var diff string
			switch {
			case ok1 && ok2:
				if c1 == c2 {
					diff = "相同"
				} else {
					diff = "不同"
				}
			case ok1 && !ok2:
				diff = fmt.Sprintf("仅 %s", law1.Name)
			case !ok1 && ok2:
				diff = fmt.Sprintf("仅 %s", law2.Name)
			default:
				diff = "缺失"
			}
			items = append(items, models.CompareItem{
				Number:   n,
				Content1: c1,
				Content2: c2,
				Diff:     diff,
			})
		}

		if compareFile != "" {
			return exporter.Compare(law1.Name, law2.Name, items, compareFile)
		}

		table := tablewriter.NewWriter(os.Stdout)
		table.Header("条款", law1.Name, law2.Name, "差异")
		for _, item := range items {
			_ = table.Append(fmt.Sprintf("第%d条", item.Number), item.Content1, item.Content2, item.Diff)
		}
		return table.Render()
	},
}

func init() {
	rootCmd.AddCommand(compareCmd)
	compareCmd.Flags().StringVar(&compareLaw1, "law1", "", "法规1名称或 ID")
	compareCmd.Flags().StringVar(&compareLaw2, "law2", "", "法规2名称或 ID")
	compareCmd.Flags().IntVar(&compareFrom, "from", 0, "范围起始条款号")
	compareCmd.Flags().IntVar(&compareTo, "to", 0, "范围结束条款号")
	compareCmd.Flags().StringVar(&compareFile, "file", "", "导出 Markdown 文件路径")
	_ = compareCmd.MarkFlagRequired("law1")
	_ = compareCmd.MarkFlagRequired("law2")
	_ = compareCmd.MarkFlagRequired("from")
	_ = compareCmd.MarkFlagRequired("to")
}
