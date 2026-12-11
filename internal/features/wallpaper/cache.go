package wallpaper

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"flowlog-desktop/internal/shared/platform"
	"flowlog-desktop/internal/shared/utils"
)

// KeepDays 是壁纸缓存保留的天数：只保留最近 7 天（今天加上前 6 天）。
const KeepDays = 7

// 缓存文件的扩展名：同一天的图片与元数据一一成对。
const (
	// jpegExtension 是缓存图片的扩展名。
	jpegExtension = ".jpg"
	// metaExtension 是缓存元数据的扩展名。
	metaExtension = ".json"
)

// Cache 是每日一图的文件缓存，目录里每天有一张 <date>.jpg 和一份 <date>.json。
type Cache struct {
	// dir 是缓存目录的绝对路径。
	dir string
}

// NewCache 创建每日一图缓存，目录是 platform.CacheDir() 下的 wallpaper/，
// 不存在时自动创建。
func NewCache() (*Cache, error) {
	base, err := platform.CacheDir()
	if err != nil {
		return nil, fmt.Errorf("解析缓存目录: %w", err)
	}
	return newCacheAt(filepath.Join(base, "wallpaper"))
}

// newCacheAt 用指定目录创建缓存，目录不存在时自动创建。
//
// 参数 dir 是缓存目录；测试用它注入临时目录，生产代码应使用 NewCache。
func newCacheAt(dir string) (*Cache, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("创建壁纸缓存目录 %s: %w", dir, err)
	}
	return &Cache{dir: dir}, nil
}

// Dir 返回缓存目录的路径。
func (cache *Cache) Dir() string {
	return cache.dir
}

// Image 读出某一天的元数据。
//
// 参数 date 是日期，格式 2006-01-02。返回值 found 为 false 表示这一天没有
// 缓存元数据（不算错误）；文件读不动或 JSON 损坏时返回错误。
func (cache *Cache) Image(date string) (image Image, found bool, err error) {
	if !validDate(date) {
		return Image{}, false, fmt.Errorf("壁纸日期不合法 %q：需要 2006-01-02 格式", date)
	}
	data, err := os.ReadFile(cache.metaPath(date))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Image{}, false, nil
		}
		return Image{}, false, fmt.Errorf("读取壁纸元数据 %s: %w", date, err)
	}

	var meta Image
	if err := json.Unmarshal(data, &meta); err != nil {
		return Image{}, false, fmt.Errorf("解析壁纸元数据 %s: %w", date, err)
	}
	// 以文件名为准：即使 JSON 里的 Date 缺失或对不上，调用方也能按日期使用。
	meta.Date = date
	return meta, true, nil
}

// HasImage 报告某一天的图片文件是否存在。
//
// 参数 date 是日期，格式 2006-01-02；只看 <date>.jpg，不校验元数据。
func (cache *Cache) HasImage(date string) bool {
	if !validDate(date) {
		return false
	}
	info, err := os.Stat(cache.jpegPath(date))
	return err == nil && !info.IsDir()
}

// ReadJPEG 读出某一天的图片字节。
//
// 参数 date 是日期，格式 2006-01-02。返回值 found 为 false 表示图片不存在
// （不算错误）；其余读取失败返回错误。
func (cache *Cache) ReadJPEG(date string) (data []byte, found bool, err error) {
	if !validDate(date) {
		return nil, false, fmt.Errorf("壁纸日期不合法 %q：需要 2006-01-02 格式", date)
	}
	data, err = os.ReadFile(cache.jpegPath(date))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("读取壁纸图片 %s: %w", date, err)
	}
	return data, true, nil
}

// Save 把一天的图片与元数据写成缓存文件。
//
// 参数 image 是图片元数据，Date 必须合法；jpeg 是图片字节，不能为空。
// 两个文件都先用临时文件写完再改名，避免留下写了一半的文件。
func (cache *Cache) Save(image Image, jpeg []byte) error {
	if !validDate(image.Date) {
		return fmt.Errorf("壁纸日期不合法 %q：需要 2006-01-02 格式", image.Date)
	}
	if len(jpeg) == 0 {
		return errors.New("壁纸图片为空")
	}
	meta, err := json.Marshal(image)
	if err != nil {
		return fmt.Errorf("编码壁纸元数据: %w", err)
	}

	// 先写图片再写元数据：LatestImage 要求两者成对，先写图片能保证
	// 有元数据时图片一定已经就位。
	if err := writeFileAtomic(cache.jpegPath(image.Date), jpeg); err != nil {
		return fmt.Errorf("保存壁纸图片: %w", err)
	}
	if err := writeFileAtomic(cache.metaPath(image.Date), meta); err != nil {
		return fmt.Errorf("保存壁纸元数据: %w", err)
	}
	return nil
}

// LatestImage 返回缓存里最新一天的元数据。
//
// 只统计图片与元数据都完整的日期；没有任何完整缓存时 found 为 false。
func (cache *Cache) LatestImage() (Image, bool, error) {
	days, err := cache.scan()
	if err != nil {
		return Image{}, false, err
	}
	for _, day := range days { // scan 已按日期从新到旧排好
		if !day.hasJPEG || !day.hasMeta {
			continue
		}
		image, found, err := cache.Image(day.date)
		if err != nil {
			return Image{}, false, err
		}
		if found {
			return image, true, nil
		}
	}
	return Image{}, false, nil
}

