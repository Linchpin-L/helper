package helper

import (
	"bytes"
	"database/sql/driver"
	"encoding/json"
	"math"
	"strconv"
	"testing"
	"time"
)

func Test_unstableInt(t *testing.T) {
	tests := []struct {
		name    string
		in      []byte
		out     int
		wantErr bool
	}{
		{"1", []byte(`"1"`), 1, false},
		{"2", []byte(`""`), 0, false},
		{"3", []byte(`"9223372036854775807"`), math.MaxInt, false},
		{"4", []byte(`"-9223372036854775808"`), math.MinInt, false},
		{"5", []byte(`"0"`), 0, false},
		{"6", []byte(`"9.9"`), 9, false}, // 浮点字符串按截断处理
		{"7", []byte(`"`), 0, true},
		{"8", []byte(`3`), 3, false},        // 裸数字
		{"9", []byte(`-3`), -3, false},      // 裸负数
		{"10", []byte(`3.0`), 3, false},     // 裸浮点
		{"11", []byte(`"-3.9"`), -3, false}, // 向零截断
		{"12", []byte(`null`), 0, false},
		{"13", []byte(`"null"`), 0, false},
		{"14", []byte(` `), 0, false},      // 空白输入
		{"15", []byte(`"abc"`), 0, true},   // 非数字字符串
		{"16", []byte(`"NaN"`), 0, true},   // NaN 不合法
		{"17", []byte(`"Inf"`), 0, true},   // Inf 不合法
		{"18", []byte(`"1e999"`), 0, true}, // 溢出
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			temp := new(UnstableInt)
			if err := temp.UnmarshalJSON(tt.in); (err != nil) != tt.wantErr {
				t.Errorf("unstableInt.UnmarshalJSON() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.out != int(*temp) {
				t.Errorf("unstableInt.UnmarshalJSON() = %v, want %v", *temp, tt.out)
			}
			out, err := temp.MarshalJSON()
			if err != nil {
				t.Errorf("unstableInt.MarshalJSON() = %v, want %v", out, tt.out)
			}
			if !bytes.Equal(out, []byte(strconv.Itoa(tt.out))) {
				t.Errorf("unstableInt.MarshalJSON() = %v, want %v", out, tt.in)
			}
		})
	}

	type f struct {
		in  []byte
		out []byte
	}
	tests2 := []f{
		{[]byte(`{"A":"1"}`), []byte(`{"A":1}`)},
		{[]byte(`{"A":""}`), []byte(`{"A":0}`)},
		{[]byte(`{}`), []byte(`{"A":null}`)},
		{[]byte(`{"A":"9223372036854775807"}`), []byte(`{"A":9223372036854775807}`)},
		{[]byte(`{"A":"-1"}`), []byte(`{"A":-1}`)},
		{[]byte(`{"A":3}`), []byte(`{"A":3}`)},
		{[]byte(`{"A":3.0}`), []byte(`{"A":3}`)},
		{[]byte(`{"A":null}`), []byte(`{"A":null}`)},
	}
	for _, tt := range tests2 {
		t.Run(string(tt.in), func(t *testing.T) {
			plain, plains := tt.in, tt.out
			var s struct {
				A *UnstableInt
			}
			// fmt.Println(1, s.A)
			err := json.Unmarshal(plain, &s)
			if err != nil {
				t.Errorf("unstableInt.UnmarshalJSON() error = %v", err)
			}
			// fmt.Println(2, s.A)

			b, err := json.Marshal(s)
			if err != nil {
				t.Errorf("unstableInt.MarshalJSON() error = %v", err)
			}
			if !bytes.Equal(b, plains) {
				t.Errorf("unstableInt.MarshalJSON() = %v, want %v", b, plains)
			}
		})
	}
}

