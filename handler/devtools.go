package handler

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"math/big"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type Devtools struct {
	ctx context.Context
}

func NewDevtools() *Devtools {
	return &Devtools{}
}

// ── 结果类型 ──

type JwtResult struct {
	Header  map[string]any `json:"header"`
	Payload map[string]any `json:"payload"`
	Error   string         `json:"error,omitempty"`
}

type CronResult struct {
	Expression string   `json:"expression"`
	Desc       string   `json:"desc"`
	NextRuns   []string `json:"nextRuns"`
}

type DiffLine struct {
	Type  string `json:"type"` // add / remove / same
	Text  string `json:"text"`
	LineA *int   `json:"lineA"`
	LineB *int   `json:"lineB"`
}

type TextStatsResult struct {
	Chars       int `json:"chars"`
	CharsNoSp   int `json:"charsNoSpace"`
	Lines       int `json:"lines"`
	Words       int `json:"words"`
	Bytes       int `json:"bytes"`
	Upper       int `json:"upper"`
	Lower       int `json:"lower"`
	Digits      int `json:"digits"`
	CN          int `json:"cn"`
}

// ── JWT 解析 ──

func (d *Devtools) ParseJwt(token string) JwtResult {
	result := JwtResult{}
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		result.Error = "无效的 JWT 格式（应为 header.payload.signature）"
		return result
	}
	header, err := decodeBase64Url(parts[0])
	if err != nil {
		result.Error = "Header 解码失败: " + err.Error()
		return result
	}
	payload, err := decodeBase64Url(parts[1])
	if err != nil {
		result.Error = "Payload 解码失败: " + err.Error()
		return result
	}

	var h map[string]any
	if err := json.Unmarshal(header, &h); err != nil {
		result.Error = "Header JSON 解析失败"
		return result
	}

	var p map[string]any
	if err := json.Unmarshal(payload, &p); err != nil {
		result.Error = "Payload JSON 解析失败"
		return result
	}

	// 格式化时间戳字段
	for _, k := range []string{"iat", "exp", "nbf"} {
		if v, ok := p[k]; ok {
			if ts, ok := toFloat64(v); ok {
				t := time.Unix(int64(ts), 0)
				p["_"+k] = t.Format("2006-01-02 15:04:05")
			}
		}
	}

	result.Header = h
	result.Payload = p
	return result
}

func decodeBase64Url(s string) ([]byte, error) {
	s = strings.ReplaceAll(s, "-", "+")
	s = strings.ReplaceAll(s, "_", "/")
	switch len(s) % 4 {
	case 2:
		s += "=="
	case 3:
		s += "="
	}
	return base64.StdEncoding.DecodeString(s)
}

func toFloat64(v any) (float64, bool) {
	switch val := v.(type) {
	case float64:
		return val, true
	case float32:
		return float64(val), true
	case json.Number:
		f, err := val.Float64()
		return f, err == nil
	}
	return 0, false
}

// ── 时间戳转换 ──

func (d *Devtools) ConvertTimestamp(val string, mode string) string {
	val = strings.TrimSpace(val)
	if mode == "ts2date" {
		val = strings.ReplaceAll(val, ",", "")
		ts, err := strconv.ParseInt(val, 10, 64)
		if err != nil {
			return "错误: 无效的时间戳"
		}
		if ts > 0 && ts < 1e12 {
			ts *= 1000
		}
		t := time.UnixMilli(ts)
		if t.IsZero() || t.Year() < 1970 {
			return "错误: 无效的时间戳"
		}
		return fmt.Sprintf("ISO 格式:  %s\n本地时间:  %s\nUTC 时间:  %s\n毫秒时间戳: %d\n秒级时间戳: %d",
			t.Format(time.RFC3339),
			t.Format("2006-01-02 15:04:05"),
			t.UTC().Format("2006-01-02 15:04:05"),
			t.UnixMilli(),
			t.Unix(),
		)
	}
	// date2ts — 尝试多种格式
	layouts := []string{
		"2006-01-02T15:04:05Z07:00",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"2006-01-02",
		"2006/01/02 15:04:05",
		"2006/01/02",
	}
	var t time.Time
	var err error
	for _, l := range layouts {
		t, err = time.Parse(l, val)
		if err == nil {
			break
		}
	}
	if err != nil {
		return "错误: 无效的日期格式（支持 ISO 和本地格式）"
	}
	return fmt.Sprintf("毫秒时间戳: %d\n秒级时间戳: %d\nISO 格式:   %s",
		t.UnixMilli(), t.Unix(), t.Format(time.RFC3339))
}

