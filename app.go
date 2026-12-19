package main

import (
	"context"
	"encoding/json"
	"github.com/haraknic/GlittleFiddle/internal/textops"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type App struct {
	ctx     context.Context
	Version string
}

var appVersion = "0.1.0"

func NewApp() *App                         { return &App{Version: appVersion} }
func (a *App) startup(ctx context.Context) { a.ctx = ctx }
func (a *App) Transform(input, op, value string) (string, error) {
	return textops.Apply(input, op, value)
}
func (a *App) RunPipeline(input string, steps []textops.Step) (string, []textops.Stat, error) {
	return textops.RunPipeline(input, steps)
}

type release struct {
	Tag        string `json:"tag_name"`
	Draft      bool   `json:"draft"`
	Prerelease bool   `json:"prerelease"`
	URL        string `json:"html_url"`
}

func (a *App) CheckForUpdate() map[string]string {
	out := map[string]string{"current": a.Version, "available": "false"}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", "https://api.github.com/repos/haraknic/GlittleFiddle/releases/latest", nil)
	req.Header.Set("Accept", "application/vnd.github+json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return out
	}
	defer res.Body.Close()
	var r release
	if res.StatusCode == 200 && json.NewDecoder(res.Body).Decode(&r) == nil && !r.Draft && !r.Prerelease {
		out["latest"] = r.Tag
		out["url"] = r.URL
		if compareVersion(r.Tag, a.Version) > 0 {
			out["available"] = "true"
		}
	}
	return out
}

func compareVersion(a, b string) int {
	clean := func(s string) string {
		s = strings.TrimPrefix(s, "v")
		if i := strings.IndexByte(s, '-'); i >= 0 {
			s = s[:i]
		}
		return s
	}
	aa, bb := strings.Split(clean(a), "."), strings.Split(clean(b), ".")
	for i := 0; i < 3; i++ {
		var x, y int
		if i < len(aa) {
			x, _ = strconv.Atoi(aa[i])
		}
		if i < len(bb) {
			y, _ = strconv.Atoi(bb[i])
		}
		if x > y {
			return 1
		}
		if x < y {
			return -1
		}
	}
	return 0
}
