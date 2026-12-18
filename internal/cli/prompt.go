package cli

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

// Prompter 封装逐行读取的交互提问
type Prompter struct {
	r *bufio.Reader
}

// NewPrompter 创建提问器
func NewPrompter(r *bufio.Reader) *Prompter { return &Prompter{r: r} }

func (p *Prompter) readLine() (string, bool) {
	line, err := p.r.ReadString('\n')
	line = strings.TrimSpace(line)
	if err != nil && line == "" {
		return "", false
	}
	return line, true
}

// String 读取字符串，空输入返回默认值；validate 为 nil 时不校验
func (p *Prompter) String(label, def string, validate func(string) error) (string, error) {
	for {
		if def != "" {
			fmt.Printf("%s [%s]: ", label, def)
		} else {
			fmt.Printf("%s: ", label)
		}
		line, ok := p.readLine()
		if !ok {
			return "", fmt.Errorf("input closed")
		}
		if line == "" {
			line = def
		}
		if validate == nil {
			return line, nil
		}
		if err := validate(line); err != nil {
			fmt.Printf("  ✗ %v\n", err)
			continue
		}
		return line, nil
	}
}

// Int 读取 [min, max] 范围内的整数
func (p *Prompter) Int(label string, def, min, max int) (int, error) {
	s, err := p.String(label, strconv.Itoa(def), func(s string) error {
		n, err := strconv.Atoi(s)
		if err != nil || n < min || n > max {
			return fmt.Errorf("please enter a number between %d and %d", min, max)
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(s)
}

// Choice 从带编号的选项中选择，返回下标
func (p *Prompter) Choice(label string, options []string, def int) (int, error) {
	fmt.Println(label)
	for i, o := range options {
		fmt.Printf("  %d) %s\n", i+1, o)
	}
	n, err := p.Int("Choose", def+1, 1, len(options))
	return n - 1, err
}

// Confirm 是/否确认
func Confirm(r *bufio.Reader, label string, def bool) bool {
	hint := "y/N"
	if def {
		hint = "Y/n"
	}
	fmt.Printf("\n%s (%s): ", label, hint)
	line, ok := NewPrompter(r).readLine()
	if !ok {
		return false
	}
	switch strings.ToLower(line) {
	case "":
		return def
	case "y", "yes":
		return true
	default:
		return false
	}
}
