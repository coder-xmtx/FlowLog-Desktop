package wallpaper

import (
	"context"
	"fmt"
	"os"
	"sync"
	"time"

	"flowlog-desktop/internal/shared/feedback"
	"flowlog-desktop/internal/shared/lang/locales"
	"flowlog-desktop/internal/shared/platform"
	"flowlog-desktop/internal/shared/utils"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// 抓图的重试节奏：0 点刚过时必应可能还没换图，隔一会儿再问一次。
const (
	// retryInterval 是必应还没换到今天的图时的重试间隔，与旧版一致。
	retryInterval = 15 * time.Minute
	// retryLimit 是首次抓取之后最多再重试的次数（共 9 次，与旧版一致）。
	retryLimit = 8
)

// Service 是每日一图对界面暴露的接口：持有图片、背景位图、加载与错误信号，
// 负责启动时读缓存、后台抓图、缓存清理与把当前图片另存到用户选择的位置。
type Service struct {
	// cache 是图片与元数据的文件缓存。
	cache *Cache
	// fetcher 抓取必应接口与图片。
	fetcher *Fetcher
	// feedback 是全局提示中心：下载成功或失败时提示用户。
	feedback *feedback.Center
	// post 把后台 goroutine 的结果送回界面主线程；信号只能通过它写。
	post func(func())
	// startOnce 保证 Start 只执行一次启动读取与抓取循环。
	startOnce sync.Once

	// image 是当前图片元数据；没有图片时为零值。
	image *ui.Signal[Image]
	// background 是解码后的壁纸位图，给概览的每日一图卡片用。
	background *ui.Signal[*ui.Bitmap]
	// loading 表示正在等待今天的图；界面据此显示「正在加载今日图片…」。
	loading *ui.Signal[bool]
	// failure 是最近一次抓取失败的原因；空字符串表示没有错误。
	failure *ui.Signal[string]
}

// New 创建每日一图服务。
//
// 参数 cache 是文件缓存；fetcher 负责抓取必应接口与图片；feedbackCenter 是
// 全局提示中心，下载成功或失败时提示用户；post 把后台结果送回界面主线程。
// 构造函数不联网：缓存读取与抓取都在 Start 里开始。
func New(cache *Cache, fetcher *Fetcher, feedbackCenter *feedback.Center, post func(func())) *Service {
	return &Service{
		cache:      cache,
		fetcher:    fetcher,
		feedback:   feedbackCenter,
		post:       post,
		image:      ui.NewSignal(Image{}),
		background: ui.NewSignal[*ui.Bitmap](nil),
		loading:    ui.NewSignal(false),
		failure:    ui.NewSignal(""),
	}
}

// Image 返回当前图片元数据的信号；没有图片时是零值 Image。
func (service *Service) Image() *ui.Signal[Image] {
	return service.image
}

// Background 返回解码后壁纸位图的信号；没有图片时是 nil。
func (service *Service) Background() *ui.Signal[*ui.Bitmap] {
	return service.background
}

// Loading 返回是否正在等待今天的图的信号。
func (service *Service) Loading() *ui.Signal[bool] {
	return service.loading
}

// Error 返回最近一次抓取失败原因的字符串信号；空字符串表示没有错误。
func (service *Service) Error() *ui.Signal[string] {
	return service.failure
}

// Credit 返回当前图片在指定语言下的署名文案；没有图片时返回空字符串。
//
// 参数 language 是界面语言，以 "en" 开头时取英文署名，其余取中文署名。
func (service *Service) Credit(language string) string {
	return service.image.Peek().Copyright(language)
}

// Start 在启动时调用一次：先读缓存立刻显示，再在后台抓今天的图。
//
// 今天已经缓存时不再联网；否则先把最近一张缓存显示出来占位，再后台抓取。
// 参数 post 把后台结果送回界面主线程，会覆盖构造时传入的回调，方便应用在
// 窗口创建后注入 Post；重复调用 Start 不会重复启动抓取循环。
func (service *Service) Start(post func(func())) {
	if post != nil {
		service.post = post
	}
	service.startOnce.Do(service.start)
}

// start 是启动时的实际逻辑：先读今天缓存，读不到就显示最近一张并后台抓取。
func (service *Service) start() {
	today := utils.Today()
	if service.showCached(today) {
		return
	}
	// 先显示最近一张缓存，避免卡片一片空白；新图到了再替换。
	service.showLatest()
	service.dispatch(func() {
		service.failure.Set("")
		service.loading.Set(true)
	})
	go service.fetchLoop(today)
}

// fetchLoop 在后台抓今天的图；必应还没换图或网络失败时按固定间隔重试。
//
// 参数 today 是启动当天的日期字符串。最多尝试 1+retryLimit 次（与旧版一致）：
// 旧版同样在失败或日期未变时重试，避免 0 点刚过打开应用一整天停在旧图上。
func (service *Service) fetchLoop(today string) {
	for attempt := 0; ; attempt++ {
		image, jpeg, err := service.fetcher.Today(context.Background())
		if err != nil {
			service.publishError(err)
		} else {
			service.publishImage(image, jpeg)
			if image.Date == today {
				return
			}
		}
		if attempt == retryLimit {
			return
		}
		time.Sleep(retryInterval)
	}
}

// publishImage 把抓到的图解码后显示，并尽量写进缓存、清理旧缓存。
//
// 参数 image 是图片元数据，jpeg 是图片字节。解码失败时按抓取失败处理：
// 提示错误并保留当前占位图；缓存写入失败不挡住显示——图已经拿到了，先给用户看，
// 再把错误记到 Error 信号里。Loading 一律置为 false。
func (service *Service) publishImage(image Image, jpeg []byte) {
	bitmap, err := ui.DecodeBitmap(jpeg)
	if err != nil {
		service.publishError(fmt.Errorf("解码每日一图: %w", err))
		return
	}
	if err := service.cache.Save(image, jpeg); err != nil {
		service.publish(image, bitmap)
		service.publishError(err)
		return
	}
	// 清理旧缓存失败不影响这次显示：下次保存时还会再清一次。
	_ = service.cache.Prune(KeepDays)
	service.publish(image, bitmap)
}

// publishError 把抓取失败送到主线程：清掉 Loading 并记录错误，保留当前占位图。
//
// 参数 err 是失败原因，提示文案用它描述具体问题。
func (service *Service) publishError(err error) {
	message := err.Error()
	service.dispatch(func() {
		service.loading.Set(false)
		service.failure.Set(message)
	})
}

// showCached 读出某一天的缓存元数据与图片并显示；完整可用时返回 true。
//
// 参数 date 是日期，格式 2006-01-02。
func (service *Service) showCached(date string) bool {
	image, found, err := service.cache.Image(date)
	if err != nil || !found {
		return false
	}
	bitmap, ok := service.decodeCached(date)
	if !ok {
		return false
	}
	service.publish(image, bitmap)
	return true
}

// showLatest 显示缓存里最近一张完整的图，作为今天的新图到位前的占位。
func (service *Service) showLatest() bool {
	image, found, err := service.cache.LatestImage()
	if err != nil || !found {
		return false
	}
	bitmap, ok := service.decodeCached(image.Date)
	if !ok {
		return false
	}
	service.publish(image, bitmap)
	return true
}

// decodeCached 读出某天缓存的图片并解码；没有图片或解码失败时返回 false。
//
// 参数 date 是日期，格式 2006-01-02。
func (service *Service) decodeCached(date string) (*ui.Bitmap, bool) {
	data, found, err := service.cache.ReadJPEG(date)
	if err != nil || !found {
		return nil, false
	}
	bitmap, err := ui.DecodeBitmap(data)
	if err != nil {
		return nil, false
	}
	return bitmap, true
}

// publish 把图片元数据与解码后的位图送到主线程显示，并清掉错误与加载状态。
//
// 参数 image 是图片元数据；bitmap 是解码后的位图。
func (service *Service) publish(image Image, bitmap *ui.Bitmap) {
	service.dispatch(func() {
		service.image.Set(image)
		service.background.Set(bitmap)
		service.failure.Set("")
		service.loading.Set(false)
	})
}

// Download 让用户选择保存位置，把当前图片保存成 JPEG 文件。
//
// 保存对话框与写盘都放在后台 goroutine 里，不阻塞界面；结果用 Toast 反馈。
// 默认文件名是 FlowLog-wallpaper-<日期>.jpg，文件类型过滤为 JPEG。当前还没有
// 图片（第一次抓取尚未成功）时不打开对话框，直接提示失败。
func (service *Service) Download() {
	image := service.image.Peek()
	if image.Date == "" {
		service.dispatch(func() {
			service.feedback.Error(locales.WallpaperDownloadFailed(), "")
		})
		return
	}
	jpeg, found, err := service.cache.ReadJPEG(image.Date)
	if err != nil || !found {
		service.dispatch(func() {
			service.feedback.Error(locales.WallpaperDownloadFailed(), "")
		})
		return
	}

	defaultName := "FlowLog-wallpaper-" + image.Date + ".jpg"
	go func() {
		path, err := platform.PickSaveAnyFile(locales.WallpaperSaveTitle(), defaultName, wallpaperFileFilters())
		if err != nil {
			service.dispatch(func() {
				service.feedback.Error(locales.CommonErrorSaveDialogOpen(), err.Error())
			})
			return
		}
		if path == "" {
			// 用户取消了保存对话框：不提示。
			return
		}
		if err := os.WriteFile(path, jpeg, 0o644); err != nil {
			service.dispatch(func() {
				service.feedback.Error(locales.WallpaperDownloadFailed(), err.Error())
			})
			return
		}
		service.dispatch(func() {
			service.feedback.Success(locales.WallpaperDownloaded(), path)
		})
	}()
}

// wallpaperFileFilters 是保存壁纸对话框的文件类型过滤：只显示 JPEG 图片。
func wallpaperFileFilters() []mygo.FileFilter {
	return []mygo.FileFilter{{Name: "JPEG", Extensions: []string{"jpg", "jpeg"}}}
}

// dispatch 把后台结果送回界面主线程执行。
//
// 参数 fn 是要在主线程执行的函数（通常写信号或弹提示）。没有注入 post 时
// 直接执行，便于测试与启动早期没有窗口的场景；生产环境应始终注入 Post，
// 保证信号只在主线程写。
func (service *Service) dispatch(fn func()) {
	if service.post == nil {
		fn()
		return
	}
	service.post(fn)
}
