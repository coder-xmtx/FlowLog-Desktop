package wallpaper

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"flowlog-desktop/internal/shared/utils"
)

// bingAPIBase 是必应每日一图的第三方接口地址，按市场参数返回当天图片的元数据。
//
// 接口返回 JSON：start_date / end_date（YYYYMMDD）、url、copyright、
// copyright_link；中文与英文市场各请求一次，就能拿到双语署名。
const bingAPIBase = "https://bing.biturl.top/?resolution=1920&format=json&index=0&mkt="

// 请求用的市场参数。
const (
	// marketChinese 是中文市场，中文署名与图片地址都优先用它。
	marketChinese = "zh-CN"
	// marketEnglish 是英文市场，只用来取英文署名。
	marketEnglish = "en-US"
)

// maxResponseBytes 是单次响应体的上限（5 MB），防止异常响应吃满内存。
//
// 1920 宽的 JPEG 通常只有几百 KB，5 MB 足够；元数据 JSON 只有几 KB，
// 用同一个上限简单一致。
const maxResponseBytes = 5 << 20

// requestTimeout 是抓取请求的总超时，避免网络卡住后台任务。
const requestTimeout = 20 * time.Second

// Fetcher 抓取必应每日一图：同一条元数据取中英两个市场，图片只下载一次。
type Fetcher struct {
	// Client 是发起请求的 HTTP 客户端；为 nil 时使用 http.DefaultClient。
	Client *http.Client
}

// NewFetcher 创建抓取器：20 秒超时，图片与元数据共用这个客户端。
func NewFetcher() *Fetcher {
	return &Fetcher{Client: &http.Client{Timeout: requestTimeout}}
}

// Today 抓取今天的每日一图：并发取中英两个市场的元数据，再下载一次图片。
//
// 日期取接口的 end_date，缺失时依次回落到 start_date 与系统今天；图片地址
// 优先用中文市场的，中文市场失败时用英文市场的。任一市场成功就返回图片，
// 只是缺失另一语言署名——不因为它一家的网络问题拖垮整张图。
//
// 参数 ctx 是请求上下文，用于取消；返回图片元数据与 JPEG 字节。
// 两个市场都失败、图片下载失败或响应异常时返回中文描述的错误。
func (fetcher *Fetcher) Today(ctx context.Context) (Image, []byte, error) {
	chineseChannel := make(chan metaResult, 1)
	englishChannel := make(chan metaResult, 1)
	go func() { chineseChannel <- fetcher.fetchMeta(ctx, marketChinese) }()
	go func() { englishChannel <- fetcher.fetchMeta(ctx, marketEnglish) }()
	chinese := <-chineseChannel
	english := <-englishChannel

	image := Image{}
	if chinese.err == nil {
		image.Date = chinese.date
		image.URL = chinese.url
		image.CopyrightZh = chinese.copyright
		image.LinkZh = chinese.link
	}
	if english.err == nil {
		image.CopyrightEn = english.copyright
		image.LinkEn = english.link
		// 中文市场失败（或日期缺失）时，日期与图片地址回落到英文市场。
		if image.Date == "" {
			image.Date = english.date
		}
		if image.URL == "" {
			image.URL = english.url
		}
	}

	if chinese.err != nil && english.err != nil {
		return Image{}, nil, fmt.Errorf("获取必应每日一图: %w", errors.Join(chinese.err, english.err))
	}
	if image.Date == "" {
		// 接口没给可用日期时按今天算：图片通常就是为今天准备的。
		image.Date = utils.Today()
	}

	jpeg, err := fetcher.download(ctx, image.URL)
	if err != nil {
		return Image{}, nil, err
	}
	return image, jpeg, nil
}

// metaResult 是抓取一个市场元数据的结果。
type metaResult struct {
	// date 是图片所属日期，格式 2006-01-02，可能为空。
	date string
	// url 是图片地址。
	url string
	// copyright 是署名文案。
	copyright string
	// link 是署名对应的版权链接。
	link string
	// err 是请求或解析失败的原因。
	err error
}

