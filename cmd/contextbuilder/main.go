package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// ContextCard 定义了上下文卡片的结构
type ContextCard struct {
	ID       string   `yaml:"id"`
	Tags     []string `yaml:"tags"`
	Priority string   `yaml:"priority"` // invariant, important, helpful
	LoadWhen string   `yaml:"load_when"`
	Content  string   `yaml:"content"`
}

func main() {
	// 接收需要激活的 tags，以逗号分隔
	tagsArg := flag.String("tags", "", "comma separated tags to activate context")
	dirArg := flag.String("dir", ".agentic/context-cards", "directory of context cards")
	flag.Parse()

	if *tagsArg == "" {
		log.Fatal("Please provide tags, e.g., -tags=security,logging")
	}

	activeTags := strings.Split(*tagsArg, ",")
	tagMap := make(map[string]bool)
	for _, t := range activeTags {
		tagMap[strings.TrimSpace(t)] = true
	}

	cards := loadCards(*dirArg)
	selectedCards := filterCards(cards, tagMap)

	// 输出格式化后的上下文，供直接喂给 AI
	fmt.Println(renderForAI(selectedCards))
}

func loadCards(dir string) []ContextCard {
	var cards []ContextCard
	files, err := os.ReadDir(dir)
	if err != nil {
		log.Fatalf("Failed to read context dir: %v", err)
	}

	for _, file := range files {
		if filepath.Ext(file.Name()) == ".yaml" {
			data, err := os.ReadFile(filepath.Join(dir, file.Name()))
			if err != nil {
				continue
			}
			var card ContextCard
			if err := yaml.Unmarshal(data, &card); err == nil {
				cards = append(cards, card)
			}
		}
	}
	return cards
}

func filterCards(cards []ContextCard, activeTags map[string]bool) []ContextCard {
	var result []ContextCard
	for _, card := range cards {
		for _, tag := range card.Tags {
			if activeTags[tag] {
				result = append(result, card)
				break // 匹配到一个 tag 即可
			}
		}
	}
	return result
}

func renderForAI(cards []ContextCard) string {
	var sb strings.Builder
	sb.WriteString("### [System Environment Context Loaded]\n")
	sb.WriteString("在执行本次任务时，你必须严格遵守以下系统上下文约束：\n\n")

	// 强制优先级排序：Invariant 必须放在最前面
	for _, card := range cards {
		if card.Priority == "invariant" {
			sb.WriteString(fmt.Sprintf("🔴 [绝对红线 - %s]\n%s\n", card.ID, card.Content))
		}
	}
	for _, card := range cards {
		if card.Priority == "important" {
			sb.WriteString(fmt.Sprintf("🟡 [重要规范 - %s]\n%s\n", card.ID, card.Content))
		}
	}
	sb.WriteString("------------------------------------------\n")
	return sb.String()
}
