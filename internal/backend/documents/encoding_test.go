package documents

import (
	"bytes"
	"fmt"
	"slices"
	"testing"
	"time"
)

func TestEncoding(t *testing.T) {
	raw := bytes.Repeat([]byte("weather"), 1024)
	zipped, format, err := encodeOriginal(raw, 6)
	if err != nil || format != gzipFormat {
		t.Fatal(format, err)
	}
	for _, test := range []struct {
		name, format string
		body, want   []byte
		valid        bool
	}{
		{"raw gzip signature", "", zipped, zipped, true},
		{"gzip", format, zipped, raw, true},
		{"unknown", "other", raw, raw, false},
		{"truncated", format, zipped[:len(zipped)-1], raw, false},
		{"trailing", format, append(bytes.Clone(zipped), 0), raw, false},
		{"concat", format, append(bytes.Clone(zipped), zipped...), raw, false},
		{"wrong hash", format, zipped, bytes.Repeat([]byte("x"), len(raw)), false},
		{"large output", format, zipped, raw[:100], false},
		{"large input", "", raw, raw[:100], false},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, e := decodeOriginal(bytes.NewReader(test.body), test.format, digest(test.want), int64(len(test.want)))
			if (e == nil) != test.valid || test.valid && !bytes.Equal(got, test.want) || !test.valid && got != nil {
				t.Fatal("invalid result", e)
			}
		})
	}
	if _, f, _ := encodeOriginal([]byte("small"), 6); f != "" {
		t.Fatal("expanded object")
	}
	if !compressible("TEXT/html; charset=utf-8") || !compressible("application/geo+json") || !compressible("application/json") || compressible("application/pdf") {
		t.Fatal("media gate")
	}
}

func BenchmarkOriginalEncoding(b *testing.B) {
	var buf bytes.Buffer
	for i := range 2400 {
		fmt.Fprintf(&buf, "<article data-id='%d'>Notice %d at %d</article>\n", i, i*37, i*1293)
	}
	raw := buf.Bytes()
	hash := digest(raw)
	for _, level := range []int{0, 1, 6} {
		b.Run(fmt.Sprintf("level-%d", level), func(b *testing.B) {
			b.ReportAllocs()
			var writes, reads []int64
			var size int
			for b.Loop() {
				start := time.Now()
				body, f, err := encodeOriginal(raw, level)
				if err != nil {
					b.Fatal(err)
				}
				written := time.Now()
				_, err = decodeOriginal(bytes.NewReader(body), f, hash, int64(len(raw)))
				if err != nil {
					b.Fatal(err)
				}
				reads = append(reads, time.Since(written).Nanoseconds())
				writes = append(writes, written.Sub(start).Nanoseconds())
				size = len(body)
			}
			slices.Sort(writes)
			slices.Sort(reads)
			b.ReportMetric(float64(size), "stored-B")
			b.ReportMetric(float64(writes[(len(writes)-1)*95/100]), "p95-write-ns")
			b.ReportMetric(float64(reads[(len(reads)-1)*95/100]), "p95-read-ns")
		})
	}
}
