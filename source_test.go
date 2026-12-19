package thisvid_downloader

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
	"time"

	downloader "github.com/BRUHItsABunny/go-downloader"
	"github.com/RoyalFlyBy/go-thisvid/api"
)

// fakeLibrary has two pages of videos and resolves every stream to the test server.
type fakeLibrary struct {
	base   string
	videos map[string]*api.Video
}

func (f fakeLibrary) GetVideo(_ context.Context, slug string) (*api.Video, error) {
	if video := f.videos[slug]; video != nil {
		return video, nil
	}
	return nil, errors.New("this video is private")
}

func (f fakeLibrary) GetDirectURL(_ context.Context, streamURL string, _ ...string) (*api.DirectURL, error) {
	if streamURL == "" {
		return nil, errors.New("no stream URL")
	}
	ext := path.Ext(strings.SplitN(streamURL, "?", 2)[0])
	return &api.DirectURL{
		URL:         f.base + "/media" + ext,
		Referer:     "https://thisvid.com/",
		Size:        5,
		ContentType: "video/mp4",
	}, nil
}

func (f fakeLibrary) MemberVideos(_ context.Context, _ string, page int) (*api.VideoList, error) {
	if page == 1 {
		return &api.VideoList{
			Items:    []*api.VideoListItem{{Slug: "one", Title: "One"}, {Slug: "gone", Title: "Gone"}},
			Page:     1,
			NextPage: 2,
		}, nil
	}
	return &api.VideoList{Items: []*api.VideoListItem{{Slug: "two", Title: "Two"}}, Page: page}, nil
}

func (f fakeLibrary) PlaylistVideos(_ context.Context, _ string, page int) (*api.VideoList, error) {
	return &api.VideoList{Items: []*api.VideoListItem{{Slug: "two", Title: "Two"}}, Page: page}, nil
}

// run runs the whole downloader against a fake library, and returns the files it made.
func run(t *testing.T, library fakeLibrary, args ...string) (code int, output, files string) {
	t.Helper()
	app := New(downloader.Build{})
	app.New = func(_ context.Context, env downloader.Env) (downloader.Source, error) {
		return &source{client: library, env: env}, nil
	}
	folder := t.TempDir()
	var out, stderr bytes.Buffer
	args = append(args, "--progress=json", "--output="+folder)
	code = app.Run(context.Background(), args, downloader.Streams{Out: &out, Err: &stderr}, nil)
	entries, err := os.ReadDir(folder)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, filepath.Base(entry.Name()))
	}
	return code, out.String() + stderr.String(), strings.Join(names, ", ")
}

func newMediaServer(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeContent(w, r, path.Base(r.URL.Path), time.Time{}, bytes.NewReader([]byte("media")))
	}))
	t.Cleanup(server.Close)
	return server
}

func testLibrary(server *httptest.Server) fakeLibrary {
	video := func(id string) *api.Video {
		return &api.Video{
			ID:       42,
			Slug:     id,
			Title:    "A/B: " + id,
			Uploader: &api.User{Name: "Me"},
			Streams: []*api.VideoStream{
				{Label: "240p", URL: server.URL + "/sd/" + id + ".mp4", Extension: ".mp4"},
				{Label: "HQ", URL: server.URL + "/hd/" + id + ".mp4", HD: true, Extension: ".mp4"},
				{Label: "4K", URL: server.URL + "/uhd/" + id + ".mp4", UHD: true, Extension: ".mp4"},
			},
		}
	}
	return fakeLibrary{base: server.URL, videos: map[string]*api.Video{"one": video("one"), "two": video("two")}}
}

func TestDownloads(t *testing.T) {
	server := newMediaServer(t)
	library := testLibrary(server)

	code, output, files := run(t, library, "--video=https://thisvid.com/videos/one/?x=1", "--quality=sd", "--namefmt={uploader} {id} {quality}")
	if code != downloader.ExitOK || files != "Me one sd.mp4" {
		t.Errorf("code %d, files %q\n%s", code, files, output)
	}
	code, output, files = run(t, library, "--video=one")
	if code != downloader.ExitOK || files != "Me - AB one.mp4" {
		t.Errorf("code %d, files %q\n%s", code, files, output)
	}
}

func TestCollections(t *testing.T) {
	server := newMediaServer(t)
	library := testLibrary(server)

	// One video that can't be had doesn't keep the others from being downloaded.
	code, output, files := run(t, library, "--member=me", "--amount=10")
	if code != downloader.ExitFailed || files != "Me - AB one.mp4, Me - AB two.mp4" || !strings.Contains(output, "this video is private") {
		t.Errorf("member: code %d, files %q\n%s", code, files, output)
	}
	code, output, files = run(t, library, "--playlist=123456", "--amount=10")
	if code != downloader.ExitOK || files != "Me - AB two.mp4" {
		t.Errorf("playlist: code %d, files %q\n%s", code, files, output)
	}
}

func TestItems(t *testing.T) {
	s := &source{client: fakeLibrary{}}
	video := downloader.Target{Flag: "video"}
	for input, want := range map[string]string{
		"abc":                                 "abc",
		" abc ":                               "abc",
		"https://thisvid.com/videos/abc/?x=1": "abc",
		"/videos/abc/":                        "abc",
		"https://thisvid.com/playlist/123456/video/abc/": "abc",
	} {
		page, err := s.Items(context.Background(), video, input, "")
		if err != nil || len(page.Items) != 1 || page.Items[0].ID != want {
			t.Errorf("%q: got %+v, %v, want %q", input, page, err, want)
		}
	}
	if _, err := s.Items(context.Background(), video, "", ""); err == nil {
		t.Error("an empty input is an error")
	}
}

func TestVideoFormats(t *testing.T) {
	sd := &api.VideoStream{Label: "240p", URL: "sd", Extension: ".mp4"}
	hd := &api.VideoStream{Label: "HQ", URL: "hd", HD: true, Extension: ".mp4"}
	uhd := &api.VideoStream{Label: "4K", URL: "uhd", UHD: true, Extension: ".mp4"}
	formats := videoFormats([]*api.VideoStream{sd, nil, hd, uhd, {URL: ""}})
	if len(formats) != 3 || formats[0].Data != uhd || formats[1].Data != hd || formats[2].Data != sd {
		t.Fatalf("got %+v, want uhd, hd, sd", formats)
	}
	if formats[0].Values["quality"] != "uhd" || formats[1].Values["quality"] != "hd" || formats[2].Values["quality"] != "sd" {
		t.Errorf("wrong quality tiers: %+v", formats)
	}
}

func TestFileNameAndExtension(t *testing.T) {
	video := &api.Video{ID: 42, Slug: "slug", Title: "Title: here", Uploader: &api.User{Name: "Me"}}
	if got := fileName(video, "fallback", false); got != "Me - Title here" {
		t.Errorf("fileName = %q", got)
	}
	if got := fileName(video, "fallback", true); got != "[42] Me - Title here" {
		t.Errorf("fileName with --pid = %q", got)
	}
	if got := fileName(&api.Video{Slug: "slug"}, "fallback", true); got != "[slug] slug" {
		t.Errorf("fileName without metadata = %q", got)
	}
	if got := extension(&api.VideoStream{}, "video/webm"); got != ".webm" {
		t.Errorf("extension = %q, want .webm", got)
	}
	if got := extension(&api.VideoStream{Extension: "mp4"}, "video/webm"); got != ".mp4" {
		t.Errorf("stream extension = %q, want .mp4", got)
	}
}
