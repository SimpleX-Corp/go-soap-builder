package soap

import (
	"bytes"
	"testing"
)

func BenchmarkBuildEnvelope(b *testing.B) {
	builder := NewBuilder(Habilitacion)
	body := BodyGetStatus("test-track-id")

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := builder.Build(GetStatus, body)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBuildEnvelopeSendBillSync(b *testing.B) {
	builder := NewBuilder(Habilitacion)
	// Simulate a 50KB ZIP file
	content := make([]byte, 50*1024)
	body := BodySendBillSync("test.zip", content)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := builder.Build(SendBillSync, body)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBodySendBillSync(b *testing.B) {
	content := make([]byte, 50*1024) // 50KB

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = BodySendBillSync("test.zip", content)
	}
}

func BenchmarkBodyGetStatus(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = BodyGetStatus("test-track-id-12345")
	}
}

func BenchmarkBuildEnvelopeParallel(b *testing.B) {
	builder := NewBuilder(Habilitacion)
	body := BodyGetStatus("test-track-id")

	b.ReportAllocs()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, err := builder.Build(GetStatus, body)
			if err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkThroughput(b *testing.B) {
	builder := NewBuilder(Habilitacion)
	content := make([]byte, 10*1024) // 10KB typical invoice ZIP
	body := BodySendBillSync("test.zip", content)

	b.ReportAllocs()
	b.SetBytes(int64(len(body)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = builder.Build(SendBillSync, body)
	}
}

func BenchmarkThroughputParallel(b *testing.B) {
	builder := NewBuilder(Habilitacion)
	content := make([]byte, 10*1024)
	body := BodySendBillSync("test.zip", content)

	b.ReportAllocs()
	b.SetBytes(int64(len(body)))
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = builder.Build(SendBillSync, body)
		}
	})
}

// BenchmarkBuildToZeroCopy tests the zero-copy BuildTo method
func BenchmarkBuildToZeroCopy(b *testing.B) {
	builder := NewBuilder(Habilitacion)
	content := make([]byte, 10*1024)
	body := BodySendBillSync("test.zip", content)
	
	// Pre-allocate buffer (simulating real usage where buffer is reused)
	buf := bytes.NewBuffer(make([]byte, 0, 32*1024))

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf.Reset()
		_, _, _, _ = builder.BuildTo(buf, SendBillSync, body)
	}
}

// BenchmarkBuildToZeroCopyParallel tests parallel zero-copy performance
func BenchmarkBuildToZeroCopyParallel(b *testing.B) {
	builder := NewBuilder(Habilitacion)
	content := make([]byte, 10*1024)
	body := BodySendBillSync("test.zip", content)

	b.ReportAllocs()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		buf := bytes.NewBuffer(make([]byte, 0, 32*1024))
		for pb.Next() {
			buf.Reset()
			_, _, _, _ = builder.BuildTo(buf, SendBillSync, body)
		}
	})
}
