package site

import (
	"context"
	"errors"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// robots is what a site's robots.txt says to us.
type robots struct {
	rules  []robotRule
	delay  time.Duration
	unread string // why the file could not be read: then nothing is allowed
}

type robotRule struct {
	allow bool
	size  int
	re    *regexp.Regexp
}

// allowed says whether robots.txt lets us read u, and why not. The file is read once a host.
func (r *run) allowed(ctx context.Context, u *url.URL) (bool, string) {
	if !r.o.Robots {
		return true, ""
	}
	key := hostKey(u)
	rb := r.robots[key]
	if rb == nil {
		at, _ := url.Parse(key + "/robots.txt")
		res, err := r.get(ctx, at, 1<<20, r.o.Delay/5)
		var he *httpError
		switch {
		case err == nil:
			rb = parseRobots(string(res.body), r.o.Agent)
		case errors.As(err, &he) && he.code < 500 && he.code != 429:
			rb = &robots{} // no such file: everything is allowed
		default:
			rb = &robots{unread: err.Error()}
		}
		r.robots[key] = rb
	}
	if rb.unread != "" {
		return false, byRobots + " could not be read: " + rb.unread
	}
	p := u.EscapedPath()
	if p == "" {
		p = "/"
	}
	if u.RawQuery != "" {
		p += "?" + u.RawQuery
	}
	ok, size := true, -1
	for _, rule := range rb.rules { // the longest rule that fits wins, and allow wins a tie
		if rule.re.MatchString(p) && (rule.size > size || rule.size == size && rule.allow) {
			ok, size = rule.allow, rule.size
		}
	}
	if !ok {
		return false, byRobots + staysOut
	}
	return true, ""
}

// parseRobots keeps the rules of the group that names us, else those of the group for everyone.
func parseRobots(text, agent string) *robots {
	name, _, _ := strings.Cut(strings.ToLower(agent), "/")
	mine, all := &robots{}, &robots{}
	named := false
	var to []*robots
	inAgents := false
	for _, line := range strings.Split(text, "\n") {
		line, _, _ = strings.Cut(line, "#")
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		k, v = strings.ToLower(strings.TrimSpace(k)), strings.TrimSpace(v)
		if k == "user-agent" {
			if !inAgents {
				to = nil
			}
			inAgents = true
			switch strings.ToLower(v) {
			case name:
				named = true
				to = append(to, mine)
			case "*":
				to = append(to, all)
			}
			continue
		}
		switch k {
		case "allow", "disallow":
			inAgents = false
			if v == "" {
				continue
			}
			re := regexp.QuoteMeta(strings.TrimSuffix(v, "$"))
			re = "^" + strings.ReplaceAll(re, `\*`, ".*")
			if strings.HasSuffix(v, "$") {
				re += "$"
			}
			c, err := regexp.Compile(re)
			if err != nil {
				continue
			}
			for _, g := range to {
				g.rules = append(g.rules, robotRule{k == "allow", len(v), c})
			}
		case "crawl-delay":
			inAgents = false
			if s, err := strconv.ParseFloat(v, 64); err == nil && s > 0 {
				for _, g := range to {
					g.delay = time.Duration(min(s, 60) * float64(time.Second))
				}
			}
		}
	}
	if named {
		return mine
	}
	return all
}