func Test_UnstableFloat(t *testing.T) {
	tests := []struct {
		name    string
		in      []byte
		out     float64
		wantErr bool
	}{
		{"1", []byte(`"1.0"`), 1, false},
		{"2", []byte(`""`), 0, false},
		{"3", []byte(`"1.79769e+308"`), 1.79769e+308, false},
		{"5", []byte(`"0.0"`), 0, false},
		{"6", []byte(`"9.99"`), 9.99, false},
		{"7", []byte(`"`), 0, true},
		{"8", []byte(`2.5`), 2.5, false},   // 裸数字
		{"9", []byte(`-2.5`), -2.5, false}, // 裸负数
		{"10", []byte(`null`), 0, false},
		{"11", []byte(`"null"`), 0, false},
		{"12", []byte(` `), 0, false},    // 空白输入
		{"13", []byte(`"abc"`), 0, true}, // 非数字字符串
		{"14", []byte(`"NaN"`), 0, true}, // NaN 不合法
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			temp := new(UnstableFloat)
			if err := temp.UnmarshalJSON(tt.in); (err != nil) != tt.wantErr {
				t.Errorf("UnstableFloat.UnmarshalJSON() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.out != float64(*temp) {
				t.Errorf("UnstableFloat.UnmarshalJSON() = %v, want %v", *temp, tt.out)
			}
			out, err := temp.MarshalJSON()
			if err != nil {
				t.Errorf("UnstableFloat.MarshalJSON() = %v, want %v", out, tt.out)
			}
			if !bytes.Equal(out, []byte(strconv.FormatFloat(tt.out, 'f', -1, 64))) {
				t.Errorf("UnstableFloat.MarshalJSON() = %v, want %v", out, tt.in)
			}
		})
	}

	type f struct {
		in  []byte
		out []byte
	}
	tests2 := []f{
		{[]byte(`{"A":"1.1"}`), []byte(`{"A":1.1}`)},
		{[]byte(`{"A":""}`), []byte(`{"A":0}`)},
		{[]byte(`{}`), []byte(`{"A":null}`)},
		{[]byte(`{"A":"922.22"}`), []byte(`{"A":922.22}`)},
		{[]byte(`{"A":"-10.0"}`), []byte(`{"A":-10}`)},
		{[]byte(`{"A":2.5}`), []byte(`{"A":2.5}`)},
		{[]byte(`{"A":null}`), []byte(`{"A":null}`)},
	}
	for _, tt := range tests2 {
		t.Run(string(tt.in), func(t *testing.T) {
			plain, plains := tt.in, tt.out
			var s struct {
				A *UnstableFloat
			}
			// fmt.Println(1, s.A)
			err := json.Unmarshal(plain, &s)
			if err != nil {
				t.Errorf("UnstableFloat.UnmarshalJSON() error = %v", err)
			}
			// fmt.Println(2, s.A)

			b, err := json.Marshal(s)
			if err != nil {
				t.Errorf("UnstableFloat.MarshalJSON() error = %v", err)
			}
			if !bytes.Equal(b, plains) {
				t.Errorf("UnstableFloat.MarshalJSON() = %s, want %s", string(b), string(plains))
			}
		})
	}
}

// 解析 null 时应清零，避免复用变量时残留旧值
func Test_UnstableValue_resetOnReuse(t *testing.T) {
	i := UnstableInt(42)
	if err := i.UnmarshalJSON([]byte(`null`)); err != nil || i != 0 {
		t.Fatalf("UnstableInt reset: err=%v value=%v", err, i)
	}

	f := UnstableFloat(42)
	if err := f.UnmarshalJSON([]byte(`null`)); err != nil || f != 0 {
		t.Fatalf("UnstableFloat reset: err=%v value=%v", err, f)
	}

	s := UnstableString("old")
	if err := s.UnmarshalJSON([]byte(`null`)); err != nil || s != "" {
		t.Fatalf("UnstableString reset: err=%v value=%q", err, s)
	}
}