// fetchMeta 抓取一个市场的元数据。
//
// 参数 ctx 是请求上下文；market 是市场参数（如 "zh-CN"）。返回解析结果，
// 失败原因放在 err 里，不直接返回错误，便于 Today 汇总两个市场。
func (fetcher *Fetcher) fetchMeta(ctx context.Context, market string) metaResult {
	result := metaResult{}

	// 拼一个一次性参数，绕开接口与 CDN 对同一地址的缓存：必应每天换图，
	// 但接口地址不变，不拼参数可能一整天拿到旧图。
	endpoint := bingAPIBase + market + "&_=" + strconv.FormatInt(time.Now().UnixNano(), 36)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		result.err = fmt.Errorf("构造必应接口请求（%s）: %w", market, err)
		return result
	}

	response, err := fetcher.client().Do(request)
	if err != nil {
		result.err = fmt.Errorf("请求必应接口（%s）: %w", market, err)
		return result
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		result.err = fmt.Errorf("必应接口（%s）：HTTP %d", market, response.StatusCode)
		return result
	}

	data, err := readLimited(response.Body, maxResponseBytes)
	if err != nil {
		result.err = fmt.Errorf("读取必应接口响应（%s）: %w", market, err)
		return result
	}
	result.date, result.url, result.copyright, result.link, result.err = parseMeta(data)
	return result
}

// download 下载图片字节；图片只下载一次，中文地址优先。
//
// 参数 ctx 是请求上下文；imageURL 是图片地址。HTTP 状态不是 200、响应为空
// 或超过大小上限时返回中文描述的错误。
func (fetcher *Fetcher) download(ctx context.Context, imageURL string) ([]byte, error) {
	if strings.TrimSpace(imageURL) == "" {
		return nil, errors.New("必应接口没有返回图片地址")
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, imageURL, nil)
	if err != nil {
		return nil, fmt.Errorf("构造背景图请求: %w", err)
	}

	response, err := fetcher.client().Do(request)
	if err != nil {
		return nil, fmt.Errorf("下载背景图: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("下载背景图：HTTP %d", response.StatusCode)
	}

	data, err := readLimited(response.Body, maxResponseBytes)
	if err != nil {
		return nil, fmt.Errorf("读取背景图数据: %w", err)
	}
	if len(data) == 0 {
		return nil, errors.New("下载背景图：响应为空")
	}
	return data, nil
}

// client 返回可用的 HTTP 客户端：未设置时使用默认客户端。
func (fetcher *Fetcher) client() *http.Client {
	if fetcher.Client != nil {
		return fetcher.Client
	}
	return http.DefaultClient
}

// parseMeta 解析必应接口返回的 JSON，取出日期、图片地址与署名。
//
// 参数 data 是接口返回的原始 JSON 字节。日期优先取 end_date，缺失或格式
// 不对时用 start_date，都不可用则返回空字符串（由调用方回落到今天）；返回的
// 日期已转成 2006-01-02 格式。图片地址为空或 JSON 无法解析时返回错误。
func parseMeta(data []byte) (date, url, copyright, link string, err error) {
	var meta bingMeta
	if err := json.Unmarshal(data, &meta); err != nil {
		return "", "", "", "", fmt.Errorf("解析必应接口: %w", err)
	}

	url = strings.TrimSpace(meta.URL)
	if url == "" {
		return "", "", "", "", errors.New("必应接口没有返回图片地址")
	}
	copyright = strings.TrimSpace(meta.Copyright)
	link = strings.TrimSpace(meta.CopyrightLink)

	date = parseMetaDate(meta.EndDate)
	if date == "" {
		date = parseMetaDate(meta.StartDate)
	}
	return date, url, copyright, link, nil
}

// bingMeta 是必应接口返回的字段。
type bingMeta struct {
	// StartDate 是图片开始日期，格式 YYYYMMDD。
	StartDate string `json:"start_date"`
	// EndDate 是图片所属日期，格式 YYYYMMDD，优先使用。
	EndDate string `json:"end_date"`
	// URL 是图片地址。
	URL string `json:"url"`
	// Copyright 是署名文案。
	Copyright string `json:"copyright"`
	// CopyrightLink 是署名对应的版权链接。
	CopyrightLink string `json:"copyright_link"`
}

// parseMetaDate 把接口的 YYYYMMDD 日期转成统一的 2006-01-02 格式。
//
// 参数 raw 是接口里的日期字符串；长度不对或不是合法日期时返回空字符串。
func parseMetaDate(raw string) string {
	if len(raw) != 8 {
		return ""
	}
	parsed, err := time.Parse("20060102", raw)
	if err != nil {
		return ""
	}
	return parsed.Format(utils.DateLayout)
}

// readLimited 读出响应体，最多 limit 字节；超过上限时返回错误。
//
// 参数 body 是响应体；limit 是允许的最大字节数。多读 1 字节用来判断是否超限，
// 这样既限制内存又能明确报错，而不是悄悄截断数据。
func readLimited(body io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("响应超过 %d 字节上限", limit)
	}
	return data, nil
}
