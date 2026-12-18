package scanner

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/xuemian168/domain-scanner/internal/generator"
)

// 默认值与界限
const (
	DefaultLength  = 3
	DefaultSuffix  = ".li"
	DefaultPattern = "D"
	DefaultWorkers = 10
	DefaultDelayMs = 1000

	MaxWorkers = 200
	MaxLength  = 63 // DNS label 上限

	// LargeScanThreshold 超过该候选数时提示性能风险
	LargeScanThreshold = 1_000_000
)

var suffixRe = regexp.MustCompile(`^\.[a-z0-9-]+(\.[a-z0-9-]+)*$`)

// Config 是一次扫描的完整配置，CLI、向导和 Web UI 共用
type Config struct {
	Length         int      `json:"length"`
	Suffix         string   `json:"suffix"`
	Pattern        string   `json:"pattern"`
	Regex          string   `json:"regex"`
	Words          []string `json:"-"`        // 字典模式的单词
	DictName       string   `json:"dictName"` // 字典文件名，用于命令展示和输出文件名
	Workers        int      `json:"workers"`
	DelayMs        int      `json:"delayMs"`
	ShowRegistered bool     `json:"showRegistered"`
}

// DefaultConfig 返回与 CLI 默认参数一致的配置
func DefaultConfig() Config {
	return Config{
		Length:  DefaultLength,
		Suffix:  DefaultSuffix,
		Pattern: DefaultPattern,
		Workers: DefaultWorkers,
		DelayMs: DefaultDelayMs,
	}
}

// DictMode 是否为字典模式
func (c Config) DictMode() bool {
	return len(c.Words) > 0 || c.DictName != ""
}

// Normalized 返回规范化后的副本（后缀补点、小写、去空白）
func (c Config) Normalized() Config {
	out := c
	out.Suffix = strings.ToLower(strings.TrimSpace(out.Suffix))
	if out.Suffix != "" && !strings.HasPrefix(out.Suffix, ".") {
		out.Suffix = "." + out.Suffix
	}
	out.Regex = strings.TrimSpace(out.Regex)
	return out
}

// ValidateSuffix 校验规范化后的后缀
func ValidateSuffix(suffix string) error {
	if !suffixRe.MatchString(suffix) {
		return fmt.Errorf("invalid suffix %q (example: .com)", suffix)
	}
	return nil
}

// Validate 校验配置，返回面向用户的错误信息
func (c Config) Validate() error {
	if err := ValidateSuffix(c.Suffix); err != nil {
		return err
	}
	if c.Workers < 1 || c.Workers > MaxWorkers {
		return fmt.Errorf("workers must be between 1 and %d", MaxWorkers)
	}
	if c.DelayMs < 0 {
		return fmt.Errorf("delay must not be negative")
	}
	if c.DictMode() {
		if len(c.Words) == 0 {
			return generator.ErrEmptyDictionary
		}
	} else {
		if c.Length < 1 || c.Length > MaxLength {
			return fmt.Errorf("length must be between 1 and %d", MaxLength)
		}
		if _, err := generator.Charset(c.Pattern); err != nil {
			return err
		}
	}
	if _, err := generator.CompileRegex(c.Regex); err != nil {
		return err
	}
	_, err := generator.SpaceSize(c.generatorOptions())
	return err
}

func (c Config) generatorOptions() generator.Options {
	return generator.Options{
		Length:  c.Length,
		Suffix:  c.Suffix,
		Pattern: c.Pattern,
		Regex:   c.Regex,
		Words:   c.Words,
	}
}

// Estimate 是扫描规模预估
type Estimate struct {
	Total     int64         `json:"total"` // 正则过滤前的候选数上限
	Duration  time.Duration `json:"-"`     // 预计耗时（只计 delay，不含网络耗时）
	DurationS float64       `json:"durationSeconds"`
	LargeScan bool          `json:"largeScan"`
	Command   string        `json:"command"`
}

// EstimateScan 估算扫描规模。调用前应先 Validate。
func EstimateScan(c Config) Estimate {
	total, _ := generator.SpaceSize(c.generatorOptions())
	var d time.Duration
	if c.Workers > 0 {
		d = time.Duration(total) * time.Duration(c.DelayMs) * time.Millisecond / time.Duration(c.Workers)
	}
	return Estimate{
		Total:     total,
		Duration:  d,
		DurationS: d.Seconds(),
		LargeScan: total > LargeScanThreshold,
		Command:   c.Command(),
	}
}

// Preview 返回正则过滤后的样例与匹配数量
func Preview(c Config, n int, budget time.Duration) (generator.SampleResult, error) {
	return generator.Sample(c.generatorOptions(), n, budget)
}

// Command 生成等价的命令行，帮助用户学习 CLI 用法
func (c Config) Command() string {
	parts := []string{"domain-scanner"}
	if c.DictMode() {
		name := c.DictName
		if name == "" {
			name = "words.txt"
		}
		parts = append(parts, "-dict", shellQuote(name))
	} else {
		parts = append(parts, "-l", fmt.Sprint(c.Length), "-p", c.Pattern)
	}
	parts = append(parts, "-s", c.Suffix)
	if c.Regex != "" {
		parts = append(parts, "-r", shellQuote(c.Regex))
	}
	if c.Workers != DefaultWorkers {
		parts = append(parts, "-workers", fmt.Sprint(c.Workers))
	}
	if c.DelayMs != DefaultDelayMs {
		parts = append(parts, "-delay", fmt.Sprint(c.DelayMs))
	}
	if c.ShowRegistered {
		parts = append(parts, "-show-registered")
	}
	return strings.Join(parts, " ")
}

// shellQuote 优先使用双引号（与 README 示例一致，Windows 也能用），
// 含 shell 特殊字符时退回单引号
func shellQuote(s string) string {
	if s != "" && !strings.ContainsAny(s, " \t\"'$`\\!*?[]{}()<>|&;^") {
		return s
	}
	// 末尾的 $（正则锚点）在双引号中是安全的
	if !strings.ContainsAny(strings.TrimSuffix(s, "$"), "\"$`\\!") {
		return `"` + s + `"`
	}
	return `'` + strings.ReplaceAll(s, `'`, `'\''`) + `'`
}

var unsafeFileChars = regexp.MustCompile(`[^a-zA-Z0-9_-]+`)

// OutputFile 返回结果文件名；kind 为 "available" 或 "registered"
func (c Config) OutputFile(kind string) string {
	tld := strings.TrimPrefix(c.Suffix, ".")
	if c.DictMode() {
		base := strings.TrimSuffix(filepath.Base(c.DictName), filepath.Ext(c.DictName))
		base = strings.Trim(unsafeFileChars.ReplaceAllString(base, "_"), "_")
		if base == "" {
			base = "words"
		}
		return fmt.Sprintf("%s_domains_dict_%s_%s.txt", kind, base, tld)
	}
	return fmt.Sprintf("%s_domains_%s_%d_%s.txt", kind, c.Pattern, c.Length, tld)
}