// ── Base64 编解码 ──

func (d *Devtools) ConvertBase64(text string, mode string) string {
	if mode == "encode" {
		return base64.StdEncoding.EncodeToString([]byte(text))
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(text))
	if err != nil {
		return "错误: 无效的 Base64 字符串"
	}
	return string(decoded)
}

// ── URL 编解码 ──

func (d *Devtools) ConvertUrl(text string, mode string) string {
	if mode == "encode" {
		return url.QueryEscape(text)
	}
	decoded, err := url.QueryUnescape(text)
	if err != nil {
		return "错误: 无效的编码字符串"
	}
	return decoded
}

// ── Unicode 编解码 ──

func (d *Devtools) ConvertUnicode(text string) string {
	text = strings.TrimSpace(text)
	if strings.HasPrefix(text, "\\u") {
		return unicodeDecode(text)
	}
	return unicodeEncode(text)
}

func unicodeDecode(s string) string {
	re := regexp.MustCompile(`\\u([0-9a-fA-F]{4})`)
	return re.ReplaceAllStringFunc(s, func(match string) string {
		hexStr := match[2:]
		code, _ := strconv.ParseInt(hexStr, 16, 32)
		return string(rune(code))
	})
}

func unicodeEncode(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r > 127 {
			b.WriteString(fmt.Sprintf("\\u%04x", r))
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// ── HTML 实体编解码 ──

func (d *Devtools) ConvertHtmlEntity(text string, mode string) string {
	if mode == "encode" {
		return html.EscapeString(text)
	}
	return html.UnescapeString(text)
}

// ── UUID 生成 ──

func (d *Devtools) GenerateUuid() string {
	uuid := make([]byte, 16)
	rand.Read(uuid)
	uuid[6] = (uuid[6] & 0x0f) | 0x40
	uuid[8] = (uuid[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		uuid[0:4], uuid[4:6], uuid[6:8], uuid[8:10], uuid[10:16])
}

// ── 随机字符串 ──

func (d *Devtools) GenerateRandomString(length int, upper, lower, number, special bool) string {
	var charset string
	if upper {
		charset += "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	}
	if lower {
		charset += "abcdefghijklmnopqrstuvwxyz"
	}
	if number {
		charset += "0123456789"
	}
	if special {
		charset += "!@#$%^&*()_+-=[]{}|;:,.<>?"
	}
	if len(charset) == 0 {
		return "错误: 请至少选择一种字符类型"
	}
	result := make([]byte, length)
	for i := range result {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		result[i] = charset[n.Int64()]
	}
	return string(result)
}

// ── 颜色转换 ──

func (d *Devtools) ConvertColor(val string, format string) string {
	val = strings.TrimSpace(val)
	r, g, b, err := parseColor(val)
	if err != nil {
		return "错误: " + err.Error()
	}
	switch format {
	case "hex":
		return "#" + hex.EncodeToString([]byte{byte(r), byte(g), byte(b)})
	case "rgb":
		return fmt.Sprintf("rgb(%d, %d, %d)", r, g, b)
	case "hsl":
		h, s, l := rgbToHsl(r, g, b)
		return fmt.Sprintf("hsl(%d, %d%%, %d%%)", h, s, l)
	}
	return "错误: 未知格式"
}

func parseColor(val string) (r, g, b int, err error) {
	if strings.HasPrefix(val, "#") {
		hex := val[1:]
		switch len(hex) {
		case 3:
			r, _ = strconv.Atoi(hex[0:1] + hex[0:1])
			g, _ = strconv.Atoi(hex[1:2] + hex[1:2])
			b, _ = strconv.Atoi(hex[2:3] + hex[2:3])
		case 6:
			r64, _ := strconv.ParseInt(hex[0:2], 16, 0)
			g64, _ := strconv.ParseInt(hex[2:4], 16, 0)
			b64, _ := strconv.ParseInt(hex[4:6], 16, 0)
			r, g, b = int(r64), int(g64), int(b64)
		default:
			return 0, 0, 0, fmt.Errorf("无效的 HEX 颜色格式")
		}
		return
	}
	re := regexp.MustCompile(`[\d.]+`)
	matches := re.FindAllString(val, -1)
	if len(matches) < 3 {
		return 0, 0, 0, fmt.Errorf("无法解析颜色值，支持 #hex、rgb()、hsl()")
	}
	v0, _ := strconv.ParseFloat(matches[0], 64)
	v1, _ := strconv.ParseFloat(matches[1], 64)
	v2, _ := strconv.ParseFloat(matches[2], 64)

	if strings.HasPrefix(val, "hsl") {
		return hslToRgb(int(v0), int(v1), int(v2))
	}
	r, g, b = int(v0), int(v1), int(v2)
	return
}

func rgbToHsl(r, g, b int) (int, int, int) {
	rf, gf, bf := float64(r)/255, float64(g)/255, float64(b)/255
	max := max(rf, gf, bf)
	min := min(rf, gf, bf)
	l := (max + min) / 2
	if max == min {
		return 0, 0, int(l * 100)
	}
	d := max - min
	var s float64
	if l > 0.5 {
		s = d / (2 - max - min)
	} else {
		s = d / (max + min)
	}
	var h float64
	switch max {
	case rf:
		h = (gf-bf)/d + func() float64 {
			if gf < bf {
				return 6
			}
			return 0
		}()
	case gf:
		h = (bf-rf)/d + 2
	default:
		h = (rf-gf)/d + 4
	}
	h *= 60
	return int(h), int(s * 100), int(l * 100)
}

func hslToRgb(h, s, l int) (int, int, int, error) {
	hf := float64(h) / 360
	sf := float64(s) / 100
	lf := float64(l) / 100
	if sf == 0 {
		v := int(lf * 255)
		return v, v, v, nil
	}
	var q float64
	if lf < 0.5 {
		q = lf * (1 + sf)
	} else {
		q = lf + sf - lf*sf
	}
	p := 2*lf - q
	return int(hueToRgb(p, q, hf+1.0/3) * 255),
		int(hueToRgb(p, q, hf) * 255),
		int(hueToRgb(p, q, hf-1.0/3) * 255), nil
}

func hueToRgb(p, q, t float64) float64 {
	if t < 0 {
		t += 1
	}
	if t > 1 {
		t -= 1
	}
	if t < 1.0/6 {
		return p + (q-p)*6*t
	}
	if t < 0.5 {
		return q
	}
	if t < 2.0/3 {
		return p + (q-p)*(2.0/3-t)*6
	}
	return p
}

// ── 进制转换 ──

func (d *Devtools) ConvertNumberBase(val string, fromBase int) string {
	val = strings.TrimSpace(val)
	if val == "" {
		return "错误: 请输入要转换的数值"
	}
	val = strings.TrimPrefix(val, "0x")
	val = strings.TrimPrefix(val, "0X")
	val = strings.TrimPrefix(val, "0b")
	val = strings.TrimPrefix(val, "0B")
	val = strings.TrimPrefix(val, "0o")
	val = strings.TrimPrefix(val, "0O")

	parsed, err := strconv.ParseInt(val, fromBase, 64)
	if err != nil {
		names := map[int]string{2: "二进制", 8: "八进制", 10: "十进制", 16: "十六进制"}
		return fmt.Sprintf("错误: 无效的%s数值", names[fromBase])
	}
	return fmt.Sprintf("二进制:   0b%s\n八进制:   0o%s\n十进制:   %d\n十六进制: 0x%s",
		strconv.FormatInt(parsed, 2),
		strconv.FormatInt(parsed, 8),
		parsed,
		strings.ToUpper(strconv.FormatInt(parsed, 16)),
	)
}

// ── 文本统计 ──

func (d *Devtools) CalcTextStats(text string) TextStatsResult {
	chars := utf8.RuneCountInString(text)
	charsNoSp := utf8.RuneCountInString(strings.Map(func(r rune) rune {
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' {
			return -1
		}
		return r
	}, text))
	lines := strings.Count(text, "\n") + 1
	if text == "" {
		lines = 0
	}
	words := len(strings.Fields(text))
	byts := len(text)
	upper := len(regexp.MustCompile(`[A-Z]`).FindAllString(text, -1))
	lower := len(regexp.MustCompile(`[a-z]`).FindAllString(text, -1))
	digits := len(regexp.MustCompile(`\d`).FindAllString(text, -1))
	cn := len(regexp.MustCompile(`\p{Han}`).FindAllString(text, -1))

	return TextStatsResult{
		Chars: chars, CharsNoSp: charsNoSp, Lines: lines, Words: words,
		Bytes: byts, Upper: upper, Lower: lower, Digits: digits, CN: cn,
	}
}

// ── Crontab 表达式生成 ──

func (d *Devtools) GenerateCron(minute, hour, day, month, weekday string) CronResult {
	expr := minute + " " + hour + " " + day + " " + month + " " + weekday
	desc := describeCron(expr)
	nextRuns := getNextCronRuns(expr, 5)

	var runs []string
	for _, t := range nextRuns {
		runs = append(runs, t.Format("2006-01-02 15:04:05 Mon"))
	}
	return CronResult{Expression: expr, Desc: desc, NextRuns: runs}
}

func describeCron(expr string) string {
	parts := strings.Fields(expr)
	if len(parts) != 5 {
		return "无效的表达式"
	}
	min, hour, day, month, wday := parts[0], parts[1], parts[2], parts[3], parts[4]
	if min == "*" && hour == "*" && day == "*" && month == "*" && wday == "*" {
		return "每分钟执行一次"
	}

	dayNames := map[int]string{0: "周日", 1: "周一", 2: "周二", 3: "周三", 4: "周四", 5: "周五", 6: "周六", 7: "周日"}
	monthNames := map[int]string{1: "1月", 2: "2月", 3: "3月", 4: "4月", 5: "5月", 6: "6月", 7: "7月", 8: "8月", 9: "9月", 10: "10月", 11: "11月", 12: "12月"}

	fieldDesc := func(val, unit string, names map[int]string) string {
		if val == "*" {
			return ""
		}
		if strings.Contains(val, ",") {
			var items []string
			for _, v := range strings.Split(val, ",") {
				if names != nil {
					if n, err := strconv.Atoi(v); err == nil {
						if name, ok := names[n]; ok {
							items = append(items, name)
							continue
						}
					}
				}
				items = append(items, v)
			}
			return "的" + strings.Join(items, "、")
		}
		if strings.Contains(val, "/") {
			parts := strings.SplitN(val, "/", 2)
			base, step := parts[0], parts[1]
			baseDesc := "从0开始"
			if base != "*" {
				baseDesc = "从" + base + "开始"
			}
			return " " + baseDesc + "每" + step + unit
		}
		if strings.Contains(val, "-") {
			parts := strings.SplitN(val, "-", 2)
			return " " + parts[0] + "-" + parts[1] + unit
		}
		if names != nil {
			if n, err := strconv.Atoi(val); err == nil {
				if name, ok := names[n]; ok {
					return " " + name
				}
			}
		}
		return " 第" + val + unit
	}

	var ps []string
	if min != "*" {
		ps = append(ps, "分钟"+fieldDesc(min, "分钟", nil))
	}
	if hour != "*" {
		ps = append(ps, "小时"+fieldDesc(hour, "点", nil))
	}
	if day != "*" {
		ps = append(ps, "日期"+fieldDesc(day, "日", nil))
	}
	if month != "*" {
		ps = append(ps, "月份"+fieldDesc(month, "", monthNames))
	}
	if wday != "*" {
		ps = append(ps, "星期"+fieldDesc(wday, "", dayNames))
	}
	if len(ps) == 0 {
		return "每分钟执行一次"
	}
	return strings.Join(ps, "，")
}

func getNextCronRuns(expr string, count int) []time.Time {
	parts := strings.Fields(expr)
	if len(parts) != 5 {
		return nil
	}

	matchField := func(val string, cur int) bool {
		if val == "*" {
			return true
		}
		for _, part := range strings.Split(val, ",") {
			if strings.Contains(part, "/") {
				sub := strings.SplitN(part, "/", 2)
				base := 0
				if sub[0] != "*" {
					base, _ = strconv.Atoi(sub[0])
				}
				step, _ := strconv.Atoi(sub[1])
				if step > 0 && (cur-base)%step == 0 && cur >= base {
					return true
				}
			} else if strings.Contains(part, "-") {
				sub := strings.SplitN(part, "-", 2)
				s, _ := strconv.Atoi(sub[0])
				e, _ := strconv.Atoi(sub[1])
				if cur >= s && cur <= e {
					return true
				}
			} else {
				v, _ := strconv.Atoi(part)
				if v == cur {
					return true
				}
			}
		}
		return false
	}

	var results []time.Time
	now := time.Now().Truncate(time.Minute).Add(time.Minute)
	cursor := now
	for iter := 0; iter < 366*24*60 && len(results) < count; iter++ {
		if matchField(parts[0], cursor.Minute()) &&
			matchField(parts[1], cursor.Hour()) &&
			matchField(parts[2], cursor.Day()) &&
			matchField(parts[3], int(cursor.Month())) &&
			matchField(parts[4], int(cursor.Weekday())) {
			results = append(results, cursor)
		}
		cursor = cursor.Add(time.Minute)
	}
	return results
}

// ── 文本比较 ──

func (d *Devtools) ComputeDiff(textA, textB string) []DiffLine {
	linesA := strings.Split(textA, "\n")
	linesB := strings.Split(textB, "\n")
	return diffLines(linesA, linesB)
}

func diffLines(a, b []string) []DiffLine {
	m, n := len(a), len(b)
	dp := make([][]int, m+1)
	for i := range dp {
		dp[i] = make([]int, n+1)
	}
	for i := 1; i <= m; i++ {
		for j := 1; j <= n; j++ {
			if a[i-1] == b[j-1] {
				dp[i][j] = dp[i-1][j-1] + 1
			} else {
				dp[i][j] = max(dp[i-1][j], dp[i][j-1])
			}
		}
	}

	var result []DiffLine
	i, j := m, n
	for i > 0 || j > 0 {
		if i > 0 && j > 0 && a[i-1] == b[j-1] {
			la, lb := i, j
			result = append([]DiffLine{{Type: "same", Text: a[i-1], LineA: &la, LineB: &lb}}, result...)
			i--
			j--
		} else if j > 0 && (i == 0 || dp[i][j-1] >= dp[i-1][j]) {
			lb := j
			result = append([]DiffLine{{Type: "add", Text: b[j-1], LineB: &lb}}, result...)
			j--
		} else {
			la := i
			result = append([]DiffLine{{Type: "remove", Text: a[i-1], LineA: &la}}, result...)
			i--
		}
	}
	return result
}

// ── Docker Run 转 docker-compose ──

type DockerCompose struct {
	Image         string   `json:"image"`
	ContainerName string   `json:"container_name"`
	Ports         []string `json:"ports"`
	Volumes       []string `json:"volumes"`
	Environment   []string `json:"environment"`
	Restart       string   `json:"restart"`
	Network       string   `json:"network"`
	Command       []string `json:"command"`
	ExtraHosts    []string `json:"extra_hosts"`
	Labels        []string `json:"labels"`
	CapAdd        []string `json:"cap_add"`
}

func (d *Devtools) DockerRunToCompose(command string) string {
	command = strings.TrimSpace(command)
	if command == "" {
		return "错误: 请输入 docker run 命令"
	}
	if !strings.HasPrefix(command, "docker run") && !strings.HasPrefix(command, "docker  run") {
		// allow extra spaces
		matched, _ := regexp.MatchString(`^\s*docker\s+run\b`, command)
		if !matched {
			return "错误: 不是有效的 docker run 命令"
		}
	}

	parsed := parseDockerRun(command)
	return parsed.ToYAML()
}

func parseDockerRun(cmd string) DockerCompose {
	// 规范化空白
	cmd = regexp.MustCompile(`\\\n`).ReplaceAllString(cmd, " ")
	cmd = regexp.MustCompile(`\s+`).ReplaceAllString(cmd, " ")
	cmd = strings.TrimSpace(cmd)

	tokens := tokenize(cmd)
	result := DockerCompose{}

	i := 0
	// 跳过 docker run
	for i < len(tokens) && (tokens[i] == "docker" || tokens[i] == "run") {
		i++
	}

	for i < len(tokens) {
		tok := tokens[i]
		switch {
		case tok == "--name" && i+1 < len(tokens):
			i++
			result.ContainerName = tokens[i]
		case (tok == "-p" || tok == "--publish") && i+1 < len(tokens):
			i++
			result.Ports = append(result.Ports, tokens[i])
		case (tok == "-v" || tok == "--volume") && i+1 < len(tokens):
			i++
			result.Volumes = append(result.Volumes, tokens[i])
		case (tok == "-e" || tok == "--env") && i+1 < len(tokens):
			i++
			result.Environment = append(result.Environment, tokens[i])
		case tok == "--restart" && i+1 < len(tokens):
			i++
			result.Restart = tokens[i]
		case tok == "--network" && i+1 < len(tokens):
			i++
			result.Network = tokens[i]
		case tok == "--add-host" && i+1 < len(tokens):
			i++
			result.ExtraHosts = append(result.ExtraHosts, tokens[i])
		case (tok == "-l" || tok == "--label") && i+1 < len(tokens):
			i++
			result.Labels = append(result.Labels, tokens[i])
		case tok == "--cap-add" && i+1 < len(tokens):
			i++
			result.CapAdd = append(result.CapAdd, tokens[i])
		case tok == "--entrypoint" && i+1 < len(tokens):
			i++
			result.Command = append(result.Command, "--entrypoint", tokens[i])
		case strings.HasPrefix(tok, "-"):
			// 跳过其他标志
		default:
			if result.Image == "" {
				result.Image = tok
			} else {
				result.Command = append(result.Command, tok)
			}
		}
		i++
	}

	if result.Image == "" {
		result.Image = "<未找到镜像名>"
	}
	return result
}

func tokenize(s string) []string {
	var tokens []string
	i := 0
	for i < len(s) {
		for i < len(s) && s[i] == ' ' {
			i++
		}
		if i >= len(s) {
			break
		}
		if s[i] == '"' || s[i] == '\'' {
			quote := s[i]
			j := i + 1
			for j < len(s) && s[j] != byte(quote) {
				j++
			}
			tokens = append(tokens, s[i+1:j])
			i = j + 1
		} else {
			j := i
			for j < len(s) && s[j] != ' ' {
				j++
			}
			tokens = append(tokens, s[i:j])
			i = j
		}
	}
	return tokens
}

func (dc *DockerCompose) ToYAML() string {
	var b strings.Builder
	b.WriteString("version: '3.8'\nservices:\n")
	svcName := dc.ContainerName
	if svcName == "" {
		svcName = sanitizeServiceName(dc.Image)
	}
	b.WriteString(fmt.Sprintf("  %s:\n", svcName))
	b.WriteString(fmt.Sprintf("    image: %s\n", dc.Image))
	if dc.ContainerName != "" {
		b.WriteString(fmt.Sprintf("    container_name: %s\n", dc.ContainerName))
	}
	if len(dc.Ports) > 0 {
		b.WriteString("    ports:\n")
		for _, p := range dc.Ports {
			b.WriteString(fmt.Sprintf("      - \"%s\"\n", p))
		}
	}
	if len(dc.Volumes) > 0 {
		b.WriteString("    volumes:\n")
		for _, v := range dc.Volumes {
			b.WriteString(fmt.Sprintf("      - %s\n", v))
		}
	}
	if len(dc.Environment) > 0 {
		b.WriteString("    environment:\n")
		for _, e := range dc.Environment {
			b.WriteString(fmt.Sprintf("      - %s\n", e))
		}
	}
	if dc.Restart != "" {
		b.WriteString(fmt.Sprintf("    restart: %s\n", dc.Restart))
	}
	if dc.Network != "" {
		b.WriteString(fmt.Sprintf("    network_mode: %s\n", dc.Network))
	}
	if len(dc.ExtraHosts) > 0 {
		b.WriteString("    extra_hosts:\n")
		for _, h := range dc.ExtraHosts {
			b.WriteString(fmt.Sprintf("      - \"%s\"\n", h))
		}
	}
	if len(dc.Labels) > 0 {
		b.WriteString("    labels:\n")
		for _, l := range dc.Labels {
			b.WriteString(fmt.Sprintf("      - \"%s\"\n", l))
		}
	}
	if len(dc.CapAdd) > 0 {
		b.WriteString("    cap_add:\n")
		for _, c := range dc.CapAdd {
			b.WriteString(fmt.Sprintf("      - %s\n", c))
		}
	}
	if len(dc.Command) > 0 {
		quoted := make([]string, len(dc.Command))
		for idx, c := range dc.Command {
			if strings.Contains(c, " ") {
				quoted[idx] = "\"" + c + "\""
			} else {
				quoted[idx] = c
			}
		}
		b.WriteString(fmt.Sprintf("    command: %s\n", strings.Join(quoted, " ")))
	}
	return b.String()
}

func sanitizeServiceName(image string) string {
	s := strings.ReplaceAll(image, ":", "_")
	s = strings.ReplaceAll(s, "/", "_")
	s = regexp.MustCompile(`[^a-zA-Z0-9_-]`).ReplaceAllString(s, "")
	return s
}


// ── K8s YAML 生成 ──

func (d *Devtools) GenerateK8sYAML(resourceType, name, image string, replicas, port int) string {
	switch resourceType {
	case "deployment":
		return fmt.Sprintf(`apiVersion: apps/v1
kind: Deployment
metadata:
  name: %s
  labels:
    app: %s
spec:
  replicas: %d
  selector:
    matchLabels:
      app: %s
  template:
    metadata:
      labels:
        app: %s
    spec:
      containers:
      - name: %s
        image: %s
        ports:
        - containerPort: %d
        resources:
          requests:
            memory: "128Mi"
            cpu: "100m"
          limits:
            memory: "256Mi"
            cpu: "500m"`, name, name, replicas, name, name, name, image, port)
	case "service":
		return fmt.Sprintf(`apiVersion: v1
kind: Service
metadata:
  name: %s
  labels:
    app: %s
spec:
  selector:
    app: %s
  ports:
  - port: 80
    targetPort: %d
  type: ClusterIP`, name, name, name, port)
	case "configmap":
		return fmt.Sprintf(`apiVersion: v1
kind: ConfigMap
metadata:
  name: %s
data:
  APP_ENV: "production"
  APP_DEBUG: "false"
  # 在此添加配置项`, name)
	case "secret":
		return fmt.Sprintf(`apiVersion: v1
kind: Secret
metadata:
  name: %s
type: Opaque
data:
  # 值需 base64 编码，示例:
  # username: dXNlcm5hbWU=
  # password: cGFzc3dvcmQ=`, name)
	case "ingress":
		return fmt.Sprintf(`apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: %s
  annotations:
    nginx.ingress.kubernetes.io/rewrite-target: /
spec:
  rules:
  - host: %s.example.com
    http:
      paths:
      - path: /
        pathType: Prefix
        backend:
          service:
            name: %s
            port:
              number: %d`, name, name, name, port)
	default:
		return "错误: 不支持的资源类型"
	}
}
