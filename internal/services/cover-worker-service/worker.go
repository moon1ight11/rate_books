package coverworkerservice

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"rate_books/internal/models"
	"rate_books/internal/repos/covers"
	"rate_books/pkg/logger"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
)

type Worker struct {
	cfg    Config
	covers covers.CoverRepo
	queue  chan Task
	httpc  *http.Client

	reqCounter   atomic.Int64
	dailyCounter atomic.Int64
	dayMu        sync.Mutex
	dayStart     time.Time

	rateTicker *time.Ticker // 1 запрос/сек суммарно

	wg     sync.WaitGroup
	stopCh chan struct{}
	once   sync.Once
}

func New(cfg Config, covers covers.CoverRepo) *Worker {
	if cfg.Workers < 1 {
		cfg.Workers = 3
	}
	if cfg.DailyLimit < 1 {
		cfg.DailyLimit = 100
	}
	if cfg.HTTPTimeout <= 0 {
		cfg.HTTPTimeout = 10 * time.Second
	}
	if cfg.OpenLibraryBase == "" {
		cfg.OpenLibraryBase = "https://openlibrary.org"
	}
	if cfg.UploadDir == "" {
		cfg.UploadDir = "/app/uploads/covers"
	}

	w := &Worker{
		cfg:        cfg,
		covers:     covers,
		queue:      make(chan Task, 100),
		httpc:      &http.Client{Timeout: cfg.HTTPTimeout},
		rateTicker: time.NewTicker(time.Second),
		stopCh:     make(chan struct{}),
		dayStart:   time.Now().UTC().Truncate(24 * time.Hour),
	}
	for i := 0; i < cfg.Workers; i++ {
		w.wg.Add(1)
		go w.run()
	}
	go w.resetDailyLoop()
	return w
}

// EnqueueBook — реализует services.CoverQueue.
func (w *Worker) EnqueueBook(bookID uuid.UUID, title, authorLast string) {
	w.Enqueue(Task{BookID: bookID, Title: title, AuthorLast: authorLast})
}

func (w *Worker) Enqueue(t Task) {
	select {
	case w.queue <- t:
	default:
		logger.With("component", "coverworker").Warn("queue full, dropping task",
			"book_id", t.BookID.String())
	}
}

func (w *Worker) Stop(ctx context.Context) {
	w.once.Do(func() {
		close(w.stopCh)
		close(w.queue)
	})
	done := make(chan struct{})
	go func() { w.wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-ctx.Done():
	}
	w.rateTicker.Stop()
}

func (w *Worker) run() {
	defer w.wg.Done()
	for t := range w.queue {
		w.process(t)
	}
}

func (w *Worker) process(t Task) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// если обложка уже есть — пропускаем
	if c, err := w.covers.Get(ctx, t.BookID); err == nil && c.Source != "placeholder" {
		return
	}
	if w.dailyCounter.Load() >= w.cfg.DailyLimit {
		logger.With("component", "coverworker").Warn("daily limit reached", "book_id", t.BookID.String())
		w.setPlaceholder(ctx, t.BookID)
		return
	}

	start := time.Now()
	candidates := w.findCovers(ctx, t)
	if len(candidates) == 0 {
		logger.With("component", "coverworker").Warn("cover not found",
			"book_id", t.BookID.String())
		w.scheduleRetry(t)
		return
	}

	if err := os.MkdirAll(w.cfg.UploadDir, 0o755); err != nil {
		logger.With("component", "coverworker").Error("create upload dir failed",
			"book_id", t.BookID.String(), "err", err.Error())
		w.scheduleRetry(t)
		return
	}

	var saved []models.CoverCandidate
	for _, cand := range candidates {
		raw, err := w.download(ctx, cand.URL)
		if err != nil {
			logger.With("component", "coverworker").Warn("download failed",
				"book_id", t.BookID.String(), "err", err.Error())
			continue
		}
		jpegBytes, err := resizeToJPEG(raw)
		if err != nil {
			logger.With("component", "coverworker").Warn("resize failed",
				"book_id", t.BookID.String(), "err", err.Error())
			continue
		}
		fname := fmt.Sprintf("%s-c%d.jpg", t.BookID.String(), len(saved))
		if err := os.WriteFile(filepath.Join(w.cfg.UploadDir, fname), jpegBytes, 0o644); err != nil {
			logger.With("component", "coverworker").Error("write file failed",
				"book_id", t.BookID.String(), "err", err.Error())
			continue
		}
		saved = append(saved, models.CoverCandidate{
			BookID:   t.BookID,
			Idx:      len(saved),
			FilePath: "/uploads/covers/" + fname,
			Source:   cand.Source,
		})
	}
	if len(saved) == 0 {
		logger.With("component", "coverworker").Warn("no cover candidates saved",
			"book_id", t.BookID.String())
		w.scheduleRetry(t)
		return
	}

	if err := w.covers.ReplaceCandidates(ctx, t.BookID, saved); err != nil {
		logger.With("component", "coverworker").Error("save candidates failed",
			"book_id", t.BookID.String(), "err", err.Error())
		w.scheduleRetry(t)
		return
	}

	if err := w.covers.Upsert(ctx, &models.Cover{
		BookID:   t.BookID,
		FilePath: saved[0].FilePath,
		Source:   saved[0].Source,
	}); err != nil {
		logger.With("component", "coverworker").Error("upsert cover failed",
			"book_id", t.BookID.String(), "err", err.Error())
		w.scheduleRetry(t)
		return
	}

	logger.With("component", "coverworker").Info("cover saved",
		"book_id", t.BookID.String(), "source", saved[0].Source,
		"candidates", len(saved),
		"duration_ms", time.Since(start).Milliseconds())
}

