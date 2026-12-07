package helper

import (
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestIsIDCard(t *testing.T) {
	type args struct {
		idcard string
	}
	tests := []struct {
		name string
		args args
		want bool
	}{
		{name: "1", args: args{""}, want: false},
		{name: "2", args: args{"1"}, want: false},
		{name: "3", args: args{"440102198001021231"}, want: false},
		{name: "4", args: args{"440102198001021230"}, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsIDCard(tt.args.idcard); got != tt.want {
				t.Errorf("IsIDCard() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsHKIDCard(t *testing.T) {
	type args struct {
		idcard string
	}
	tests := []struct {
		name string
		args args
		want bool
	}{
		// 有效：校验码经模 11 算法验证
		{name: "single_letter", args: args{"P103265(1)"}, want: true},
		{name: "single_letter_2", args: args{"D784313(6)"}, want: true},
		{name: "check_A", args: args{"G000000(A)"}, want: true},
		{name: "double_letter", args: args{"AB123456(9)"}, want: true},
		{name: "lowercase", args: args{"a123456(3)"}, want: true},
		{name: "no_bracket", args: args{"C5555556"}, want: true},
		{name: "with_space", args: args{" A123456(3) "}, want: true},
		// 无效
		{name: "empty", args: args{""}, want: false},
		{name: "wrong_check", args: args{"A123456(7)"}, want: false},
		{name: "missing_check", args: args{"A123456"}, want: false},
		{name: "start_with_digit", args: args{"1234567(8)"}, want: false},
		{name: "three_letters", args: args{"ABC123456(7)"}, want: false},
		{name: "five_digits", args: args{"A12345(7)"}, want: false},
		{name: "invalid_check_char", args: args{"A123456(B)"}, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsHKIDCard(tt.args.idcard); got != tt.want {
				t.Errorf("IsHKIDCard(%q) = %v, want %v", tt.args.idcard, got, tt.want)
			}
		})
	}
}

func TestIsMacauIDCard(t *testing.T) {
	type args struct {
		idcard string
	}
	tests := []struct {
		name string
		args args
		want bool
	}{
		// 有效：首位 1/5/7 + 6 位数字 + 查核用数码
		{name: "prefix_1", args: args{"1234567(8)"}, want: true},
		{name: "prefix_5", args: args{"5234567(0)"}, want: true},
		{name: "prefix_7_check_A", args: args{"7234567(A)"}, want: true},
		{name: "slash_format", args: args{"1/234567/8"}, want: true},
		{name: "no_bracket", args: args{"12345678"}, want: true},
		// 无效
		{name: "empty", args: args{""}, want: false},
		{name: "bad_prefix", args: args{"2234567(8)"}, want: false},
		{name: "letter_prefix", args: args{"A234567(8)"}, want: false},
		{name: "too_few_digits", args: args{"123456(8)"}, want: false},
		{name: "too_many_digits", args: args{"12345678(8)"}, want: false},
		{name: "invalid_check_char", args: args{"1234567(B)"}, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsMacauIDCard(tt.args.idcard); got != tt.want {
				t.Errorf("IsMacauIDCard(%q) = %v, want %v", tt.args.idcard, got, tt.want)
			}
		})
	}
}

func TestZeroClock(t *testing.T) {
	a := time.Date(2023, 1, 11, 12, 12, 12, 12, time.Local)
	b := time.Date(2024, 2, 29, 23, 59, 59, 59, time.Local)
	c := time.Date(2024, 2, 29, 0, 0, 0, 12, time.Local)
	e := time.Now()

	type args struct {
		t *time.Time
	}
	tests := []struct {
		name string
		args args
		want time.Time
	}{
		{name: "1", args: args{&a}, want: time.Date(2023, 1, 11, 0, 0, 0, 0, time.Local)},
		{name: "2", args: args{&b}, want: time.Date(2024, 2, 29, 0, 0, 0, 0, time.Local)},
		{name: "3", args: args{&c}, want: time.Date(2024, 2, 29, 0, 0, 0, 0, time.Local)},
		{name: "4", args: args{nil}, want: time.Date(e.Year(), e.Month(), e.Day(), 0, 0, 0, 0, time.Local)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ZeroClock(tt.args.t); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ZeroClock() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNumToAlphabet(t *testing.T) {
	type args struct {
		num int64
	}
	tests := []struct {
		name string
		args args
		want []byte
	}{
		{"1", args{0}, []byte("0")},
		{"2", args{-0}, []byte("0")},
		{"3", args{1}, []byte("1")},
		{"4", args{-1}, []byte("-1")},
		{"6", args{10}, []byte("a")},
		{"7", args{11}, []byte("b")},
		{"8", args{61}, []byte("1p")},
		{"9", args{62}, []byte("1q")},
		{"10", args{-653543}, []byte("-e09z")},
		{"5", args{9223372036854775807}, []byte("1y2p0ij32e8e7")},
		{"11", args{-9223372036854775808}, []byte("-1y2p0ij32e8e8")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NumToAlphabet(tt.args.num); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("NumToAlphabet3() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMakeDir(t *testing.T) {
	type args struct {
		dir string
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{"1", args{"test/a"}, false},
		{"2", args{"test/a/b/c"}, false},
		{"3", args{"test/a/b/c/d.txt"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := MakeDir(tt.args.dir); (err != nil) != tt.wantErr {
				t.Errorf("MakeDir() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestMakeDirTrimFileName(t *testing.T) {
	root, err := os.Getwd()
	if err != nil {
		t.Error(err)
	}
	type args struct {
		dir string
	}
	tests := []struct {
		name     string
		args     args
		wantErr  bool
		wantPath string
	}{
		// WARNING: 测试后会删除新建的目录，测试用例请小心不要误删文件
		{"0", args{"/testasjldjfiwsersmx"}, false, "/"},
		{"1", args{root + "/testasjldjfiwsersmx/testasjldjfiwsersmx.txt"}, false, root + "/testasjldjfiwsersmx"},
		{"2", args{"test.txt"}, false, ""},
		{"3", args{"test/a"}, false, "test/a"},
		{"4", args{"test/b/b.txt"}, false, "test/b"},
		{"5", args{"test/c.txt/d.txt"}, false, "test/c.txt"},
		{"6", args{"test/d/a/l/s/dlfiejrse.m.s.pdf"}, false, "test/d/a/l/s"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			alreadyExist := IsFileExist(tt.wantPath) // 已经存在的目录不删除，避免因测试用例错误导致真实文件被删除
			// if alreadyExist {
			// 	fmt.Println("已经存在的目录 不删除")
			// }

			if err := MakeDirTrimFileName(tt.args.dir); (err != nil) != tt.wantErr {
				t.Errorf("MakeDirTrimFileName() error = %v, wantErr %v", err, tt.wantErr)
			} else {
				if tt.wantPath == "" {
					return
				}
				// 检查目录是否存在
				if !IsFileExist(tt.wantPath) {
					t.Errorf("MakeDirTrimFileName() wantPath %s, but it is not here", tt.wantPath)
				}
				// 删除测试目录。如果目录下有其他文件，该函数将会报错，可以用来检查是否错误的生成了多余的文件夹
				if !alreadyExist {
					err := os.Remove(tt.wantPath)
					if err != nil {
						t.Error(err)
					}
				}
			}
		})
	}
	err = os.RemoveAll("test")
	if err != nil {
		t.Error(err)
	}
}

func TestRemoveElementIgnoreOrder(t *testing.T) {
	type args struct {
		slice []any
		i     int
	}
	tests := []struct {
		name string
		args args
		want []any
	}{
		{"1", args{[]any{}, 1}, []any{}},
		{"2", args{nil, 1}, nil},
		{"3", args{[]any{1, 2, 3}, 1}, []any{1, 3}},
		{"4", args{[]any{1, 2, 3}, 2}, []any{1, 2}},
		{"5", args{[]any{1, 2, 3}, 3}, []any{1, 2, 3}},
		{"6", args{[]any{1, 2, 3}, -1}, []any{1, 2, 3}},
		{"7", args{[]any{"a", "b", "c"}, 1}, []any{"a", "c"}},
		{"8", args{[]any{true, false, true}, 0}, []any{true, false}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := RemoveElementIgnoreOrder(tt.args.slice, tt.args.i); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("RemoveElementWithoutOrder() = %v, want %v", got, tt.want)
			}
		})
	}
}
func TestGetFirstDayOfWeek(t *testing.T) {
	tests := []struct {
		name  string
		today time.Time
		want  time.Time
	}{
		{
			name:  "Monday",
			today: time.Date(2023, 10, 2, 12, 0, 0, 0, time.Local), // Monday
			want:  time.Date(2023, 10, 2, 0, 0, 0, 0, time.Local),
		},
		{
			name:  "Wednesday",
			today: time.Date(2023, 10, 4, 12, 0, 0, 0, time.Local), // Wednesday
			want:  time.Date(2023, 10, 2, 0, 0, 0, 0, time.Local),
		},
		{
			name:  "Sunday",
			today: time.Date(2023, 10, 8, 12, 23, 59, 59, time.Local), // Sunday
			want:  time.Date(2023, 10, 2, 0, 0, 0, 0, time.Local),
		},
		{
			name:  "Saturday",
			today: time.Date(2023, 10, 7, 12, 1, 1, 1, time.Local), // Saturday
			want:  time.Date(2023, 10, 2, 0, 0, 0, 0, time.Local),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetFirstDayOfWeek(tt.today); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetFirstDayOfWeek() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetFirstDayOfQuarter(t *testing.T) {
	type args struct {
		now time.Time
	}
	tests := []struct {
		name string
		args args
		want time.Time
	}{
		{
			name: "Q1_2",
			args: args{time.Date(2024, 2, 29, 12, 0, 0, 0, time.Local)},
			want: time.Date(2024, 1, 1, 0, 0, 0, 0, time.Local),
		},
		{
			name: "Q1_3",
			args: args{time.Date(2023, 3, 31, 23, 59, 59, 0, time.Local)},
			want: time.Date(2023, 1, 1, 0, 0, 0, 0, time.Local),
		},
		{
			name: "Q1_1",
			args: args{time.Date(2024, 1, 29, 12, 0, 0, 0, time.Local)},
			want: time.Date(2024, 1, 1, 0, 0, 0, 0, time.Local),
		},
		{
			name: "Q2_6",
			args: args{time.Date(2023, 6, 30, 23, 59, 59, 0, time.Local)},
			want: time.Date(2023, 4, 1, 0, 0, 0, 0, time.Local),
		},
		{
			name: "Q2_4",
			args: args{time.Date(2024, 4, 1, 0, 0, 0, 0, time.Local)},
			want: time.Date(2024, 4, 1, 0, 0, 0, 0, time.Local),
		},
		{
			name: "Q2_5",
			args: args{time.Date(2023, 5, 15, 10, 10, 10, 0, time.Local)},
			want: time.Date(2023, 4, 1, 0, 0, 0, 0, time.Local),
		},
		{
			name: "Q3",
			args: args{time.Date(2023, 7, 1, 0, 0, 0, 0, time.Local)},
			want: time.Date(2023, 7, 1, 0, 0, 0, 0, time.Local),
		},
		{
			name: "Q3_end",
			args: args{time.Date(2023, 9, 30, 23, 59, 59, 0, time.Local)},
			want: time.Date(2023, 7, 1, 0, 0, 0, 0, time.Local),
		},
		{
			name: "Q4",
			args: args{time.Date(2023, 10, 1, 0, 0, 0, 0, time.Local)},
			want: time.Date(2023, 10, 1, 0, 0, 0, 0, time.Local),
		},
		{
			name: "Q4_mid",
			args: args{time.Date(2023, 12, 15, 12, 0, 0, 0, time.Local)},
			want: time.Date(2023, 10, 1, 0, 0, 0, 0, time.Local),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetFirstDayOfQuarter(tt.args.now); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetFirstDayOfQuarter() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAnonymizeByOffset(t *testing.T) {
	type args struct {
		name   string
		prefix int
		suffix int
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{"1", args{"1234567890123456", 6, 4}, "123456******3456"},
		{"2", args{"1234567890123456", 0, 0}, "****************"},
		{"3", args{"1234567890123456", 0, 4}, "************3456"},
		{"4", args{"1234567", 3, 0}, "123****"},
		{"5", args{"1234", 5, 5}, "1234"},
		{"6", args{"1234567890", 9, 10}, "1234567890"},
		{"7", args{"", 0, 10}, ""},
		{"8", args{"周123", 1, 1}, "周**3"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := AnonymizeByOffset(tt.args.name, tt.args.prefix, tt.args.suffix); got != tt.want {
				t.Errorf("AnonymizeByOffset() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestReplaceInTurn(t *testing.T) {
	type args struct {
		s   string
		old string
		new []string
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{"1", args{"1234567890123456", "1234", []string{""}}, "567890123456"},
		{"2", args{"1234567890123456", "1234", []string{"1234", "5678"}}, "1234567890567856"},
		{"3", args{"1234567890123456", "1234", []string{"1234A", "5678A", "9012"}}, "1234A5678905678A56"},
		{"4", args{"1234567890123456", "1234", []string{}}, "1234567890123456"},
		{"5", args{"", "1234", []string{"1234", "5678"}}, ""},
		{"6", args{"", "", []string{}}, ""},
		{"7", args{"1234567890123456", "", []string{"a", "v", "c"}}, "1234567890123456"},
		{"8", args{"你好，我的世界你好", "你好", []string{"我很好", "你好吗？"}}, "我很好，我的世界你好吗？"},
		{"9", args{"1234567890123456", "1234", []string{"", "5678"}}, "567890567856"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ReplaceInTurn(tt.args.s, tt.args.old, tt.args.new); got != tt.want {
				t.Errorf("ReplaceInTurn() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSubStr(t *testing.T) {
	type args struct {
		s   string
		end int
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{"1", args{"你好，世界", 3}, "你好，"},
		{"2", args{"你好，世界", 0}, ""},
		{"3", args{"你好，世界", 6}, "你好，世界"},
		{"4", args{"1234567890", -1}, ""},
		{"5", args{"1234567890", 15}, "1234567890"},
		{"6", args{"", 5}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SubStr(tt.args.s, tt.args.end); got != tt.want {
				t.Errorf("SubStr() = %v, want %v", got, tt.want)
			}
		})
	}
}

// ---------- 解析器版本：要求语义完全正确 ----------
func TestExtractHtmlText(t *testing.T) {
	tests := []struct {
		name string
		html string
		want string
	}{
		{
			name: "empty input",
			html: "",
			want: "",
		},
		{
			name: "plain text without tags",
			html: "hello world",
			want: "hello world",
		},
		{
			name: "simple paragraph",
			html: "<p>Hello</p>",
			want: "Hello",
		},
		{
			name: "nested tags",
			html: "<div><span>text</span></div>",
			want: "text",
		},
		{
			name: "multiple siblings",
			html: "<h1>Title</h1><p>Paragraph</p>",
			want: "TitleParagraph",
		},
		{
			name: "self-closing tag",
			html: "line1<br/>line2",
			want: "line1line2",
		},
		{
			name: "attributes without angle bracket inside value",
			html: `<a href="/" class="link">click</a>`,
			want: "click",
		},
		{
			name: "leading and trailing whitespace preserved",
			html: "<p>  spaced  </p>",
			want: "  spaced  ",
		},
		{
			name: "mixed inline tags",
			html: "<p>This is <strong>bold</strong> and <em>italic</em></p>",
			want: "This is bold and italic",
		},
		{
			name: "list items",
			html: "<ul><li>one</li><li>two</li></ul>",
			want: "onetwo",
		},
		// ---- 以下是正则无法正确处理，但解析器必须正确的场景 ----
		{
			name: "script tag content ignored",
			html: "<p>visible</p><script>console.log('hidden')</script>",
			want: "visible",
		},
		{
			name: "style tag content ignored",
			html: "<style>body { color: red; }</style><p>text</p>",
			want: "text",
		},
		{
			name: "HTML comment ignored",
			html: "<!-- comment --><p>real</p>",
			want: "real",
		},
		{
			name: "attribute value containing angle bracket",
			html: `<a title="a > b">link</a>`,
			want: "link",
		},
		{
			name: "doctype ignored",
			html: "<!DOCTYPE html><p>content</p>",
			want: "content",
		},
		{
			name: "nested script and style inside div",
			html: "<div><script>x()</script><p>keep</p><style>h1{}</style></div>",
			want: "keep",
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			got, err := ExtractHtmlText(strings.NewReader(tt.html))
			if err != nil {
				t.Fatalf("ExtractHtmlText returned error: %v", err)
			}
			if got != tt.want {
				t.Errorf("ExtractHtmlText = %q, want %q", got, tt.want)
			}
		})
	}
}

// ---------- 正则版本：仅包含它能正确处理的输入 ----------
func TestExtractHtmlTextWithRegex(t *testing.T) {
	tests := []struct {
		name string
		html string
		want string
	}{
		{
			name: "empty input",
			html: "",
			want: "",
		},
		{
			name: "plain text without tags",
			html: "hello world",
			want: "hello world",
		},
		{
			name: "simple paragraph",
			html: "<p>Hello</p>",
			want: "Hello",
		},
		{
			name: "nested tags",
			html: "<div><span>text</span></div>",
			want: "text",
		},
		{
			name: "multiple siblings",
			html: "<h1>Title</h1><p>Paragraph</p>",
			want: "TitleParagraph",
		},
		{
			name: "self-closing tag",
			html: "line1<br/>line2",
			want: "line1line2",
		},
		{
			name: "attributes without angle bracket inside value",
			html: `<a href="/" class="link">click</a>`,
			want: "click",
		},
		{
			name: "leading and trailing whitespace preserved",
			html: "<p>  spaced  </p>",
			want: "  spaced  ",
		},
		{
			name: "mixed inline tags",
			html: "<p>This is <strong>bold</strong> and <em>italic</em></p>",
			want: "This is bold and italic",
		},
		{
			name: "list items",
			html: "<ul><li>one</li><li>two</li></ul>",
			want: "onetwo",
		},
		// 注意：没有 script、style、注释、属性值含 '>' 的用例
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			got := ExtractHtmlTextWithRegex(tt.html)
			if got != tt.want {
				t.Errorf("ExtractHtmlTextWithRegex = %q, want %q", got, tt.want)
			}
		})
	}
}

// region array

func TestIsDifference(t *testing.T) {
	tests := []struct {
		name     string
		a        []any
		b        []any
		expected bool
	}{
		{
			name:     "identical slices",
			a:        []any{1, 2, 3, 4, 5},
			b:        []any{1, 2, 3, 4, 5},
			expected: false,
		},
		{
			name:     "different elements",
			a:        []any{1, 2, 3},
			b:        []any{4, 5, 6},
			expected: true,
		},
		{
			name:     "same elements different order",
			a:        []any{1, 2, 3},
			b:        []any{3, 1, 2},
			expected: false,
		},
		{
			name:     "one slice is subset",
			a:        []any{1, 2, 3, 4},
			b:        []any{1, 2, 3},
			expected: true,
		},
		{
			name:     "duplicate elements same set",
			a:        []any{1, 1, 2, 2, 3},
			b:        []any{3, 2, 1, 2, 1},
			expected: false,
		},
		{
			name:     "duplicate elements different sets",
			a:        []any{1, 1, 2, 2, 3},
			b:        []any{1, 1, 2, 2, 4},
			expected: true,
		},
		{
			name:     "empty slices",
			a:        []any{},
			b:        []any{},
			expected: false,
		},
		{
			name:     "one empty slice",
			a:        []any{},
			b:        []any{1, 2},
			expected: true,
		},
		{
			name:     "different lengths same elements",
			a:        []any{1, 2},
			b:        []any{1, 2, 1},
			expected: false,
		},
		{
			name:     "string identical slices",
			a:        []any{"apple", "banana", "cherry"},
			b:        []any{"apple", "banana", "cherry"},
			expected: false,
		},
		{
			name:     "string different elements",
			a:        []any{"apple", "banana"},
			b:        []any{"apple", "grape"},
			expected: true,
		},
		{
			name:     "string same elements different order",
			a:        []any{"apple", "banana"},
			b:        []any{"banana", "apple"},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsDifferenceIgnoreOrder(tt.a, tt.b)
			if result != tt.expected {
				t.Errorf("HasDifferentElement(%v, %v) = %v; expected %v", tt.a, tt.b, result, tt.expected)
			}
		})
	}
}

func TestRandBytesSecure(t *testing.T) {
	const n = 64
	b, err := RandBytesSecure(n)
	if err != nil {
		t.Fatalf("RandBytesSecure(%d) 返回错误: %v", n, err)
	}
	if len(b) != n {
		t.Fatalf("RandBytesSecure(%d) 长度 = %d", n, len(b))
	}
	for _, x := range b {
		if !strings.ContainsRune(numSequence, rune(x)) {
			t.Fatalf("RandBytesSecure 产生了字符集之外的字符: %q", x)
		}
	}
	other, err := RandBytesSecure(n)
	if err != nil {
		t.Fatalf("RandBytesSecure(%d) 返回错误: %v", n, err)
	}
	if string(b) == string(other) {
		t.Fatal("RandBytesSecure 两次生成了相同结果")
	}
}