// NaN / Inf 不是合法 JSON，应序列化为 null
func Test_UnstableFloat_marshalSpecial(t *testing.T) {
	for _, v := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		b, err := json.Marshal(UnstableFloat(v))
		if err != nil {
			t.Fatalf("json.Marshal(%v) error = %v", v, err)
		}
		if string(b) != "null" {
			t.Errorf("json.Marshal(%v) = %s, want null", v, b)
		}
	}
}

func Test_UnstableString(t *testing.T) {
	tests := []struct {
		name    string
		in      []byte
		out     string
		wantErr bool
	}{
		{"字符串", []byte(`"abc"`), "abc", false},
		{"数字字面量", []byte(`95.65`), "95.65", false},
		{"整数字面量", []byte(`42`), "42", false},
		{"负数", []byte(`-1.5`), "-1.5", false},
		{"空字符串", []byte(`""`), "", false},
		{"null", []byte(`null`), "", false},
		{"字符串null", []byte(`"null"`), "", false},
		{"空白", []byte(` `), "", false},
		{"转义字符", []byte(`"a\"b\n"`), "a\"b\n", false},
		{"未闭合字符串", []byte(`"`), "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var s UnstableString
			err := s.UnmarshalJSON(tt.in)
			if (err != nil) != tt.wantErr {
				t.Fatalf("UnstableString.UnmarshalJSON() error = %v, wantErr %v", err, tt.wantErr)
			}
			if string(s) != tt.out {
				t.Fatalf("UnstableString.UnmarshalJSON() = %q, want %q", s, tt.out)
			}
		})
	}
}

func Test_UnstableString_MarshalJSON(t *testing.T) {
	tests := []struct {
		name string
		in   UnstableString
		out  string
	}{
		{"普通值", UnstableString("abc"), `"abc"`},
		{"数字文本", UnstableString("95.65"), `"95.65"`},
		{"空值", UnstableString(""), `null`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, err := tt.in.MarshalJSON()
			if err != nil {
				t.Fatalf("UnstableString.MarshalJSON() error = %v", err)
			}
			if string(b) != tt.out {
				t.Fatalf("UnstableString.MarshalJSON() = %s, want %s", b, tt.out)
			}
		})
	}
}

// 结构体往返：数字形式保留原始字面量，输出为字符串
func Test_UnstableString_structRoundTrip(t *testing.T) {
	tests := []struct {
		in  []byte
		out []byte
	}{
		{[]byte(`{"A":"x"}`), []byte(`{"A":"x"}`)},
		{[]byte(`{"A":95.65}`), []byte(`{"A":"95.65"}`)},
		{[]byte(`{"A":null}`), []byte(`{"A":null}`)},
		{[]byte(`{}`), []byte(`{"A":null}`)},
	}
	for _, tt := range tests {
		t.Run(string(tt.in), func(t *testing.T) {
			var s struct {
				A *UnstableString
			}
			if err := json.Unmarshal(tt.in, &s); err != nil {
				t.Fatalf("json.Unmarshal() error = %v", err)
			}
			b, err := json.Marshal(s)
			if err != nil {
				t.Fatalf("json.Marshal() error = %v", err)
			}
			if !bytes.Equal(b, tt.out) {
				t.Fatalf("round trip = %s, want %s", b, tt.out)
			}
		})
	}
}

// 测试 MarshalJSON 方法
func TestDate_MarshalJSON(t *testing.T) {
	tests := []struct {
		name     string
		date     Date
		expected string
		wantErr  bool
	}{
		{
			name:     "正常日期",
			date:     Date(time.Date(2023, 12, 25, 0, 0, 0, 0, time.UTC)),
			expected: `"2023-12-25"`,
			wantErr:  false,
		},
		{
			name:     "零值时间",
			date:     Date(time.Time{}),
			expected: `"0001-01-01"`,
			wantErr:  false,
		},
		{
			name:     "闰年日期",
			date:     Date(time.Date(2024, 2, 29, 0, 0, 0, 0, time.UTC)),
			expected: `"2024-02-29"`,
			wantErr:  false,
		},
		{
			name:     "LOCAL时间",
			date:     Date(time.Date(2024, 1, 1, 1, 1, 0, 0, time.Local)),
			expected: `"2024-01-01"`,
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.date.MarshalJSON()
			if (err != nil) != tt.wantErr {
				t.Errorf("MarshalJSON() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if string(got) != tt.expected {
				t.Errorf("MarshalJSON() got = %s, want %s", got, tt.expected)
			}
		})
	}
}