// scheduleRetry — 3 попытки с задержкой 30 сек, потом плейсхолдер.
func (w *Worker) scheduleRetry(t Task) {
	if t.Attempt+1 >= 3 {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		w.setPlaceholder(ctx, t.BookID)
		return
	}
	t.Attempt++
	time.AfterFunc(30*time.Second, func() { w.Enqueue(t) })
}

func (w *Worker) setPlaceholder(ctx context.Context, bookID uuid.UUID) {
	_ = w.covers.Upsert(ctx, &models.Cover{
		BookID:   bookID,
		FilePath: "/static/placeholder.jpg",
		Source:   "placeholder",
	})
}

// ---- поиск ----

const maxCoverCandidates = 4

type coverCandidate struct {
	URL    string
	Source string
}

func (w *Worker) findCovers(ctx context.Context, t Task) []coverCandidate {
	var out []coverCandidate
	seen := make(map[string]bool)
	add := func(u string) {
		if u == "" || seen[u] || len(out) >= maxCoverCandidates {
			return
		}
		seen[u] = true
		out = append(out, coverCandidate{URL: u, Source: "auto"})
	}
	for _, u := range w.openLibraryCovers(ctx, t) {
		add(u)
	}
	for _, u := range w.googleBooksCovers(ctx, t) {
		add(u)
	}
	return out
}

func (w *Worker) openLibraryCovers(ctx context.Context, t Task) []string {
	w.waitRate()
	q := url.Values{}
	q.Set("title", t.Title)
	q.Set("author", t.AuthorLast)
	q.Set("limit", "5")
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet,
		w.cfg.OpenLibraryBase+"/search.json?"+q.Encode(), nil)
	resp, err := w.httpc.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil
	}

	var body struct {
		Docs []struct {
			CoverI int `json:"cover_i"`
		} `json:"docs"`
	}
	if err := jsonDecode(resp.Body, &body); err != nil {
		return nil
	}
	var out []string
	for _, d := range body.Docs {
		if d.CoverI != 0 {
			out = append(out, fmt.Sprintf("https://covers.openlibrary.org/b/id/%d-L.jpg", d.CoverI))
		}
	}
	return out
}

func (w *Worker) googleBooksCovers(ctx context.Context, t Task) []string {
	w.waitRate()
	q := url.Values{}
	q.Set("q", fmt.Sprintf("intitle:%s+inauthor:%s", t.Title, t.AuthorLast))
	if w.cfg.GoogleBooksKey != "" {
		q.Set("key", w.cfg.GoogleBooksKey)
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet,
		"https://www.googleapis.com/books/v1/volumes?"+q.Encode(), nil)
	resp, err := w.httpc.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil
	}

	var body struct {
		Items []struct {
			VolumeInfo struct {
				ImageLinks struct {
					Thumbnail string `json:"thumbnail"`
				} `json:"imageLinks"`
			} `json:"volumeInfo"`
		} `json:"items"`
	}
	if err := jsonDecode(resp.Body, &body); err != nil {
		return nil
	}
	var out []string
	for _, it := range body.Items {
		if u := it.VolumeInfo.ImageLinks.Thumbnail; u != "" {
			out = append(out, replaceHTTP(u))
		}
	}
	return out
}

func (w *Worker) download(ctx context.Context, u string) ([]byte, error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	resp, err := w.httpc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 5<<20))
}

func (w *Worker) waitRate() {
	select {
	case <-w.rateTicker.C:
	case <-w.stopCh:
	}
	w.reqCounter.Add(1)
	w.dailyCounter.Add(1)
}

func (w *Worker) resetDailyLoop() {
	for {
		select {
		case <-w.stopCh:
			return
		case <-time.After(time.Until(w.nextMidnight())):
			w.dailyCounter.Store(0)
		}
	}
}

func (w *Worker) nextMidnight() time.Time {
	now := time.Now().UTC()
	return time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, time.UTC)
}
