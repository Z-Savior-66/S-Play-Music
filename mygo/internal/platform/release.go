package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Repo is where the app is made and released.
const Repo = "Z-Savior-66/S-Play-Music"

// LatestRelease asks GitHub for the latest release: its version without the
// v, and its page; found is false where there is none yet.
func LatestRelease(ctx context.Context, appVersion string) (version, page string, found bool, err error) {
	return latestReleaseFrom(ctx, "https://api.github.com", "https://github.com", appVersion)
}

func latestReleaseFrom(ctx context.Context, apiBase, webBase, appVersion string) (version, page string, found bool, err error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimSuffix(apiBase, "/")+"/repos/"+Repo+"/releases/latest", nil)
	if err != nil {
		return "", "", false, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "S-Play-Music/"+appVersion)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", "", false, err
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotFound {
		return "", "", false, nil
	}
	if res.StatusCode == http.StatusForbidden || res.StatusCode == http.StatusTooManyRequests {
		// 匿名 GitHub API 触发限流时，改用网页 /releases/latest 重定向提取最新版本号。
		return latestReleaseWeb(ctx, webBase, appVersion)
	}
	if res.StatusCode != http.StatusOK {
		return "", "", false, fmt.Errorf("HTTP %d", res.StatusCode)
	}
	var body struct {
		Tag  string `json:"tag_name"`
		Page string `json:"html_url"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(nil, res.Body, 1<<20)).Decode(&body); err != nil {
		return "", "", false, err
	}
	if body.Tag == "" {
		return "", "", false, nil
	}
	if body.Page == "" {
		body.Page = strings.TrimSuffix(webBase, "/") + "/" + Repo + "/releases"
	}
	return strings.TrimPrefix(body.Tag, "v"), body.Page, true, nil
}

func latestReleaseWeb(ctx context.Context, webBase, appVersion string) (version, page string, found bool, err error) {
	base := strings.TrimSuffix(webBase, "/")
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, base+"/"+Repo+"/releases/latest", nil)
	if err != nil {
		return "", "", false, err
	}
	req.Header.Set("User-Agent", "S-Play-Music/"+appVersion)
	c := *http.DefaultClient
	c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	res, err := c.Do(req)
	if err != nil {
		return "", "", false, err
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotFound || res.StatusCode == http.StatusOK {
		return "", "", false, nil
	}
	if res.StatusCode >= 300 && res.StatusCode < 400 {
		loc := res.Header.Get("Location")
		if _, after, ok := strings.Cut(loc, "/releases/tag/"); ok {
			tag := strings.SplitN(strings.SplitN(after, "?", 2)[0], "#", 2)[0]
			if decoded, err := url.PathUnescape(tag); err == nil {
				tag = decoded
			}
			if tag == "" {
				return "", "", false, nil
			}
			if strings.HasPrefix(loc, "/") {
				loc = base + loc
			}
			return strings.TrimPrefix(tag, "v"), loc, true, nil
		}
		return "", "", false, nil
	}
	return "", "", false, fmt.Errorf("HTTP %d", res.StatusCode)
}
