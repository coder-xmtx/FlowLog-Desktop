package settings

import "testing"

// TestDefault 覆盖新装默认设置：深色、简体中文、引导未完成、自动备份开启并保留 14 份。
func TestDefault(t *testing.T) {
	got := Default()
	if got.Theme != ThemeDark {
		t.Fatalf("Default().Theme = %q，想要 %q", got.Theme, ThemeDark)
	}
	if got.Language != LanguageChinese {
		t.Fatalf("Default().Language = %q，想要 %q", got.Language, LanguageChinese)
	}
	if got.OnboardingDone {
		t.Fatal("Default().OnboardingDone 应为 false")
	}
	if !got.AutoBackup {
		t.Fatal("Default().AutoBackup 应为 true")
	}
	if got.BackupKeep != DefaultBackupKeep {
		t.Fatalf("Default().BackupKeep = %d，想要 %d", got.BackupKeep, DefaultBackupKeep)
	}
	if got.DisplayName != "" {
		t.Fatalf("Default().DisplayName = %q，想要空字符串", got.DisplayName)
	}
}

// TestNormalize 覆盖越界与无法识别的字段如何收敛到合法状态。
func TestNormalize(t *testing.T) {
	cases := []struct {
		name   string
		input  Settings
		wanted Settings
	}{
		{
			name:   "未知主题回落到深色",
			input:  Settings{Theme: "sepia", Language: LanguageEnglish, BackupKeep: 20},
			wanted: Settings{Theme: ThemeDark, Language: LanguageEnglish, BackupKeep: 20},
		},
		{
			name:   "未知语言回落到简体中文",
			input:  Settings{Theme: ThemeLight, Language: "fr", BackupKeep: 20},
			wanted: Settings{Theme: ThemeLight, Language: LanguageChinese, BackupKeep: 20},
		},
		{
			name:   "保留份数为零回落默认值",
			input:  Settings{Theme: ThemeSystem, Language: LanguageChinese, BackupKeep: 0},
			wanted: Settings{Theme: ThemeSystem, Language: LanguageChinese, BackupKeep: DefaultBackupKeep},
		},
		{
			name:   "保留份数为负回落默认值",
			input:  Settings{Theme: ThemeDark, Language: LanguageChinese, BackupKeep: -5},
			wanted: Settings{Theme: ThemeDark, Language: LanguageChinese, BackupKeep: DefaultBackupKeep},
		},
		{
			name:   "保留份数低于下限夹到 3",
			input:  Settings{Theme: ThemeDark, Language: LanguageChinese, BackupKeep: 1},
			wanted: Settings{Theme: ThemeDark, Language: LanguageChinese, BackupKeep: BackupKeepMin},
		},
		{
			name:   "保留份数高于上限夹到 60",
			input:  Settings{Theme: ThemeDark, Language: LanguageChinese, BackupKeep: 999},
			wanted: Settings{Theme: ThemeDark, Language: LanguageChinese, BackupKeep: BackupKeepMax},
		},
		{
			name: "合法设置保持不变",
			input: Settings{
				DisplayName:    "小明",
				Theme:          ThemeLight,
				Language:       LanguageEnglish,
				OnboardingDone: true,
				AutoBackup:     false,
				BackupKeep:     30,
			},
			wanted: Settings{
				DisplayName:    "小明",
				Theme:          ThemeLight,
				Language:       LanguageEnglish,
				OnboardingDone: true,
				AutoBackup:     false,
				BackupKeep:     30,
			},
		},
		{
			name:   "空主题与空语言都有默认值",
			input:  Settings{},
			wanted: Settings{Theme: ThemeDark, Language: LanguageChinese, BackupKeep: DefaultBackupKeep},
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			got := Normalize(testCase.input)
			if got != testCase.wanted {
				t.Fatalf("Normalize(%+v) = %+v，想要 %+v", testCase.input, got, testCase.wanted)
			}
		})
	}
}

// TestParseTheme 覆盖合法主题与未知字符串的回落。
func TestParseTheme(t *testing.T) {
	cases := []struct {
		input string
		want  Theme
	}{
		{input: "dark", want: ThemeDark},
		{input: "light", want: ThemeLight},
		{input: "system", want: ThemeSystem},
		{input: "", want: ThemeDark},
		{input: "Sepia", want: ThemeDark},
		{input: "LIGHT", want: ThemeDark},
	}

	for _, testCase := range cases {
		t.Run(testCase.input, func(t *testing.T) {
			if got := ParseTheme(testCase.input); got != testCase.want {
				t.Fatalf("ParseTheme(%q) = %q，想要 %q", testCase.input, got, testCase.want)
			}
		})
	}
}

// TestParseLanguage 覆盖合法语言、英文变体与未知字符串的回落。
func TestParseLanguage(t *testing.T) {
	cases := []struct {
		input string
		want  Language
	}{
		{input: "zh-Hans", want: LanguageChinese},
		{input: "en", want: LanguageEnglish},
		{input: "en-US", want: LanguageEnglish},
		{input: "en_GB", want: LanguageEnglish},
		{input: "zh-Hant", want: LanguageChinese},
		{input: "", want: LanguageChinese},
		{input: "fr", want: LanguageChinese},
	}

	for _, testCase := range cases {
		t.Run(testCase.input, func(t *testing.T) {
			if got := ParseLanguage(testCase.input); got != testCase.want {
				t.Fatalf("ParseLanguage(%q) = %q，想要 %q", testCase.input, got, testCase.want)
			}
		})
	}
}

// TestValid 覆盖主题与语言的合法取值判断。
func TestValid(t *testing.T) {
	themes := []Theme{ThemeDark, ThemeLight, ThemeSystem}
	for _, theme := range themes {
		if !theme.Valid() {
			t.Fatalf("Theme(%q).Valid() = false，想要 true", theme)
		}
	}
	if Theme("sepia").Valid() {
		t.Fatal(`Theme("sepia").Valid() = true，想要 false`)
	}

	languages := []Language{LanguageChinese, LanguageEnglish}
	for _, language := range languages {
		if !language.Valid() {
			t.Fatalf("Language(%q).Valid() = false，想要 true", language)
		}
	}
	if Language("fr").Valid() {
		t.Fatal(`Language("fr").Valid() = true，想要 false`)
	}
}

// TestNormalizeBackupKeep 覆盖保留份数的边界：0 与负数取默认值，其余夹在 3..60。
func TestNormalizeBackupKeep(t *testing.T) {
	cases := []struct {
		input int
		want  int
	}{
		{input: 0, want: DefaultBackupKeep},
		{input: -1, want: DefaultBackupKeep},
		{input: 1, want: BackupKeepMin},
		{input: BackupKeepMin - 1, want: BackupKeepMin},
		{input: BackupKeepMin, want: BackupKeepMin},
		{input: 14, want: 14},
		{input: BackupKeepMax, want: BackupKeepMax},
		{input: BackupKeepMax + 1, want: BackupKeepMax},
	}

	for _, testCase := range cases {
		if got := NormalizeBackupKeep(testCase.input); got != testCase.want {
			t.Fatalf("NormalizeBackupKeep(%d) = %d，想要 %d", testCase.input, got, testCase.want)
		}
	}
}
