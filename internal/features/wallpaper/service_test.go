package wallpaper

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"flowlog-desktop/internal/shared/utils"
)

// TestImageCopyrightAndLink 覆盖按语言取中英署名与版权链接。
func TestImageCopyrightAndLink(t *testing.T) {
	image := Image{
		CopyrightZh: "中文署名",
		LinkZh:      "https://example.com/zh",
		CopyrightEn: "English credit",
		LinkEn:      "https://example.com/en",
	}

	cases := []struct {
		name       string
		language   string
		wantCredit string
		wantLink   string
	}{
		{name: "英文", language: "en", wantCredit: "English credit", wantLink: "https://example.com/en"},
		{name: "英文变体", language: "en-US", wantCredit: "English credit", wantLink: "https://example.com/en"},
		{name: "中文", language: "zh-Hans", wantCredit: "中文署名", wantLink: "https://example.com/zh"},
		{name: "空语言按中文", language: "", wantCredit: "中文署名", wantLink: "https://example.com/zh"},
		{name: "其他语言按中文", language: "fr", wantCredit: "中文署名", wantLink: "https://example.com/zh"},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := image.Copyright(testCase.language); got != testCase.wantCredit {
				t.Fatalf("Copyright(%q) = %q，想要 %q", testCase.language, got, testCase.wantCredit)
			}
			if got := image.Link(testCase.language); got != testCase.wantLink {
				t.Fatalf("Link(%q) = %q，想要 %q", testCase.language, got, testCase.wantLink)
			}
		})
	}
}

// TestParseMeta 覆盖必应接口 JSON 的解析：日期优先级、字段去空白、空地址与坏 JSON 报错。
func TestParseMeta(t *testing.T) {
	cases := []struct {
		name          string
		payload       string
		wantDate      string
		wantURL       string
		wantCopyright string
		wantLink      string
		wantErr       bool
	}{
		{
			name: "完整响应优先用 end_date",
			payload: `{"start_date":"20261210","end_date":"20261211",
				"url":"https://image.example/zh.jpg",
				"copyright":"  Bing 署名  ","copyright_link":" https://example.com/c "}`,
			wantDate:      "2026-12-11",
			wantURL:       "https://image.example/zh.jpg",
			wantCopyright: "Bing 署名",
			wantLink:      "https://example.com/c",
		},
		{
			name:          "缺 end_date 回落到 start_date",
			payload:       `{"start_date":"20261210","url":"https://image.example/zh.jpg","copyright":"署名"}`,
			wantDate:      "2026-12-10",
			wantURL:       "https://image.example/zh.jpg",
			wantCopyright: "署名",
		},
		{
			name:     "end_date 格式错误回落到 start_date",
			payload:  `{"start_date":"20261210","end_date":"2026-12-11","url":"https://image.example/zh.jpg"}`,
			wantDate: "2026-12-10",
			wantURL:  "https://image.example/zh.jpg",
		},
		{
			name:          "两个日期都缺时返回空日期",
			payload:       `{"url":"https://image.example/zh.jpg","copyright":"署名"}`,
			wantDate:      "",
			wantURL:       "https://image.example/zh.jpg",
			wantCopyright: "署名",
		},
		{
			name:    "图片地址为空报错",
			payload: `{"start_date":"20261211","url":"","copyright":"署名"}`,
			wantErr: true,
		},
		{
			name:    "坏 JSON 报错",
			payload: `{`,
			wantErr: true,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			date, url, copyright, link, err := parseMeta([]byte(testCase.payload))
			if testCase.wantErr {
				if err == nil {
					t.Fatalf("parseMeta(%q) 没有报错", testCase.payload)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseMeta(%q) 报错: %v", testCase.payload, err)
			}
			if date != testCase.wantDate || url != testCase.wantURL ||
				copyright != testCase.wantCopyright || link != testCase.wantLink {
				t.Fatalf("parseMeta(%q) = (%q, %q, %q, %q)，想要 (%q, %q, %q, %q)",
					testCase.payload, date, url, copyright, link,
					testCase.wantDate, testCase.wantURL, testCase.wantCopyright, testCase.wantLink)
			}
		})
	}
}

