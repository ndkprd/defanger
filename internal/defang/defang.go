package defang

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

var ipv4Pattern = regexp.MustCompile(`^\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}$`)

// Result holds a single defanged IOC.
type Result struct {
	Input    string `json:"input"`
	Defanged string `json:"defanged"`
	Type     string `json:"type"`
}

// Defang detects the type of input and returns its defanged form.
// Per IETF draft-grimminck-safe-ioc-sharing: dots become [.], schemes
// become hxxp/hxxps, :// is left unchanged, path dots are preserved.
func Defang(input string) (Result, error) {
	t := detect(input)

	var (
		d   string
		err error
	)

	if t == "ip" {
		d = strings.ReplaceAll(input, ".", "[.]")
	} else {
		d, err = defangURL(input)
	}

	if err != nil {
		return Result{}, fmt.Errorf("defang %q: %w", input, err)
	}

	return Result{Input: input, Defanged: d, Type: t}, nil
}

func detect(input string) string {
	if ipv4Pattern.MatchString(input) {
		return "ip"
	}
	return "url"
}

func defangURL(input string) (string, error) {
	if !strings.Contains(input, "://") {
		return defangBare(input), nil
	}

	u, err := url.Parse(input)
	if err != nil {
		return "", err
	}

	u.Scheme = defangScheme(u.Scheme)
	u.Host = strings.ReplaceAll(u.Host, ".", "[.]")
	return u.String(), nil
}

// defangBare handles inputs with no scheme (e.g. "example.com/path").
// Replaces dots in hostname only; path dots are preserved.
func defangBare(input string) string {
	u, err := url.Parse("http://" + input)
	if err != nil {
		return strings.ReplaceAll(input, ".", "[.]")
	}

	host := strings.ReplaceAll(u.Host, ".", "[.]")
	result := host + u.Path
	if u.RawQuery != "" {
		result += "?" + u.RawQuery
	}
	if u.Fragment != "" {
		result += "#" + u.Fragment
	}
	return result
}

func defangScheme(scheme string) string {
	switch scheme {
	case "http":
		return "hxxp"
	case "https":
		return "hxxps"
	default:
		return scheme
	}
}
