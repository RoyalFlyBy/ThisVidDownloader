// Package thisvid_downloader is everything about ThisVid that its downloader needs.
package thisvid_downloader

import (
	"context"
	"flag"
	"strings"

	downloader "github.com/BRUHItsABunny/go-downloader"
	thisvid "github.com/RoyalFlyBy/go-thisvid"
)

// updateKeys is what "cmd/release keygen" of go-downloader printed.
var updateKeys = []string{"wgjdhmEqP9qfhyaThW660OvGd5IDvru9+H4Ofbp7B6Y="}

// New returns the downloader.
func New(build downloader.Build) downloader.App {
	var (
		cookies string
		pid     bool
	)
	return downloader.App{
		Name:  "thisvid_downloader",
		Build: build,
		Targets: []downloader.Target{
			{Flag: "video", Usage: "URL, path or slug of a video"},
			{Flag: "member", Usage: "member profile URL or numeric id, newest public videos first", Collection: true},
			{Flag: "playlist", Usage: "playlist URL or numeric id", Collection: true},
		},
		// The public key of releases. With it, the program has an update command.
		UpdateKeys: updateKeys,
		Variables:  []string{"uploader"},
		Choices: []downloader.Choice{
			{Name: "quality", Usage: "stream quality", Rule: downloader.Prefer, Values: []string{"uhd", "hd", "sd"}},
		},
		Flags: func(flags *flag.FlagSet) {
			flags.StringVar(&cookies, "cookies", "", `raw Cookie header for private videos, e.g. "PHPSESSID=...; kt_tcookie=1"`)
			flags.BoolVar(&pid, "pid", false, "prepend [id] to file names")
		},
		New: func(_ context.Context, env downloader.Env) (downloader.Source, error) {
			client, err := newClient(env, cookies)
			if err != nil {
				return nil, err
			}
			return &source{client: client, browser: client.Browser, env: env, pid: pid}, nil
		},
	}
}

// newClient builds the client library on the HTTP client of the base, so all requests use
// the user's proxy and the exit IP check sees them.
func newClient(env downloader.Env, cookies string) (*thisvid.Client, error) {
	opts := []thisvid.ClientOption{thisvid.WithLogger(env.Logger)}
	if strings.TrimSpace(cookies) != "" {
		client, err := thisvid.NewThisVidClientWithCookies(env.HTTP, "", cookies, opts...)
		if err != nil {
			return nil, err
		}
		return client, nil
	}
	return thisvid.NewThisVidClient(env.HTTP, "", opts...), nil
}
