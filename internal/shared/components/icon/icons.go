// package icon 存放所有图标
package icon

import "github.com/egoist/mygo/ui"

var (
	Home = ui.MustParseSVG([]byte(`
		<svg width="1em" height="1em" viewBox="0 0 24 24">
			<path d="M0 0h24v24H0z" fill="none" />
			<g fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" stroke-width="2">
				<path d="M5 12H3l9-9l9 9h-2M5 12v7a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2v-7" />
				<path d="M9 21v-6a2 2 0 0 1 2-2h2a2 2 0 0 1 2 2v6" />
			</g>
		</svg>
	`))

	// Book 是学记的图标：一本合上的书（墨迹在 24×24 画布中垂直居中）。
	Book = ui.MustParseSVG([]byte(`
		<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
			<path d="M4 19.5v-15A2.5 2.5 0 0 1 6.5 2H20v20H6.5a2.5 2.5 0 0 1 0-5H20"/>
			<path d="M8 7h8M8 11h6"/>
		</svg>
	`))

	CheckCircle = ui.MustParseSVG([]byte(`
		<svg width="1em" height="1em" viewBox="0 0 24 24">
			<path d="M0 0h24v24H0z" fill="none" />
			<g fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" stroke-width="2">
				<path d="M3 12a9 9 0 1 0 18 0a9 9 0 1 0-18 0" />
				<path d="m9 12l2 2l4-4" />
			</g>
		</svg>
	`))

	Settings = ui.MustParseSVG([]byte(`
		<svg width="1em" height="1em" viewBox="0 0 24 24">
			<path d="M0 0h24v24H0z" fill="none" />
			<g fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" stroke-width="2">
				<path d="M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 0 0 2.573 1.066c1.543-.94 3.31.826 2.37 2.37a1.724 1.724 0 0 0 1.065 2.572c1.756.426 1.756 2.924 0 3.35a1.724 1.724 0 0 0-1.066 2.573c.94 1.543-.826 3.31-2.37 2.37a1.724 1.724 0 0 0-2.572 1.065c-.426 1.756-2.924 1.756-3.35 0a1.724 1.724 0 0 0-2.573-1.066c-1.543.94-3.31-.826-2.37-2.37a1.724 1.724 0 0 0-1.065-2.572c-1.756-.426-1.756-2.924 0-3.35a1.724 1.724 0 0 0 1.066-2.573c-.94-1.543.826-3.31 2.37-2.37c1 .608 2.296.07 2.572-1.065" />
				<path d="M9 12a3 3 0 1 0 6 0a3 3 0 0 0-6 0" />
			</g>
		</svg>
	`))

	Plus = ui.MustParseSVG([]byte(`
		<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
			<path d="M12 5v14"/>
			<path d="M5 12h14"/>
		</svg>
	`))

	Pen = ui.MustParseSVG([]byte(`
		<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 20h9"/>
			<path d="M16.5 3.5a2.1 2.1 0 0 1 3 3L7.5 18.5l-4 1 1-4z"/>
		</svg>
	`))

	Trash = ui.MustParseSVG([]byte(`
		<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
			<path d="M3.5 6h17"/>
			<path d="M8.5 6V3.8h7V6"/>
			<path d="M18.5 6 17.6 20H6.4L5.5 6"/>
			<path d="M10 10.5v6"/>
			<path d="M14 10.5v6"/>
		</svg>
	`))

	Sun = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 17a5 5 0 1 0 0-10 5 5 0 0 0 0 10z"/><path d="M12 1.5v2"/><path d="M12 20.5v2"/><path d="M4.2 4.2 5.6 5.6"/><path d="M18.4 18.4l1.4 1.4"/><path d="M1.5 12h2"/><path d="M20.5 12h2"/><path d="M4.2 19.8 5.6 18.4"/><path d="M18.4 5.6l1.4-1.4"/></svg>`))

	Moon = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12.8A9 9 0 1 1 11.2 3a7 7 0 0 0 9.8 9.8z"/></svg>`))

	Search = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M11 19a8 8 0 1 0 0-16 8 8 0 0 0 0 16z"/><path d="M21 21l-4.3-4.3"/></svg>`))

	Close = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 6 6 18"/><path d="M6 6l12 12"/></svg>`))

	Sparkle = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3.5l1.7 4.3 4.3 1.7-4.3 1.7L12 15.5l-1.7-4.3L6 9.5l4.3-1.7z"/><path d="M18.5 16l.8 2 2 .8-2 .8-.8 2-.8-2-2-.8 2-.8z"/></svg>`))

	Clock = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 21.5a9.5 9.5 0 1 0 0-19 9.5 9.5 0 0 0 0 19z"/><path d="M12 7.5V12l3 1.8"/></svg>`))

	Copy = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M9.5 9.5h10v10h-10z"/><path d="M5 15V4.5h10"/></svg>`))

	Calendar = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 6h16v14H4z"/><path d="M8 3v4"/><path d="M16 3v4"/><path d="M4 11h16"/></svg>`))

	Inbox = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3.5 12.5 6 4.5h12l2.5 8"/><path d="M3.5 12.5h5l1 2.5h5l1-2.5h5V19H3.5z"/></svg>`))

	Download = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3.5v12"/><path d="M7.5 11 12 15.5 16.5 11"/><path d="M4 19.5h16"/></svg>`))

	Upload = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 15.5v-12"/><path d="M7.5 8 12 3.5 16.5 8"/><path d="M4 19.5h16"/></svg>`))

	Alert = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M10.3 3.9 2.6 17.2a2 2 0 0 0 1.7 3h15.4a2 2 0 0 0 1.7-3L13.7 3.9a2 2 0 0 0-3.4 0z"/><path d="M12 9v4.5"/><path d="M12 17h.01"/></svg>`))

	Minus = ui.MustParseSVG([]byte(`<svg width="1em" height="1em" viewBox="0 0 24 24"><path d="M0 0h24v24H0z" fill="none" /><path fill="none" stroke="currentColor" stroke-linecap="round" stroke-width="2" d="M5 12h14" /></svg>`))

	Square = ui.MustParseSVG([]byte(`<svg width="1em" height="1em" viewBox="0 0 24 24"><path d="M0 0h24v24H0z" fill="none" /><rect x="5" y="5" width="14" height="14" rx="2" fill="none" stroke="currentColor" stroke-width="2" /></svg>`))

	Restore = ui.MustParseSVG([]byte(`<svg width="1em" height="1em" viewBox="0 0 24 24"><path d="M0 0h24v24H0z" fill="none" /><g fill="none" stroke="currentColor" stroke-linejoin="round" stroke-width="2"><path d="M8 8V6a2 2 0 0 1 2-2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2h-2" /><rect x="4" y="8" width="12" height="12" rx="2" /></g></svg>`))

	Note = ui.MustParseSVG([]byte(`<svg width="1em" height="1em" viewBox="0 0 24 24"><path d="M0 0h24v24H0z" fill="none" /><g fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" stroke-width="2"><path d="M5 4h11l3 3v13H5z" /><path d="M9 9h6m-6 4h6m-6 4h3" /></g></svg>`))

	Monitor = ui.MustParseSVG([]byte(`<svg width="1em" height="1em" viewBox="0 0 24 24"><path d="M0 0h24v24H0z" fill="none" /><g fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" stroke-width="2"><rect x="4" y="4" width="16" height="12" rx="1" /><path d="M7 20h10m-5-4v4" /></g></svg>`))

	Left = ui.MustParseSVG([]byte(`
		<svg width="1em" height="1em" viewBox="0 0 24 24">
			<path d="M0 0h24v24H0z" fill="none" />
			<path fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="m11 7l-5 5l5 5m6-10l-5 5l5 5" />
		</svg>
	`))

	Right = ui.MustParseSVG([]byte(`
		<svg xmlns="http://www.w3.org/2000/svg" width="1em" height="1em" viewBox="0 0 24 24">
			<path d="M0 0h24v24H0z" fill="none" />
			<path fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="m7 7l5 5l-5 5m6-10l5 5l-5 5" />
		</svg>
	`))

	Globe = ui.MustParseSVG([]byte(`
	<svg width="1em" height="1em" viewBox="0 0 24 24">
		<path d="M0 0h24v24H0z" fill="none" />
		<g fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" stroke-width="2">
			<circle cx="12" cy="12" r="9" />
			<path d="M3 12h18M12 3c2.5 2.6 3.8 5.7 3.8 9S14.5 18.4 12 21c-2.5-2.6-3.8-5.7-3.8-9S9.5 5.6 12 3" />
		</g>
	</svg>
	`))

	LetterA = ui.MustParseSVG([]byte(`
		<svg width="1em" height="1em" viewBox="0 0 24 24">
			<path d="M0 0h24v24H0z" fill="none" />
			<g fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" stroke-width="2">
				<path d="M6 20 12 4l6 16M9 14h6" />
			</g>
		</svg>
	`))

	// Records 是“记录模式”的图标：一叠写满的纸。
	Records = ui.MustParseSVG([]byte(`
		<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
			<path d="M4 5.5A2.5 2.5 0 0 1 6.5 3H19v15H6.5A2.5 2.5 0 0 0 4 20.5z"/>
			<path d="M8 7.5h7M8 11h7M8 14.5h4"/>
		</svg>
	`))

	// Documents 是“文稿模式”的图标：一页文档。
	Documents = ui.MustParseSVG([]byte(`
		<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
			<path d="M6 3h8l4 4v14H6z"/>
			<path d="M14 3v4h4"/>
			<path d="M9 12h6M9 16h6"/>
		</svg>
	`))

	// Journal 是随笔的图标：一支羽毛笔。
	Journal = ui.MustParseSVG([]byte(`
		<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
			<path d="M20 4c-6 1-10 4.5-11.5 9.5L6 20l6.5-2.5C17.5 16 20 11 20 4z"/>
			<path d="M6 20 14 12"/>
		</svg>
	`))

	// Todo 是待办的图标：带对勾的清单。
	Todo = ui.MustParseSVG([]byte(`
		<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
			<path d="M4 6.5 5.5 8 8 5"/>
			<path d="M4 13l1.5 1.5L8 11.5"/>
			<path d="M11 7h9M11 13.5h9M11 20h9"/>
			<path d="M4 19.5h.01"/>
		</svg>
	`))

	// Folder 是文件夹图标。
	Folder = ui.MustParseSVG([]byte(`
		<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
			<path d="M3 6.5A1.5 1.5 0 0 1 4.5 5h4l2 2.5h8A1.5 1.5 0 0 1 20 9v9.5A1.5 1.5 0 0 1 18.5 20h-14A1.5 1.5 0 0 1 3 18.5z"/>
		</svg>
	`))

	// FolderOpen 是打开的文件夹图标。
	FolderOpen = ui.MustParseSVG([]byte(`
		<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
			<path d="M3 8.5V6.5A1.5 1.5 0 0 1 4.5 5h4l2 2.5h6A1.5 1.5 0 0 1 18 9v1"/>
			<path d="M3.5 10.5h17L19 19.5H3z"/>
		</svg>
	`))

	// FileText 是 Markdown 文件图标：一页带折角的纸。
	FileText = ui.MustParseSVG([]byte(`
		<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
			<path d="M7 3h7l4 4v14H7z"/>
			<path d="M14 3v4h4"/>
			<path d="M10 12h4M10 15.5h4"/>
		</svg>
	`))

	// FilePlus 是新建文件的图标。
	FilePlus = ui.MustParseSVG([]byte(`
		<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
			<path d="M7 3h7l4 4v14H7z"/>
			<path d="M14 3v4h4"/>
			<path d="M12 11v6M9 14h6"/>
		</svg>
	`))

	// FolderPlus 是新建仓库 / 添加文件夹的图标。
	FolderPlus = ui.MustParseSVG([]byte(`
		<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
			<path d="M3 6.5A1.5 1.5 0 0 1 4.5 5h4l2 2.5h8A1.5 1.5 0 0 1 20 9v9.5A1.5 1.5 0 0 1 18.5 20h-14A1.5 1.5 0 0 1 3 18.5z"/>
			<path d="M12 11.5v5M9.5 14h5"/>
		</svg>
	`))

	// Link 是链接图标。
	Link = ui.MustParseSVG([]byte(`
		<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
			<path d="M10 14a4 4 0 0 0 5.7 0l2.8-2.8a4 4 0 0 0-5.7-5.7L11.5 6.8"/>
			<path d="M14 10a4 4 0 0 0-5.7 0l-2.8 2.8a4 4 0 0 0 5.7 5.7l1.3-1.3"/>
		</svg>
	`))

	// Eye 是阅读视图的图标。
	Eye = ui.MustParseSVG([]byte(`
		<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
			<path d="M2.5 12S6 5.5 12 5.5 21.5 12 21.5 12 18 18.5 12 18.5 2.5 12 2.5 12z"/>
			<path d="M12 15a3 3 0 1 0 0-6 3 3 0 0 0 0 6z"/>
		</svg>
	`))

	// Code 是源码视图的图标。
	Code = ui.MustParseSVG([]byte(`
		<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
			<path d="m8 8-4.5 4L8 16"/>
			<path d="m16 8 4.5 4L16 16"/>
		</svg>
	`))

	// Save 是保存图标。
	Save = ui.MustParseSVG([]byte(`
		<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
			<path d="M5 3h11l3 3v15H5z"/>
			<path d="M8 3v6h7V3M8 21v-7h8v7"/>
		</svg>
	`))

	// Refresh 是刷新图标。
	Refresh = ui.MustParseSVG([]byte(`
		<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
			<path d="M20 5v5h-5"/>
			<path d="M19.5 10a8 8 0 1 0 .5 4"/>
		</svg>
	`))

	// ChevronRight 是向右的折叠箭头。
	ChevronRight = ui.MustParseSVG([]byte(`
		<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
			<path d="m9.5 6 6 6-6 6"/>
		</svg>
	`))

	// Flag 是待办重要级的旗帜图标。
	Flag = ui.MustParseSVG([]byte(`
		<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
			<path d="M6 21V4"/>
			<path d="M6 4.5h11.5L15 9.5l2.5 5H6z"/>
		</svg>
	`))

	// ArrowUp 是上移 / 高优先级的箭头。
	ArrowUp = ui.MustParseSVG([]byte(`
		<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
			<path d="M12 19V5"/>
			<path d="m6 11 6-6 6 6"/>
		</svg>
	`))

	// ArrowLeft 是返回图标。
	ArrowLeft = ui.MustParseSVG([]byte(`
		<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
			<path d="M19 12H5"/>
			<path d="m11 6-6 6 6 6"/>
		</svg>
	`))

	// ExternalLink 是在外部打开 / 在文件夹中显示的图标。
	ExternalLink = ui.MustParseSVG([]byte(`
		<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
			<path d="M14 4h6v6"/>
			<path d="m20 4-9 9"/>
			<path d="M19 13.5V19a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1V6a1 1 0 0 1 1-1h5.5"/>
		</svg>
	`))

	// Check 是对勾图标。
	Check = ui.MustParseSVG([]byte(`
		<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
			<path d="m5 12.5 4.5 4.5L19 7"/>
		</svg>
	`))

	// MoreHorizontal 是“更多”图标。
	MoreHorizontal = ui.MustParseSVG([]byte(`
		<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
			<path d="M6 12h.01M12 12h.01M18 12h.01"/>
		</svg>
	`))

	// Vault 是文稿仓库的图标：一个书架。
	Vault = ui.MustParseSVG([]byte(`
		<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
			<path d="M4 4h16v16H4z"/>
			<path d="M9 4v16"/>
			<path d="M12.5 8h4M12.5 12h4M12.5 16h4"/>
		</svg>
	`))

	IconSVG = ui.MustParseSVG([]byte(`
		<svg width="100%" height="100%" viewBox="0 0 256 256" version="1.1" xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" xml:space="preserve" xmlns:affinity="https://www.affinity.studio/" style="fill-rule:evenodd;clip-rule:evenodd;stroke-linecap:round;stroke-linejoin:round;stroke-miterlimit:1.5;">
			<g transform="matrix(0.924682,0,0,0.924682,6.317782,0.823411)">
				<path d="M222.608,209.979C222.608,209.979 202.826,231.492 181.288,231.492C159.749,231.492 145.837,209.979 121.743,209.979C97.649,209.979 79.096,226.912 66.854,230.651C65.296,231.126 63.429,231.374 61.408,231.459C55.52,231.716 49.782,229.557 45.524,225.481C41.267,221.405 38.859,215.766 38.859,209.872C38.845,175.321 38.845,101.795 38.845,65.201C38.845,53.26 48.525,43.579 60.466,43.579C96.143,43.579 166.942,43.579 202.659,43.579C208.41,43.579 213.925,45.864 217.991,49.93C222.058,53.996 224.342,59.512 224.342,65.262C224.342,100.34 224.342,165.647 224.342,165.647" style="fill:none;stroke:currentColor;stroke-width:19.47px;"/>
			</g>
			<g transform="matrix(0.924682,0,0,0.924682,8.155029,17.213848)">
				<path d="M83.791,84.931L175.422,84.931" style="fill:none;stroke:currentColor;stroke-width:19.47px;"/>
			</g>
			<g transform="matrix(0.924682,0,0,0.924682,8.155029,60.928717)">
				<path d="M83.791,84.931L175.422,84.931" style="fill:none;stroke:currentColor;stroke-width:19.47px;"/>
			</g>
		</svg>
	`))
)
