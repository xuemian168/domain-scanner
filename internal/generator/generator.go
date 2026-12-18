package generator

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"github.com/dlclark/regexp2"
)

const (
	letters = "abcdefghijklmnopqrstuvwxyz"
	numbers = "0123456789"

	regexMatchTimeout = 100 * time.Millisecond
	maxRegexLength    = 200
	maxQuantifiers    = 5
)

// Options 描述要生成的域名集合。
// Words 非空时为字典模式，此时 Length 与 Pattern 被忽略。
type Options struct {
	Length  int
	Suffix  string
	Pattern string // d: 数字, D: 字母, a: 字母+数字
	Regex   string // 只匹配域名前缀
	Words   []string
}

// DomainGenerator 包含生成的域名和计数信息
type DomainGenerator struct {
	Domains    <-chan string
	TotalCount int64           // 生成空间上限（正则过滤前）
	Generated  *int64          // 实际已生成数量（atomic）
	Done       <-chan struct{} // 生成结束（含取消）后关闭
}

// Charset 返回 pattern 对应的字符集
func Charset(pattern string) (string, error) {
	switch pattern {
	case "d":
		return numbers, nil
	case "D":
		return letters, nil
	case "a":
		return letters + numbers, nil
	default:
		return "", fmt.Errorf("invalid pattern %q: use d (numbers), D (letters) or a (alphanumeric)", pattern)
	}
}

// SpaceSize 返回正则过滤前的候选数量上限
func SpaceSize(opts Options) (int64, error) {
	if len(opts.Words) > 0 {
		return int64(len(opts.Words)), nil
	}
	charset, err := Charset(opts.Pattern)
	if err != nil {
		return 0, err
	}
	if opts.Length <= 0 {
		return 0, fmt.Errorf("length must be positive")
	}
	total := int64(1)
	for i := 0; i < opts.Length; i++ {
		total *= int64(len(charset))
		if total < 0 || total > 1<<53 {
			return 0, fmt.Errorf("length %d is too large for pattern %s", opts.Length, opts.Pattern)
		}
	}
	return total, nil
}

// CompileRegex 校验并编译正则；空字符串返回 nil
func CompileRegex(pattern string) (*regexp2.Regexp, error) {
	if pattern == "" {
		return nil, nil
	}
	if err := validateRegexComplexity(pattern); err != nil {
		return nil, fmt.Errorf("regex pattern rejected: %w", err)
	}
	regex, err := regexp2.Compile(pattern, regexp2.None)
	if err != nil {
		return nil, fmt.Errorf("invalid regex pattern: %w", err)
	}
	regex.MatchTimeout = regexMatchTimeout
	return regex, nil
}

// Generate 启动生成协程。ctx 取消时停止生成并关闭通道。
func Generate(ctx context.Context, opts Options) (*DomainGenerator, error) {
	total, err := SpaceSize(opts)
	if err != nil {
		return nil, err
	}
	regex, err := CompileRegex(opts.Regex)
	if err != nil {
		return nil, err
	}

	domainChan := make(chan string, 1000)
	done := make(chan struct{})
	var generated int64

	emit := func(name string) bool {
		if !matches(regex, name) {
			return true
		}
		select {
		case domainChan <- name + opts.Suffix:
			atomic.AddInt64(&generated, 1)
			return true
		case <-ctx.Done():
			return false
		}
	}

	go func() {
		defer close(done)
		defer close(domainChan)
		forEachCandidate(ctx, opts, emit)
	}()

	return &DomainGenerator{Domains: domainChan, TotalCount: total, Generated: &generated, Done: done}, nil
}

// SampleResult 是正则预览的结果
type SampleResult struct {
	Samples   []string // 前 N 个匹配的域名
	Matched   int64    // 已扫描范围内的匹配数
	Scanned   int64    // 已扫描的候选数
	Exhausted bool     // true 表示已扫描完整空间，Matched 为精确值
}

