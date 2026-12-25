package datasource

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	cfg "github.com/jsdrews/tui-builder/internal/config"
)

// Probed is one request made the way an http source makes it, for
// `tui-builder add http` to sample.
type Probed struct {
	Status int
	Header http.Header
	// URL answered, after any redirects.
	URL string
	// Body is the response, up to max_body. A short event stream that
	// ended is its last JSON event, as a source reads it.
	Body []byte
	// Stream is set when the response was still open after streamFor:
	// Lines are the lines (or events' data) read by then.
	Stream bool
	Lines  []string
}

// Probe sends d's request once, with the source's headers, auth, body
// and client. A response that's an event stream or NDJSON, or any with
// follow set, is read for at most streamFor, or maxLines lines; one
// still open then is a stream. A streamFor of zero reads to the end,
// up to the source's timeout.
func Probe(ctx context.Context, d *cfg.Source, streamFor time.Duration, maxLines int) (Probed, error) {
	src, err := newHTTP(d)
	if err != nil {
		return Probed{}, err
	}
	s := src.(*httpSource)
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()
	resp, err := s.doWith(ctx, s.requestURL(), s.body, nil)
	if err != nil {
		return Probed{}, s.auth.redactErr(err)
	}
	defer resp.Body.Close()
	out := Probed{Status: resp.StatusCode, Header: resp.Header, URL: resp.Request.URL.String()}
	ct := resp.Header.Get("Content-Type")
	sse := isEventStream(ct)
	if !d.Follow && !sse && !isNDJSON(ct) {
		raw, err := io.ReadAll(io.LimitReader(resp.Body, s.maxBody+1))
		if err != nil {
			return out, s.auth.redactErr(fmt.Errorf("read body: %w", err))
		}
		if int64(len(raw)) > s.maxBody {
			return out, fmt.Errorf("response larger than %s (max_body)", sizeText(s.maxBody))
		}
		out.Body = raw
		return out, nil
	}
	// Read lines until the response ends, or streamFor passes.
	lines := make(chan string)
	done := make(chan error, 1)
	go func() {
		sc := bufio.NewScanner(resp.Body)
		sc.Buffer(make([]byte, 64*1024), int(s.maxBody))
		var ev sseEvent
		for sc.Scan() {
			line := strings.TrimSuffix(sc.Text(), "\r")
			if sse {
				var ok bool
				if line, ok = ev.add(line); !ok {
					continue
				}
			}
			select {
			case lines <- line:
			case <-ctx.Done():
				return
			}
		}
		if sse {
			if line, ok := ev.flush(); ok {
				select {
				case lines <- line:
				case <-ctx.Done():
					return
				}
			}
		}
		done <- sc.Err()
	}()
	var expired <-chan time.Time
	if streamFor > 0 {
		timer := time.NewTimer(streamFor)
		defer timer.Stop()
		expired = timer.C
	}
	for {
		select {
		case l := <-lines:
			out.Lines = append(out.Lines, l)
			if streamFor > 0 && maxLines > 0 && len(out.Lines) >= maxLines && (d.Follow || !sse) {
				out.Stream = true
				return out, nil
			}
		case err := <-done:
			if err != nil && !errors.Is(err, context.Canceled) {
				return out, fmt.Errorf("read body: %w", err)
			}
			out.Body = []byte(strings.Join(out.Lines, "\n"))
			if sse {
				out.Body = lastEvent([]byte(eventsText(out.Lines)))
			}
			if d.Follow {
				// Asked to stream, and it ended: still a stream's sample.
				out.Stream = true
			}
			return out, nil
		case <-ctx.Done():
			return out, fmt.Errorf("the response didn't end within the timeout (%s): pass --follow if it streams", s.timeout)
		case <-expired:
			out.Stream = len(out.Lines) > 0 || d.Follow
			if !out.Stream {
				return out, fmt.Errorf("nothing arrived within %s", streamFor)
			}
			return out, nil
		}
	}
}

// eventsText writes events' data back as an event stream, for lastEvent.
func eventsText(events []string) string {
	var b strings.Builder
	for _, e := range events {
		for _, l := range strings.Split(e, "\n") {
			b.WriteString("data: " + l + "\n")
		}
		b.WriteString("\n")
	}
	return b.String()
}

// isNDJSON reports a Content-Type for one JSON value per line.
func isNDJSON(contentType string) bool {
	media, _, _ := strings.Cut(contentType, ";")
	switch strings.ToLower(strings.TrimSpace(media)) {
	case "application/x-ndjson", "application/ndjson", "application/jsonl", "application/x-jsonlines", "application/json-seq":
		return true
	}
	return false
}
