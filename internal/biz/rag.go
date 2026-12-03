package biz

import (
	"math"
	"strings"
	"unicode"
)

// RAG 本地向量知识库：无需外部 embedding 服务/API key。
// 向量化 = 中文 bigram + 英文/数字词元 的哈希特征（256 维），
// 检索 = 余弦相似度，阈值以上命中直接回答。

const ragDim = 256

// RagItem 知识库条目（question 用于向量化，answer 为回答）
type RagItem struct {
	ID       int64
	Question string // 标准问法（用于向量检索）
	Keywords string // 关键词（兜底）
	Answer   string
	Vector   []float64 // 可为空，检索时按 Question 即时计算
}

// vectorize 把文本转成 256 维 TF 哈希向量
func vectorize(text string) []float64 {
	v := make([]float64, ragDim)
	runes := []rune(strings.ToLower(strings.TrimSpace(text)))
	// 中文/连续字符 bigram
	for i := 0; i+1 < len(runes); i++ {
		if unicode.IsSpace(runes[i]) || unicode.IsSpace(runes[i+1]) {
			continue
		}
		v[hash2(string(runes[i]), string(runes[i+1]))%ragDim] += 1
	}
	// 单字特征（短问题也有信号）
	for _, r := range runes {
		if !unicode.IsSpace(r) {
			v[hash2(string(r), "#")%ragDim] += 0.3
		}
	}
	// 归一化
	var sum float64
	for _, x := range v {
		sum += x * x
	}
	if sum > 0 {
		norm := math.Sqrt(sum)
		for i := range v {
			v[i] /= norm
		}
	}
	return v
}

func hash2(a, b string) int {
	var h uint32 = 2166136261
	for _, r := range a + b {
		h ^= uint32(r)
		h *= 16777619
	}
	return int(h & 0x7fffffff)
}

func cosine(a, b []float64) float64 {
	if len(a) != len(b) {
		return 0
	}
	var s float64
	for i := range a {
		s += a[i] * b[i]
	}
	return s
}

// RagSearch 向量相似度检索；返回最佳条目与相似度分数。
// threshold 建议 0.35（低于此值视为未命中）。
func RagSearch(items []RagItem, question string, threshold float64) (*RagItem, float64) {
	qv := vectorize(question)
	best, bestScore := -1, 0.0
	for i := range items {
		vec := items[i].Vector
		if len(vec) == 0 {
			vec = vectorize(items[i].Question + " " + items[i].Keywords)
		}
		score := cosine(qv, vec)
		if score > bestScore {
			best, bestScore = i, score
		}
	}
	if best < 0 || bestScore < threshold {
		return nil, bestScore
	}
	return &items[best], bestScore
}

// VectorOf 供上层入库时计算并存储向量
func VectorOf(text string) []float64 { return vectorize(text) }

// MatchKBWithRAG 先用向量检索，未命中再用关键词兜底（兼容旧 KB 条目）
func MatchKBWithRAG(rag []RagItem, legacy []KBItem, question string) (*RagItem, *KBItem) {
	if hit, score := RagSearch(rag, question, 0.32); hit != nil && score >= 0.42 {
		return hit, nil
	}
	if hit := MatchKB(legacy, question); hit != nil {
		return nil, hit
	}
	// 放宽阈值再试一次（0.32 已有基本相关性）
	if hit, _ := RagSearch(rag, question, 0.32); hit != nil {
		return hit, nil
	}
	return nil, nil
}