// Sample 在时间预算内扫描候选空间，用于界面上的实时预览
func Sample(opts Options, n int, budget time.Duration) (SampleResult, error) {
	if _, err := SpaceSize(opts); err != nil {
		return SampleResult{}, err
	}
	regex, err := CompileRegex(opts.Regex)
	if err != nil {
		return SampleResult{}, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), budget)
	defer cancel()

	var res SampleResult
	completed := forEachCandidate(ctx, opts, func(name string) bool {
		res.Scanned++
		if matches(regex, name) {
			res.Matched++
			if len(res.Samples) < n {
				res.Samples = append(res.Samples, name+opts.Suffix)
			}
		}
		return true
	})
	res.Exhausted = completed
	return res, nil
}

// forEachCandidate 依次回调每个候选前缀；fn 返回 false 或 ctx 取消时停止。
// 返回 true 表示完整遍历。
func forEachCandidate(ctx context.Context, opts Options, fn func(string) bool) bool {
	if len(opts.Words) > 0 {
		for i, word := range opts.Words {
			if i%256 == 0 && ctx.Err() != nil {
				return false
			}
			if !fn(word) {
				return false
			}
		}
		return true
	}

	charset, err := Charset(opts.Pattern)
	if err != nil || opts.Length <= 0 {
		return true
	}
	size := len(charset)
	buf := make([]byte, opts.Length)
	idx := make([]int, opts.Length)
	for i := range buf {
		buf[i] = charset[0]
	}

	// 里程表式迭代：避免递归和大整数计数
	for count := 0; ; count++ {
		if count%256 == 0 && ctx.Err() != nil {
			return false
		}
		if !fn(string(buf)) {
			return false
		}
		pos := opts.Length - 1
		for pos >= 0 {
			idx[pos]++
			if idx[pos] < size {
				buf[pos] = charset[idx[pos]]
				break
			}
			idx[pos] = 0
			buf[pos] = charset[0]
			pos--
		}
		if pos < 0 {
			return true
		}
	}
}

func matches(regex *regexp2.Regexp, name string) bool {
	if regex == nil {
		return true
	}
	ok, err := regex.MatchString(name)
	return err == nil && ok
}

// validateRegexComplexity 检查正则表达式的复杂度，防止潜在的 ReDoS 攻击
func validateRegexComplexity(pattern string) error {
	if len(pattern) > maxRegexLength {
		return fmt.Errorf("regex pattern too long (max %d characters)", maxRegexLength)
	}

	dangerousPatterns := []string{
		"(.*)*",
		"(.+)+",
		"(a+)+",
		"(a*)*",
		"(.{0,})*",
		"(\\w+)*\\w*",
	}
	for _, dangerous := range dangerousPatterns {
		if strings.Contains(pattern, dangerous) {
			return fmt.Errorf("detected potentially dangerous regex pattern: %s", dangerous)
		}
	}

	if strings.Count(pattern, "+")+strings.Count(pattern, "*") > maxQuantifiers {
		return fmt.Errorf("too many quantifiers in regex pattern (max %d)", maxQuantifiers)
	}
	return nil
}

// ReadDictionaryFile 读取字典文件
func ReadDictionaryFile(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open dictionary file: %w", err)
	}
	defer file.Close()
	return ParseDictionary(file)
}

// ErrEmptyDictionary 表示字典中没有有效单词
var ErrEmptyDictionary = errors.New("dictionary is empty or contains no valid words")

// ParseDictionary 解析字典内容：每行一个词，忽略空行和含空格的行，去重并转小写
func ParseDictionary(r io.Reader) ([]string, error) {
	seen := make(map[string]bool)
	var words []string
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		word := strings.ToLower(strings.TrimSpace(scanner.Text()))
		if word == "" || strings.ContainsAny(word, " \t") || seen[word] {
			continue
		}
		seen[word] = true
		words = append(words, word)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading dictionary: %w", err)
	}
	if len(words) == 0 {
		return nil, ErrEmptyDictionary
	}
	return words, nil
}
