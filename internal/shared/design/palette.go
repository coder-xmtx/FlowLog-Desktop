// Package design 是流记的界面设计系统。
//
// 它只关心「长什么样」：颜色角色、字号、圆角、动效与一组基础组件，
// 不含任何业务状态。页面（internal/pages）与外壳（internal/view）都从这里取样式。
//
// 配色遵循 Material Design 3 的角色划分：primary / secondary / tertiary 三组强调色，
// surface 由低到高五个 container 层级，再加上 outline 与 on-* 文字色。
// 浅色是淡蓝底 + 白色卡片，深色是深靛蓝底 + 略亮的容器层，避免纯黑与高对比刺眼。
package design

import s "github.com/egoist/mygo/style"

// Palette 是一套完整的颜色角色。
//
// 浅色与深色各一份，字段一一对应；渲染时只认角色，不认具体色值。
type Palette struct {
	// Dark 表示这是深色板。
	Dark bool

	// Background 是窗口底色，SurfaceContainer* 是叠在上面的容器层，
	// 数字越大越靠近前景（卡片、输入框、悬浮条）。
	Background              s.Color
	SurfaceContainerLowest  s.Color
	SurfaceContainerLow     s.Color
	SurfaceContainer        s.Color
	SurfaceContainerHigh    s.Color
	SurfaceContainerHighest s.Color

	// OnSurface 是主要文字色，OnSurfaceVariant 是次要文字与图标色。
	OnSurface        s.Color
	OnSurfaceVariant s.Color

	// Outline 是强调的描边，OutlineVariant 是分隔线与弱描边。
	Outline        s.Color
	OutlineVariant s.Color

	// 主色：主要按钮、选中态、焦点环。
	Primary            s.Color
	OnPrimary          s.Color
	PrimaryContainer   s.Color
	OnPrimaryContainer s.Color

	// 辅色：次级按钮、筛选芯片、侧边栏选中指示。
	Secondary            s.Color
	OnSecondary          s.Color
	SecondaryContainer   s.Color
	OnSecondaryContainer s.Color

	// 第三色：成功、已复习等「正向」强调。
	Tertiary            s.Color
	OnTertiary          s.Color
	TertiaryContainer   s.Color
	OnTertiaryContainer s.Color

	// 错误色：删除、校验失败。
	Error            s.Color
	OnError          s.Color
	ErrorContainer   s.Color
	OnErrorContainer s.Color

	// 搜索命中的高亮：暖琥珀色，和蓝紫色界面拉开对比。
	Highlight   s.Color
	OnHighlight s.Color

	// 提示气泡与 Toast 用的反色，保证在背景上足够醒目。
	Inverse     s.Color
	InverseText s.Color
}

// Light 返回浅色板：淡蓝底、近白卡片、靛蓝主色。
func Light() Palette {
	return Palette{
		Dark:                    false,
		Background:              s.Hex("#F2F5FC"),
		SurfaceContainerLowest:  s.Hex("#FFFFFF"),
		SurfaceContainerLow:     s.Hex("#FAFBFF"),
		SurfaceContainer:        s.Hex("#EFF2FA"),
		SurfaceContainerHigh:    s.Hex("#E8EDF8"),
		SurfaceContainerHighest: s.Hex("#E1E7F4"),

		OnSurface:        s.Hex("#191C2B"),
		OnSurfaceVariant: s.Hex("#565C75"),

		Outline:        s.Hex("#767D99"),
		OutlineVariant: s.Hex("#D3D9EA"),

		Primary:            s.Hex("#4C5BD4"),
		OnPrimary:          s.Hex("#FFFFFF"),
		PrimaryContainer:   s.Hex("#DFE2FF"),
		OnPrimaryContainer: s.Hex("#12184C"),

		Secondary:            s.Hex("#5A607D"),
		OnSecondary:          s.Hex("#FFFFFF"),
		SecondaryContainer:   s.Hex("#DFE2F5"),
		OnSecondaryContainer: s.Hex("#171A2B"),

		Tertiary:            s.Hex("#00686F"),
		OnTertiary:          s.Hex("#FFFFFF"),
		TertiaryContainer:   s.Hex("#9CF0F8"),
		OnTertiaryContainer: s.Hex("#002022"),

		Error:            s.Hex("#BA1A1A"),
		OnError:          s.Hex("#FFFFFF"),
		ErrorContainer:   s.Hex("#FFDAD6"),
		OnErrorContainer: s.Hex("#410002"),

		Highlight:   s.Hex("#FFE08A"),
		OnHighlight: s.Hex("#3D2E00"),

		Inverse:     s.Hex("#2C2F3D"),
		InverseText: s.Hex("#F2F3FB"),
	}
}

