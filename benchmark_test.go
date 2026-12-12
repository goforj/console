package console

import (
	"io"
	"strconv"
	"strings"
	"testing"
)

// BenchmarkServiceTable measures layout cost for a long list of services.
func BenchmarkServiceTable(b *testing.B) {
	c := New(Config{Color: ColorNever, Characters: Unicode, Width: 80})
	rows := make([][]string, 1000)
	for i := range rows {
		rows[i] = []string{"worker-" + strconv.Itoa(i), "running", "us-east-1", "12ms"}
	}
	headers := []string{"Service", "State", "Region", "Latency"}
	b.ReportAllocs()
	for b.Loop() {
		c.RenderTable(headers, rows)
	}
}

// BenchmarkUnicodeWrap measures wrapping when formatting spans several grapheme clusters.
func BenchmarkUnicodeWrap(b *testing.B) {
	label := strings.Repeat(ColorGreen+"部署完了"+ColorReset+" 👩🏽‍💻 cafe\u0301 ", 32)
	b.ReportAllocs()
	for b.Loop() {
		Wrap(label, 40)
	}
}

// BenchmarkProgressUpdates separates the cost of live redraws from redirected output.
func BenchmarkProgressUpdates(b *testing.B) {
	for _, live := range []bool{false, true} {
		b.Run("live="+strconv.FormatBool(live), func(b *testing.B) {
			c := New(Config{Stdout: discardTerminal{io.Discard}, Width: 80, Color: ColorNever,
				IsTerminal: func(int) bool { return live }, AnimationsEnabled: &live})
			p := c.Progress(1000, "Download files")
			if err := p.Start(); err != nil {
				b.Fatal(err)
			}
			defer p.Stop()
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				p.Set(i % 1001)
				i++
			}
		})
	}
}

// discardTerminal exposes a synthetic descriptor without retaining benchmark frames.
type discardTerminal struct{ io.Writer }

// Fd lets the injected terminal detector select the live path.
func (discardTerminal) Fd() uintptr { return 99 }
