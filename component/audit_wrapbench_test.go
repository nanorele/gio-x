package component

import (
	"strings"
	"testing"

	"github.com/nanorele/gio/font/gofont"
	"github.com/nanorele/gio/io/system"
	"github.com/nanorele/gio/op"
	"github.com/nanorele/gio/text"
	"github.com/nanorele/gio/unit"
)

func auditBenchGlyphs(b *testing.B) []WrapGlyph {
	b.Helper()
	shaper := text.NewShaper(text.NoSystemFonts(), text.WithCollection(gofont.Collection()))
	fnt := gofont.Collection()[0].Font
	gtx := auditGtx(new(op.Ops), system.LTR)
	chunk := []byte(strings.Repeat("abcdefghij0123456789", (32<<10)/20))
	return ShapeChunkForWrap(shaper, fnt, unit.Sp(13), gtx, chunk, 600)
}

func BenchmarkAuditCaretXYNew(b *testing.B) {
	gl := auditBenchGlyphs(b)
	off := 32 << 10
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		CaretXYInWrap(gl, off-1)
	}
}

func BenchmarkAuditCaretXYRef(b *testing.B) {
	gl := auditBenchGlyphs(b)
	off := 32 << 10
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		refCaretXYInWrap(gl, off-1)
	}
}

func BenchmarkAuditByteOffNew(b *testing.B) {
	gl := auditBenchGlyphs(b)
	last := WrapMaxLine(gl)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ByteOffInWrap(gl, 590, last)
	}
}

func BenchmarkAuditByteOffRef(b *testing.B) {
	gl := auditBenchGlyphs(b)
	last := WrapMaxLine(gl)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		refByteOffInWrap(gl, 590, last)
	}
}

func BenchmarkAuditLineStartsNew(b *testing.B) {
	gl := auditBenchGlyphs(b)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		WrapLineStarts(gl)
	}
}

func BenchmarkAuditLineStartsRef(b *testing.B) {
	gl := auditBenchGlyphs(b)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		refWrapLineStarts(gl)
	}
}

func BenchmarkAuditLineStartsInto(b *testing.B) {
	gl := auditBenchGlyphs(b)
	buf := make([]int, 0, 4096)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf = WrapLineStartsInto(buf, gl)
	}
}