// Dark 返回深色板：深靛蓝底、偏紫的容器层、浅靛蓝主色。
func Dark() Palette {
	return Palette{
		Dark:                    true,
		Background:              s.Hex("#0F1120"),
		SurfaceContainerLowest:  s.Hex("#0A0C17"),
		SurfaceContainerLow:     s.Hex("#151829"),
		SurfaceContainer:        s.Hex("#1B1F33"),
		SurfaceContainerHigh:    s.Hex("#22263D"),
		SurfaceContainerHighest: s.Hex("#292D47"),

		OnSurface:        s.Hex("#E4E6F4"),
		OnSurfaceVariant: s.Hex("#B0B5CC"),

		Outline:        s.Hex("#7C8199"),
		OutlineVariant: s.Hex("#393E57"),

		Primary:            s.Hex("#BAC3FF"),
		OnPrimary:          s.Hex("#16206B"),
		PrimaryContainer:   s.Hex("#303C92"),
		OnPrimaryContainer: s.Hex("#DEE0FF"),

		Secondary:            s.Hex("#C2C5DD"),
		OnSecondary:          s.Hex("#2C3047"),
		SecondaryContainer:   s.Hex("#3B3F55"),
		OnSecondaryContainer: s.Hex("#DEE1F9"),

		Tertiary:            s.Hex("#4CD9E3"),
		OnTertiary:          s.Hex("#00363B"),
		TertiaryContainer:   s.Hex("#004F55"),
		OnTertiaryContainer: s.Hex("#9CF0F8"),

		Error:            s.Hex("#FFB4AB"),
		OnError:          s.Hex("#690005"),
		ErrorContainer:   s.Hex("#93000A"),
		OnErrorContainer: s.Hex("#FFDAD6"),

		Highlight:   s.Hex("#6B4E00"),
		OnHighlight: s.Hex("#FFE08A"),

		Inverse:     s.Hex("#E4E6F4"),
		InverseText: s.Hex("#1B1E2C"),
	}
}

// For 按深浅返回对应的颜色板。
func For(dark bool) Palette {
	if dark {
		return Dark()
	}
	return Light()
}

// PaletteOf 返回当前界面用的颜色板：每个角色都是「浅色 / 深色」一对，
// 在绘制时按主题取用。
//
// 这样切换深浅色不需要重建界面：元素拿到的颜色自己会跟着主题走。
func PaletteOf() Palette {
	light, dark := Light(), Dark()
	mix := func(l, d s.Color) s.Color { return s.LightDark(l, d) }
	return Palette{
		Background:              mix(light.Background, dark.Background),
		SurfaceContainerLowest:  mix(light.SurfaceContainerLowest, dark.SurfaceContainerLowest),
		SurfaceContainerLow:     mix(light.SurfaceContainerLow, dark.SurfaceContainerLow),
		SurfaceContainer:        mix(light.SurfaceContainer, dark.SurfaceContainer),
		SurfaceContainerHigh:    mix(light.SurfaceContainerHigh, dark.SurfaceContainerHigh),
		SurfaceContainerHighest: mix(light.SurfaceContainerHighest, dark.SurfaceContainerHighest),

		OnSurface:        mix(light.OnSurface, dark.OnSurface),
		OnSurfaceVariant: mix(light.OnSurfaceVariant, dark.OnSurfaceVariant),

		Outline:        mix(light.Outline, dark.Outline),
		OutlineVariant: mix(light.OutlineVariant, dark.OutlineVariant),

		Primary:            mix(light.Primary, dark.Primary),
		OnPrimary:          mix(light.OnPrimary, dark.OnPrimary),
		PrimaryContainer:   mix(light.PrimaryContainer, dark.PrimaryContainer),
		OnPrimaryContainer: mix(light.OnPrimaryContainer, dark.OnPrimaryContainer),

		Secondary:            mix(light.Secondary, dark.Secondary),
		OnSecondary:          mix(light.OnSecondary, dark.OnSecondary),
		SecondaryContainer:   mix(light.SecondaryContainer, dark.SecondaryContainer),
		OnSecondaryContainer: mix(light.OnSecondaryContainer, dark.OnSecondaryContainer),

		Tertiary:            mix(light.Tertiary, dark.Tertiary),
		OnTertiary:          mix(light.OnTertiary, dark.OnTertiary),
		TertiaryContainer:   mix(light.TertiaryContainer, dark.TertiaryContainer),
		OnTertiaryContainer: mix(light.OnTertiaryContainer, dark.OnTertiaryContainer),

		Error:            mix(light.Error, dark.Error),
		OnError:          mix(light.OnError, dark.OnError),
		ErrorContainer:   mix(light.ErrorContainer, dark.ErrorContainer),
		OnErrorContainer: mix(light.OnErrorContainer, dark.OnErrorContainer),

		Highlight:   mix(light.Highlight, dark.Highlight),
		OnHighlight: mix(light.OnHighlight, dark.OnHighlight),

		Inverse:     mix(light.Inverse, dark.Inverse),
		InverseText: mix(light.InverseText, dark.InverseText),
	}
}
