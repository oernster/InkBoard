// Package stalled runs the real adapters against a server that takes each
// request and never finishes answering (NFR-NET-002). The server is a pipe in
// memory and the clock is synctest's, so the 20 seconds are measured to the
// instant without being waited for.
package stalled

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"inkboard/internal/application"
	"inkboard/internal/domain"
	"inkboard/internal/infrastructure/metoffice"
	"inkboard/internal/infrastructure/nws"
	"inkboard/internal/infrastructure/openmeteo"
	"inkboard/internal/infrastructure/web"

	"remarkablepro-common/domain/news"
	"remarkablepro-common/infrastructure/article"
	"remarkablepro-common/infrastructure/feeds"
	"remarkablepro-common/infrastructure/picture"
)

const (
	// limit is NFR-NET-002's figure, stated here so that a change to the
	// application's own is caught.
	limit   = 20 * time.Second
	address = "http://stalled.example/"
	// partAnswer is an answer whose promised body never comes.
	partAnswer = "HTTP/1.1 200 OK\r\nContent-Length: 1000\r\n\r\n"
)

// answers are the ways the server stalls: before a word, then mid-answer.
var answers = map[string]string{"silent": "", "half answered": partAnswer}

// stall points client at a server that reads each request, sends answer and
// then nothing more until the client hangs up.
func stall(client *http.Client, answer string) *http.Client {
	client.Transport = &http.Transport{
		DialContext: func(context.Context, string, string) (net.Conn, error) {
			near, far := net.Pipe()
			go func() {
				defer far.Close()
				r := bufio.NewReader(far)
				if _, err := http.ReadRequest(r); err != nil {
					return
				}
				if _, err := io.WriteString(far, answer); err != nil {
					return
				}
				_, _ = io.Copy(io.Discard, r)
			}()
			return near, nil
		},
	}
	return client
}

func settings() domain.Settings {
	return domain.Settings{Zone: time.UTC, WarningRegion: "se", Feed: news.Feed{Name: "Sample News", URL: address}}
}

// TestEveryRequestGivesUpAfterTheLimit asks each adapter by itself, with no
// limit but the shared client's: a story's page and pictures have no other.
func TestEveryRequestGivesUpAfterTheLimit(t *testing.T) {
	t.Parallel()
	for name, ask := range map[string]func(context.Context, *http.Client) error{
		"weather": func(ctx context.Context, c *http.Client) error {
			_, err := openmeteo.New(c, address, address).Weather(ctx, settings())
			return err
		},
		"air": func(ctx context.Context, c *http.Client) error {
			_, err := openmeteo.New(c, address, address).Air(ctx, settings())
			return err
		},
		"Met Office warnings": func(ctx context.Context, c *http.Client) error {
			_, err := metoffice.New(c, address).Warnings(ctx, settings())
			return err
		},
		"US warnings": func(ctx context.Context, c *http.Client) error {
			_, err := nws.New(c, address, "Sample App").Warnings(ctx, settings())
			return err
		},
		"news": func(ctx context.Context, c *http.Client) error {
			_, err := feeds.NewNews(c).Headlines(ctx, address)
			return err
		},
		"story": func(ctx context.Context, c *http.Client) error {
			_, err := article.New(c).Article(ctx, address)
			return err
		},
		"picture": func(ctx context.Context, c *http.Client) error {
			_, err := picture.New(c).Picture(ctx, address)
			return err
		},
	} {
		for how, answer := range answers {
			t.Run(name+", "+how, func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					start := time.Now()
					err := ask(t.Context(), stall(web.Client(), answer))
					if took := time.Since(start); took != limit || err == nil {
						t.Errorf("gave up after %v with %v; want an error after %v", took, err, limit)
					}
				})
			})
		}
	}
}

type noStore struct{}

func (noStore) Load() (domain.Snapshot, error) { return domain.Snapshot{}, nil }
func (noStore) Save(domain.Snapshot) error     { return nil }

type clock struct{}

func (clock) Now() time.Time { return time.Now() }

type lines struct {
	mu   sync.Mutex
	said []string
}

func (l *lines) Printf(format string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.said = append(l.said, fmt.Sprintf(format, args...))
}

// TestARefreshEndsAtTheLimitWithEverySourceStalled refreshes with a client
// that has no limit of its own, so the refresh's own is what ends it: all the
// sources at once, not one after another, the last readings kept.
func TestARefreshEndsAtTheLimitWithEverySourceStalled(t *testing.T) {
	t.Parallel()
	for how, answer := range answers {
		t.Run(how, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				client := stall(&http.Client{}, answer)
				weather := openmeteo.New(client, address, address)
				log := &lines{}
				start := time.Now()
				prev := domain.Snapshot{Air: domain.Fresh(domain.AirQuality{EAQI: 12}, start)}
				got := application.NewRefresher(application.Sources{
					Weather: weather, Air: weather,
					Warnings: metoffice.New(client, address), News: feeds.NewNews(client),
				}, noStore{}, clock{}, log).Refresh(t.Context(), settings(), prev)
				if took := time.Since(start); took != limit {
					t.Errorf("the refresh took %v, want %v", took, limit)
				}
				if got.Air != prev.Air || got.Weather.HasData {
					t.Errorf("the last readings were not kept: %+v", got)
				}
				const sources = 4
				if len(log.said) != sources {
					t.Errorf("log %q, want a line for each of %d sources", log.said, sources)
				}
			})
		})
	}
}
