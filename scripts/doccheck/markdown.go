package main

import (
	"regexp"
	"strings"
)

type blockKind int

const (
	proseBlock blockKind = iota
	headingBlock
	fenceBlock
	htmlBlock
	tableBlock
	frontmatterBlock
)

type block struct {
	kind blockKind
	line int
	text string
	lang string
}

var listItem = regexp.MustCompile(`^\s*(?:[-*]|\d+\.)\s+`)

func blocksOf(content string) []block {
	lines := strings.Split(strings.TrimRight(content, "\n"), "\n")
	blocks := []block{}
	index := 0
	if len(lines) > 0 && lines[0] == "---" {
		end := 1
		for end < len(lines) && lines[end] != "---" {
			end++
		}
		blocks = append(blocks, block{kind: frontmatterBlock, line: 1, text: strings.Join(lines[1:min(end, len(lines))], "\n")})
		index = end + 1
	}
	for index < len(lines) {
		line := lines[index]
		trimmed := strings.TrimSpace(line)
		start := index + 1
		switch {
		case trimmed == "":
			index++
		case strings.HasPrefix(trimmed, "```"):
			body := []string{}
			index++
			for index < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[index]), "```") {
				body = append(body, lines[index])
				index++
			}
			index++
			blocks = append(blocks, block{kind: fenceBlock, line: start, text: strings.Join(body, "\n"), lang: strings.TrimSpace(strings.TrimPrefix(trimmed, "```"))})
		case strings.HasPrefix(trimmed, "#"):
			blocks = append(blocks, block{kind: headingBlock, line: start, text: strings.TrimSpace(strings.TrimLeft(trimmed, "#"))})
			index++
		case strings.HasPrefix(trimmed, "|"):
			body := []string{}
			for index < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[index]), "|") {
				body = append(body, lines[index])
				index++
			}
			blocks = append(blocks, block{kind: tableBlock, line: start, text: strings.Join(body, "\n")})
		case strings.HasPrefix(trimmed, "<") && !strings.HasPrefix(trimmed, "<http"):
			body := []string{}
			for index < len(lines) && strings.TrimSpace(lines[index]) != "" {
				body = append(body, lines[index])
				index++
			}
			blocks = append(blocks, block{kind: htmlBlock, line: start, text: strings.Join(body, "\n")})
		default:
			body := []string{listItem.ReplaceAllString(line, "")}
			index++
			for index < len(lines) {
				next := lines[index]
				nextTrimmed := strings.TrimSpace(next)
				if nextTrimmed == "" || listItem.MatchString(next) || strings.HasPrefix(nextTrimmed, "#") || strings.HasPrefix(nextTrimmed, "```") || strings.HasPrefix(nextTrimmed, "|") {
					break
				}
				body = append(body, nextTrimmed)
				index++
			}
			blocks = append(blocks, block{kind: proseBlock, line: start, text: strings.Join(body, " ")})
		}
	}
	return blocks
}

var (
	markdownLink = regexp.MustCompile(`!?\[([^\]]*)\]\(([^)\s]*)\)`)
	htmlTarget   = regexp.MustCompile(`(?:href|src)="([^"]*)"`)
	htmlTag      = regexp.MustCompile(`<[^>]*>`)
	bareURL      = regexp.MustCompile(`<?https?://[^\s>)]+>?`)
	emphasis     = regexp.MustCompile(`\*+`)
)

func plainText(text string) (string, []string) {
	targets := []string{}
	for _, match := range markdownLink.FindAllStringSubmatch(text, -1) {
		targets = append(targets, match[2])
	}
	for _, match := range htmlTarget.FindAllStringSubmatch(text, -1) {
		targets = append(targets, match[1])
	}
	text = markdownLink.ReplaceAllString(text, "$1")
	text = htmlTag.ReplaceAllString(text, " ")
	text = bareURL.ReplaceAllString(text, "")
	text = emphasis.ReplaceAllString(text, "")
	return strings.Join(strings.Fields(text), " "), targets
}

var sentenceEnd = regexp.MustCompile(`[.!?]["')\]]*(?:\s+|$)`)

func sentencesOf(text string) []string {
	sentences := []string{}
	for _, part := range sentenceEnd.Split(text, -1) {
		if wordCount(part) > 0 {
			sentences = append(sentences, part)
		}
	}
	return sentences
}

var word = regexp.MustCompile(`[\p{L}\p{N}]`)

func wordCount(text string) int {
	count := 0
	for _, field := range strings.Fields(text) {
		if word.MatchString(field) {
			count++
		}
	}
	return count
}

var slugDrop = regexp.MustCompile(`[^\p{L}\p{N} _-]`)

func slugOf(heading string) string {
	plain, _ := plainText(heading)
	return strings.ReplaceAll(slugDrop.ReplaceAllString(strings.ToLower(plain), ""), " ", "-")
}