// 测试 UnmarshalJSON 方法
func TestDate_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name     string
		jsonStr  string
		expected Date
		wantErr  bool
	}{
		{
			name:     "正常日期解析",
			jsonStr:  `"2023-12-25"`,
			expected: NewDate(2023, time.December, 25),
			wantErr:  false,
		},
		{
			name:     "无效日期格式",
			jsonStr:  `"2023-13-45"`,
			expected: Date{},
			wantErr:  true,
		},
		{
			name:     "空字符串",
			jsonStr:  `""`,
			expected: Date{},
			wantErr:  true,
		},
		{
			name:     "非字符串类型",
			jsonStr:  `12345`,
			expected: Date{},
			wantErr:  true,
		},
		{
			name:     "null值",
			jsonStr:  `null`,
			expected: Date{},
			wantErr:  false, // JSON null 会解析为零值
		},
		{
			name:     "带时间的日期字符串",
			jsonStr:  `"2023-12-25T15:04:05Z"`,
			expected: Date{},
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var d Date
			err := d.UnmarshalJSON([]byte(tt.jsonStr))

			if (err != nil) != tt.wantErr {
				t.Errorf("UnmarshalJSON() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				// 比较时间部分（忽略时区差异）
				expectedTime := time.Time(tt.expected)
				actualTime := time.Time(d)

				if !expectedTime.Equal(actualTime) {
					t.Errorf("UnmarshalJSON() got = %v, want %v",
						actualTime.Format("2006-01-02"),
						expectedTime.Format("2006-01-02"))
				}
			}
		})
	}
}

// 测试 Value 方法（用于数据库写入）
func TestDate_Value(t *testing.T) {
	tests := []struct {
		name     string
		date     Date
		expected driver.Value
		wantErr  bool
	}{
		{
			name:     "正常日期",
			date:     NewDate(2023, time.December, 25),
			expected: "2023-12-25",
			wantErr:  false,
		},
		{
			name:     "零值日期",
			date:     Date{},
			expected: "0001-01-01",
			wantErr:  false,
		},
		{
			name:     "内部不是零点也应按日期输出",
			date:     Date(time.Date(2025, time.December, 1, 23, 33, 33, 0, time.UTC)),
			expected: "2025-12-01",
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.date.Value()

			if (err != nil) != tt.wantErr {
				t.Fatalf("Value() error = %v, wantErr %v", err, tt.wantErr)
			}

			if got != tt.expected {
				t.Fatalf("Value() = %#v, want %#v", got, tt.expected)
			}
		})
	}
}

// 测试 Scan 方法（用于数据库读取）
func TestDate_Scan(t *testing.T) {
	tests := []struct {
		name     string
		input    interface{}
		expected Date
		wantErr  bool
	}{
		{
			name:     "time.Time类型",
			input:    time.Date(2023, 12, 25, 0, 0, 0, 0, time.UTC),
			expected: NewDate(2023, time.December, 25),
			wantErr:  false,
		},
		{
			name:     "nil值",
			input:    nil,
			expected: Date(time.Time{}),
			wantErr:  false,
		},
		{
			name:     "字符串类型",
			input:    "2023-12-25",
			expected: NewDate(2023, time.December, 25),
			wantErr:  false,
		},
		{
			name:     "整数类型（应该出错）",
			input:    20231225,
			expected: Date{},
			wantErr:  true,
		},
		{
			name:     "[]byte类型",
			input:    []byte("2023-12-25"),
			expected: NewDate(2023, time.December, 25),
			wantErr:  false,
		},
		{
			name: "time.Time带时分秒",
			input: time.Date(
				2023,
				time.December,
				25,
				18,
				30,
				45,
				123,
				time.Local,
			),
			expected: NewDate(2023, time.December, 25),
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var d Date
			err := d.Scan(tt.input)

			if (err != nil) != tt.wantErr {
				t.Errorf("Scan() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				expectedTime := time.Time(tt.expected)
				actualTime := time.Time(d)

				if !expectedTime.Equal(actualTime) {
					t.Fatalf("got %v, want %v", actualTime, expectedTime)
				}

				if actualTime.Location() != time.UTC {
					t.Fatalf("location = %v, want UTC", actualTime.Location())
				}

				if actualTime.Hour() != 0 ||
					actualTime.Minute() != 0 ||
					actualTime.Second() != 0 ||
					actualTime.Nanosecond() != 0 {
					t.Fatalf("Date should always be midnight")
				}
			}
		})
	}
}