// Prune 清理缓存：只保留最新的 keep 个完整日期，并删掉不成对的孤儿文件。
//
// 参数 keep 是要保留的天数，通常传 KeepDays；小于 1 时删掉全部缓存。
// 「完整」指同一天同时有 <date>.jpg 与 <date>.json，孤儿文件（只有其中一个）
// 不占保留名额，直接删除。删除失败的文件会汇总成错误返回，已删除的保留删除。
func (cache *Cache) Prune(keep int) error {
	days, err := cache.scan()
	if err != nil {
		return err
	}

	kept := 0
	var problems []error
	for _, day := range days { // 从新到旧
		complete := day.hasJPEG && day.hasMeta
		if complete && kept < keep {
			kept++
			continue
		}
		if err := cache.removeDay(day); err != nil {
			problems = append(problems, err)
		}
	}
	return errors.Join(problems...)
}

// cacheDay 是缓存目录里某一天的文件情况。
type cacheDay struct {
	// date 是日期，格式 2006-01-02。
	date string
	// hasJPEG 表示 <date>.jpg 存在。
	hasJPEG bool
	// hasMeta 表示 <date>.json 存在。
	hasMeta bool
}

// scan 统计缓存目录里每天有哪些文件，按日期从新到旧排列。
//
// 目录不存在时返回空结果；无关文件与文件名不是合法日期的文件会被忽略。
func (cache *Cache) scan() ([]cacheDay, error) {
	entries, err := os.ReadDir(cache.dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("读取壁纸缓存目录: %w", err)
	}

	index := make(map[string]*cacheDay, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		extension := filepath.Ext(name)
		if extension != jpegExtension && extension != metaExtension {
			continue
		}
		date := strings.TrimSuffix(name, extension)
		if !validDate(date) {
			continue
		}
		day := index[date]
		if day == nil {
			day = &cacheDay{date: date}
			index[date] = day
		}
		if extension == jpegExtension {
			day.hasJPEG = true
		} else {
			day.hasMeta = true
		}
	}

	days := make([]cacheDay, 0, len(index))
	for _, day := range index {
		days = append(days, *day)
	}
	sort.Slice(days, func(left, right int) bool {
		return days[left].date > days[right].date
	})
	return days, nil
}

// removeDay 删除某一天存在的图片与元数据文件；文件本来就不存在不算错误。
//
// 参数 day 是 scan 得到的一天文件情况。
func (cache *Cache) removeDay(day cacheDay) error {
	var problems []error
	if day.hasJPEG {
		if err := os.Remove(cache.jpegPath(day.date)); err != nil && !errors.Is(err, os.ErrNotExist) {
			problems = append(problems, fmt.Errorf("删除壁纸图片 %s: %w", day.date, err))
		}
	}
	if day.hasMeta {
		if err := os.Remove(cache.metaPath(day.date)); err != nil && !errors.Is(err, os.ErrNotExist) {
			problems = append(problems, fmt.Errorf("删除壁纸元数据 %s: %w", day.date, err))
		}
	}
	return errors.Join(problems...)
}

// jpegPath 返回某一天图片文件的路径。
//
// 参数 date 是日期，格式 2006-01-02，调用前应已校验。
func (cache *Cache) jpegPath(date string) string {
	return filepath.Join(cache.dir, date+jpegExtension)
}

// metaPath 返回某一天元数据文件的路径。
//
// 参数 date 是日期，格式 2006-01-02，调用前应已校验。
func (cache *Cache) metaPath(date string) string {
	return filepath.Join(cache.dir, date+metaExtension)
}

// validDate 报告 date 是不是合法的 2006-01-02 日期。
//
// 它同时挡住拼进文件名的路径穿越字符：解析失败的字符串一律不合法。
//
// 参数 date 是要校验的日期字符串。
func validDate(date string) bool {
	_, err := utils.ParseDate(date)
	return err == nil
}

// writeFileAtomic 把 data 原子地写进 path：先写同目录的临时文件，再改名覆盖目标。
//
// 参数 path 是目标文件路径；data 是要写入的字节。写入或改名失败时删掉临时文件。
func writeFileAtomic(path string, data []byte) error {
	temp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".tmp-*")
	if err != nil {
		return fmt.Errorf("创建临时文件: %w", err)
	}
	tempPath := temp.Name()
	failed := func() {
		_ = os.Remove(tempPath)
	}

	if _, err := temp.Write(data); err != nil {
		_ = temp.Close()
		failed()
		return fmt.Errorf("写入临时文件: %w", err)
	}
	if err := temp.Close(); err != nil {
		failed()
		return fmt.Errorf("关闭临时文件: %w", err)
	}
	if err := os.Chmod(tempPath, 0o644); err != nil {
		failed()
		return fmt.Errorf("设置临时文件权限: %w", err)
	}
	if err := os.Rename(tempPath, path); err != nil {
		failed()
		return fmt.Errorf("替换缓存文件: %w", err)
	}
	return nil
}