// TestNewFetcherTimeout 确认抓取器使用 20 秒超时，避免网络卡住后台任务。
func TestNewFetcherTimeout(t *testing.T) {
	fetcher := NewFetcher()
	if fetcher.Client == nil {
		t.Fatal("NewFetcher().Client 为 nil")
	}
	if fetcher.Client.Timeout != requestTimeout {
		t.Fatalf("NewFetcher().Client.Timeout = %v，想要 %v", fetcher.Client.Timeout, requestTimeout)
	}
}

// TestCacheRoundTrip 覆盖图片与元数据的写入、读取、覆盖与错误分支。
func TestCacheRoundTrip(t *testing.T) {
	cache := newTestCache(t)

	image := Image{
		Date:        "2026-12-11",
		URL:         "https://image.example/zh.jpg",
		CopyrightZh: "中文署名",
		LinkZh:      "https://example.com/zh",
		CopyrightEn: "English credit",
		LinkEn:      "https://example.com/en",
	}
	jpeg := []byte{0xff, 0xd8, 0xff, 0xe0, 0x00, 0x10}
	if err := cache.Save(image, jpeg); err != nil {
		t.Fatalf("Save 报错: %v", err)
	}

	got, found, err := cache.Image(image.Date)
	if err != nil || !found {
		t.Fatalf("Image(%q) = (found=%t, err=%v)，想要 found=true、无错误", image.Date, found, err)
	}
	if got != image {
		t.Fatalf("Image(%q) = %+v，想要 %+v", image.Date, got, image)
	}
	if !cache.HasImage(image.Date) {
		t.Fatalf("HasImage(%q) = false，想要 true", image.Date)
	}
	data, found, err := cache.ReadJPEG(image.Date)
	if err != nil || !found {
		t.Fatalf("ReadJPEG(%q) = (found=%t, err=%v)，想要 found=true、无错误", image.Date, found, err)
	}
	if !bytes.Equal(data, jpeg) {
		t.Fatalf("ReadJPEG(%q) = %v，想要 %v", image.Date, data, jpeg)
	}

	// 同一天再存一次应覆盖旧文件，不留临时文件。
	updated := image
	updated.CopyrightZh = "新的中文署名"
	if err := cache.Save(updated, []byte("newer-jpeg")); err != nil {
		t.Fatalf("覆盖 Save 报错: %v", err)
	}
	if got, _, _ := cache.Image(image.Date); got.CopyrightZh != updated.CopyrightZh {
		t.Fatalf("覆盖后 CopyrightZh = %q，想要 %q", got.CopyrightZh, updated.CopyrightZh)
	}
	entries, err := os.ReadDir(cache.Dir())
	if err != nil {
		t.Fatalf("读缓存目录报错: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("缓存目录有 %d 个文件，想要 2 个（jpg + json）", len(entries))
	}
}

// TestCacheMissingAndInvalid 覆盖没有缓存时返回 found=false、日期非法时报错。
func TestCacheMissingAndInvalid(t *testing.T) {
	cache := newTestCache(t)

	if _, found, err := cache.Image("2026-01-02"); err != nil || found {
		t.Fatalf("Image(缺失日期) = (found=%t, err=%v)，想要 found=false、无错误", found, err)
	}
	if _, found, err := cache.ReadJPEG("2026-01-02"); err != nil || found {
		t.Fatalf("ReadJPEG(缺失日期) = (found=%t, err=%v)，想要 found=false、无错误", found, err)
	}
	if cache.HasImage("2026-01-02") {
		t.Fatal("HasImage(缺失日期) = true，想要 false")
	}

	for _, badDate := range []string{"", "2026-1-2", "20261211", "../escape", "2026-02-30"} {
		if _, _, err := cache.Image(badDate); err == nil {
			t.Fatalf("Image(%q) 没有报错", badDate)
		}
		if _, _, err := cache.ReadJPEG(badDate); err == nil {
			t.Fatalf("ReadJPEG(%q) 没有报错", badDate)
		}
		if err := cache.Save(Image{Date: badDate}, []byte("jpeg")); err == nil {
			t.Fatalf("Save(Date=%q) 没有报错", badDate)
		}
	}
	if err := cache.Save(Image{Date: "2026-12-11"}, nil); err == nil {
		t.Fatal("Save(空图片) 没有报错")
	}
}

// TestCacheLatestImage 确认 LatestImage 只取图片与元数据都完整的最近日期。
func TestCacheLatestImage(t *testing.T) {
	cache := newTestCache(t)

	for _, date := range []string{"2026-12-01", "2026-12-05", "2026-12-03"} {
		if err := cache.Save(Image{Date: date, URL: "url-" + date}, []byte("jpeg-"+date)); err != nil {
			t.Fatalf("Save(%q) 报错: %v", date, err)
		}
	}
	// 最新的一天只有 jpg，缺元数据：不能算完整缓存。
	if err := os.WriteFile(cache.jpegPath("2026-12-09"), []byte("orphan"), 0o644); err != nil {
		t.Fatalf("写孤儿图片报错: %v", err)
	}

	latest, found, err := cache.LatestImage()
	if err != nil || !found {
		t.Fatalf("LatestImage() = (found=%t, err=%v)，想要 found=true、无错误", found, err)
	}
	if latest.Date != "2026-12-05" {
		t.Fatalf("LatestImage().Date = %q，想要 %q", latest.Date, "2026-12-05")
	}
}

// TestCachePruneKeepsNewestSevenDays 确认清理后恰好保留最新 7 天，其余 jpg/json 都删掉。
func TestCachePruneKeepsNewestSevenDays(t *testing.T) {
	cache := newTestCache(t)

	dates := make([]string, 0, 10)
	for day := 1; day <= 10; day++ {
		date := fmt.Sprintf("2026-11-%02d", day)
		dates = append(dates, date)
		if err := cache.Save(Image{Date: date, URL: "url-" + date}, []byte("jpeg-"+date)); err != nil {
			t.Fatalf("Save(%q) 报错: %v", date, err)
		}
	}

	if err := cache.Prune(KeepDays); err != nil {
		t.Fatalf("Prune(%d) 报错: %v", KeepDays, err)
	}

	newest := dates[len(dates)-KeepDays:]
	older := dates[:len(dates)-KeepDays]
	for _, date := range older {
		if cache.HasImage(date) {
			t.Fatalf("%s 的图片还在，应该被清理", date)
		}
		if _, found, err := cache.Image(date); err != nil || found {
			t.Fatalf("%s 的元数据 = (found=%t, err=%v)，应该被清理", date, found, err)
		}
	}
	for _, date := range newest {
		if !cache.HasImage(date) {
			t.Fatalf("%s 的图片被误删了", date)
		}
		if _, found, err := cache.Image(date); err != nil || !found {
			t.Fatalf("%s 的元数据 = (found=%t, err=%v)，应该保留", date, found, err)
		}
	}

	entries, err := os.ReadDir(cache.Dir())
	if err != nil {
		t.Fatalf("读缓存目录报错: %v", err)
	}
	if len(entries) != KeepDays*2 {
		t.Fatalf("清理后缓存目录有 %d 个文件，想要 %d 个", len(entries), KeepDays*2)
	}

	latest, found, err := cache.LatestImage()
	if err != nil || !found {
		t.Fatalf("清理后 LatestImage() = (found=%t, err=%v)，想要 found=true", found, err)
	}
	if latest.Date != dates[len(dates)-1] {
		t.Fatalf("清理后 LatestImage().Date = %q，想要 %q", latest.Date, dates[len(dates)-1])
	}
}

// TestCachePruneRemovesOrphanFiles 确认清理会删掉只有 jpg 或只有 json 的孤儿文件。
func TestCachePruneRemovesOrphanFiles(t *testing.T) {
	cache := newTestCache(t)

	// 一天完整的缓存，保留。
	if err := cache.Save(Image{Date: "2026-12-01"}, []byte("jpeg")); err != nil {
		t.Fatalf("Save 报错: %v", err)
	}
	// 只有 jpg 的孤儿与只有 json 的孤儿，而且日期比完整缓存新。
	if err := os.WriteFile(cache.jpegPath("2026-12-11"), []byte("orphan-jpeg"), 0o644); err != nil {
		t.Fatalf("写孤儿图片报错: %v", err)
	}
	if err := os.WriteFile(cache.metaPath("2026-12-10"), []byte(`{"Date":"2026-12-10"}`), 0o644); err != nil {
		t.Fatalf("写孤儿元数据报错: %v", err)
	}

	if err := cache.Prune(KeepDays); err != nil {
		t.Fatalf("Prune(%d) 报错: %v", KeepDays, err)
	}

	if _, err := os.Stat(cache.jpegPath("2026-12-11")); !os.IsNotExist(err) {
		t.Fatalf("孤儿图片没有被删除（err=%v）", err)
	}
	if _, err := os.Stat(cache.metaPath("2026-12-10")); !os.IsNotExist(err) {
		t.Fatalf("孤儿元数据没有被删除（err=%v）", err)
	}
	if !cache.HasImage("2026-12-01") {
		t.Fatal("完整缓存的图片被误删了")
	}
	if _, found, err := cache.Image("2026-12-01"); err != nil || !found {
		t.Fatalf("完整缓存的元数据 = (found=%t, err=%v)，应该保留", found, err)
	}
}

// TestCachePruneKeepZero 确认 keep 小于 1 时清空所有缓存。
func TestCachePruneKeepZero(t *testing.T) {
	cache := newTestCache(t)
	if err := cache.Save(Image{Date: "2026-12-11"}, []byte("jpeg")); err != nil {
		t.Fatalf("Save 报错: %v", err)
	}
	if err := cache.Prune(0); err != nil {
		t.Fatalf("Prune(0) 报错: %v", err)
	}
	entries, err := os.ReadDir(cache.Dir())
	if err != nil {
		t.Fatalf("读缓存目录报错: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("Prune(0) 后缓存目录有 %d 个文件，想要 0 个", len(entries))
	}
}

// stubTransport 是测试用的 http.RoundTripper：按 URL 返回预置响应，不访问网络。
type stubTransport struct {
	// chineseStatus 是中文市场接口的 HTTP 状态；0 表示 200。
	chineseStatus int
	// chineseMeta 是中文市场接口返回的 JSON。
	chineseMeta string
	// englishStatus 是英文市场接口的 HTTP 状态；0 表示 200。
	englishStatus int
	// englishMeta 是英文市场接口返回的 JSON。
	englishMeta string
	// imageStatus 是图片地址的 HTTP 状态；0 表示 200。
	imageStatus int
	// imageBody 是图片地址返回的字节。
	imageBody []byte

	// mutex 保护下面两个被并发 goroutine 追加的切片。
	mutex sync.Mutex
	// metaURLs 记录请求过的元数据地址。
	metaURLs []string
	// imageURLs 记录请求过的图片地址。
	imageURLs []string
}

// RoundTrip 实现 http.RoundTripper：按 URL 分辨元数据、图片与未预置地址。
//
// 参数 request 是待发送的请求；返回预置响应。
func (stub *stubTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	address := request.URL.String()
	switch {
	case strings.Contains(address, "bing.biturl.top"):
		stub.mutex.Lock()
		stub.metaURLs = append(stub.metaURLs, address)
		stub.mutex.Unlock()
		if strings.Contains(address, "mkt="+marketChinese) {
			return stub.response(stub.chineseStatus, stub.chineseMeta), nil
		}
		return stub.response(stub.englishStatus, stub.englishMeta), nil
	case strings.HasPrefix(address, "https://image.example/"):
		stub.mutex.Lock()
		stub.imageURLs = append(stub.imageURLs, address)
		stub.mutex.Unlock()
		return stub.response(stub.imageStatus, string(stub.imageBody)), nil
	default:
		return nil, fmt.Errorf("测试未预置的地址: %s", address)
	}
}

// response 构造一个测试响应；status 为 0 时按 200 处理。
func (stub *stubTransport) response(status int, body string) *http.Response {
	if status == 0 {
		status = http.StatusOK
	}
	return &http.Response{
		StatusCode: status,
		Status:     strconv.Itoa(status) + " " + http.StatusText(status),
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

// newStubFetcher 用测试传输层创建抓取器，整个测试不访问网络。
func newStubFetcher(transport *stubTransport) *Fetcher {
	return &Fetcher{Client: &http.Client{Transport: transport, Timeout: 5 * time.Second}}
}

// TestFetcherTodayMergesMarkets 确认同时取中英市场：用中文地址下载一次图片，双语署名齐全。
func TestFetcherTodayMergesMarkets(t *testing.T) {
	transport := &stubTransport{
		chineseMeta: `{"start_date":"20261210","end_date":"20261211",
			"url":"https://image.example/zh.jpg","copyright":"中文署名","copyright_link":"https://example.com/zh"}`,
		englishMeta: `{"start_date":"20261210","end_date":"20261211",
			"url":"https://image.example/en.jpg","copyright":"English credit","copyright_link":"https://example.com/en"}`,
		imageBody: []byte("jpeg-bytes"),
	}

	image, jpeg, err := newStubFetcher(transport).Today(context.Background())
	if err != nil {
		t.Fatalf("Today 报错: %v", err)
	}
	if image.Date != "2026-12-11" {
		t.Fatalf("Today 的 Date = %q，想要 %q", image.Date, "2026-12-11")
	}
	if image.URL != "https://image.example/zh.jpg" {
		t.Fatalf("Today 的 URL = %q，想要中文市场的地址", image.URL)
	}
	if image.CopyrightZh != "中文署名" || image.LinkZh != "https://example.com/zh" {
		t.Fatalf("中文署名 = (%q, %q)，想要 (中文署名, https://example.com/zh)", image.CopyrightZh, image.LinkZh)
	}
	if image.CopyrightEn != "English credit" || image.LinkEn != "https://example.com/en" {
		t.Fatalf("英文署名 = (%q, %q)，想要 (English credit, https://example.com/en)", image.CopyrightEn, image.LinkEn)
	}
	if string(jpeg) != "jpeg-bytes" {
		t.Fatalf("Today 的图片字节 = %q，想要 %q", jpeg, "jpeg-bytes")
	}
	if len(transport.imageURLs) != 1 || transport.imageURLs[0] != "https://image.example/zh.jpg" {
		t.Fatalf("下载过的图片地址 = %v，想要只下载中文市场地址一次", transport.imageURLs)
	}
	if len(transport.metaURLs) != 2 {
		t.Fatalf("元数据请求次数 = %d，想要 2", len(transport.metaURLs))
	}
	for _, address := range transport.metaURLs {
		if !strings.Contains(address, "&_=") {
			t.Fatalf("元数据地址 %q 缺少绕开缓存的参数", address)
		}
	}
}

// TestFetcherTodayFallsBackToEnglishMarket 确认中文市场失败时仍返回英文市场的图与署名。
func TestFetcherTodayFallsBackToEnglishMarket(t *testing.T) {
	transport := &stubTransport{
		chineseStatus: http.StatusInternalServerError,
		englishMeta: `{"start_date":"20261211","end_date":"20261212",
			"url":"https://image.example/en.jpg","copyright":"English credit","copyright_link":"https://example.com/en"}`,
		imageBody: []byte("jpeg-bytes"),
	}

	image, jpeg, err := newStubFetcher(transport).Today(context.Background())
	if err != nil {
		t.Fatalf("Today 报错: %v", err)
	}
	if image.Date != "2026-12-12" {
		t.Fatalf("Today 的 Date = %q，想要英文市场的 %q", image.Date, "2026-12-12")
	}
	if image.URL != "https://image.example/en.jpg" {
		t.Fatalf("Today 的 URL = %q，想要英文市场的地址", image.URL)
	}
	if image.CopyrightEn != "English credit" || image.CopyrightZh != "" {
		t.Fatalf("署名 = (zh=%q, en=%q)，想要只有英文署名", image.CopyrightZh, image.CopyrightEn)
	}
	if len(jpeg) == 0 {
		t.Fatal("Today 的图片字节为空")
	}
	if len(transport.imageURLs) != 1 || transport.imageURLs[0] != "https://image.example/en.jpg" {
		t.Fatalf("下载过的图片地址 = %v，想要英文市场地址一次", transport.imageURLs)
	}
}

// TestFetcherTodayBothMarketsFail 确认两个市场都失败时返回错误、不下载图片。
func TestFetcherTodayBothMarketsFail(t *testing.T) {
	transport := &stubTransport{
		chineseStatus: http.StatusBadGateway,
		englishStatus: http.StatusServiceUnavailable,
	}

	image, jpeg, err := newStubFetcher(transport).Today(context.Background())
	if err == nil {
		t.Fatalf("Today 没有报错，返回 image=%+v jpeg=%v", image, jpeg)
	}
	if jpeg != nil {
		t.Fatalf("Today 失败时仍返回了图片字节 %v", jpeg)
	}
	if len(transport.imageURLs) != 0 {
		t.Fatalf("两个市场都失败时不应下载图片，实际下载了 %v", transport.imageURLs)
	}
}

// TestFetcherTodayNoDateFallsBackToToday 确认接口没有日期时按系统今天补上。
func TestFetcherTodayNoDateFallsBackToToday(t *testing.T) {
	transport := &stubTransport{
		chineseMeta: `{"url":"https://image.example/zh.jpg","copyright":"署名"}`,
		englishMeta: `{"url":"https://image.example/en.jpg","copyright":"credit"}`,
		imageBody:   []byte("jpeg-bytes"),
	}

	image, _, err := newStubFetcher(transport).Today(context.Background())
	if err != nil {
		t.Fatalf("Today 报错: %v", err)
	}
	if image.Date != utils.Today() {
		t.Fatalf("Today 的 Date = %q，想要系统今天 %q", image.Date, utils.Today())
	}
}

// TestFetcherTodayImageDownloadFails 确认图片下载失败时返回错误。
func TestFetcherTodayImageDownloadFails(t *testing.T) {
	transport := &stubTransport{
		chineseMeta: `{"start_date":"20261211","url":"https://image.example/zh.jpg","copyright":"署名"}`,
		englishMeta: `{"start_date":"20261211","url":"https://image.example/en.jpg","copyright":"credit"}`,
		imageStatus: http.StatusNotFound,
	}

	if _, _, err := newStubFetcher(transport).Today(context.Background()); err == nil {
		t.Fatal("图片下载返回 404 时 Today 没有报错")
	}
}

// newTestCache 用临时目录创建缓存，测试结束后由 t.TempDir 清理。
func newTestCache(t *testing.T) *Cache {
	t.Helper()
	cache, err := newCacheAt(t.TempDir())
	if err != nil {
		t.Fatalf("创建测试缓存报错: %v", err)
	}
	return cache
}