// 测试 JSON 完整的序列化和反序列化
func TestDate_JSONRoundTrip(t *testing.T) {
	tests := []struct {
		name string
		date Date
	}{
		{
			name: "普通日期",
			date: NewDate(2023, time.December, 25),
		},
		{
			name: "零值日期",
			date: Date{},
		},
		{
			name: "闰年日期",
			date: NewDate(2024, time.February, 29),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := json.Marshal(tt.date)
			if err != nil {
				t.Fatalf("Marshal() error = %v", err)
			}

			var got Date
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatalf("Unmarshal() error = %v", err)
			}

			if got != tt.date {
				t.Fatalf("round trip mismatch: got=%v want=%v", got, tt.date)
			}

			// 验证 Date 的不变式
			tm := got.UTC()

			if tm.Location() != time.UTC {
				t.Fatalf("location = %v, want UTC", tm.Location())
			}

			if tm.Hour() != 0 ||
				tm.Minute() != 0 ||
				tm.Second() != 0 ||
				tm.Nanosecond() != 0 {
				t.Fatalf("Date should always be midnight")
			}
		})
	}
}

// 测试数据库值的完整往返
func TestDate_DatabaseRoundTrip(t *testing.T) {
	originalDate := Date(time.Date(2023, 12, 25, 0, 0, 0, 0, time.UTC))

	// 获取数据库值
	dbValue, err := originalDate.Value()
	if err != nil {
		t.Fatalf("Value() failed: %v", err)
	}

	// 从数据库值扫描回来
	var scannedDate Date
	err = scannedDate.Scan(dbValue)
	if err != nil {
		t.Fatalf("Scan() failed: %v", err)
	}

	// 比较
	originalTime := time.Time(originalDate).UTC()
	scannedTime := time.Time(scannedDate).UTC()

	if !originalTime.Equal(scannedTime) {
		t.Errorf("Database roundtrip mismatch: original = %v, scanned = %v",
			originalTime.Format("2006-01-02"),
			scannedTime.Format("2006-01-02"))
	}
}

func TestFormatTime(t *testing.T) {
	test2 := []struct {
		name string // description of this test case
		s    any
		want string
	}{
		{"test 1", struct {
			A DateTime
		}{DateTime(time.Date(2000, 1, 2, 15, 04, 05, 0, time.Local))}, `{"A":"2000-01-02 15:04:05"}`},
		{"test 2", struct {
			A *DateTime
		}{nil}, `{"A":null}`},
		{"test 3", DateTime(time.Date(2000, 1, 1, 1, 1, 1, 0, time.Local)), `"2000-01-01 01:01:01"`},
		{"test 4", DateTime(time.Time{}), `"0001-01-01 00:00:00"`},
	}
	for _, tt := range test2 {
		t.Run(tt.name, func(t *testing.T) {
			a, e := json.Marshal(tt.s)
			if e != nil {
				t.Errorf("json.Marshal() error = %v", e)
			}
			if string(a) != tt.want {
				t.Errorf("GetFormat() = %s, want %v", a, tt.want)
			}
		})
	}
}
