package usagetrace

import (
	"fmt"
	"strings"
	"testing"
)

// codexCreatedEvent mimics the first Codex event, which echoes instructions and tools.
func codexCreatedEvent() []byte {
	tool := `{"type":"function","name":"shell","description":"` + strings.Repeat("Runs a command. ", 60) + `","parameters":{"type":"object","properties":{"cmd":{"type":"string"}}}}`
	return []byte(fmt.Sprintf(`data: {"type":"response.created","response":{"id":"resp_1","model":"gpt-test","instructions":"%s","tools":[%s]}}`+"\n\n",
		strings.Repeat("You are a coding agent. ", 1200), strings.TrimSuffix(strings.Repeat(tool+",", 24), ",")))
}

func BenchmarkSSEFirstEvent(b *testing.B) {
	event := codexCreatedEvent()
	b.ReportAllocs()
	b.SetBytes(int64(len(event)))
	for b.Loop() {
		newSSEAccumulator().Write(event)
	}
}

func BenchmarkSSETextDelta(b *testing.B) {
	event := []byte(`data: {"type":"response.output_text.delta","content_index":0,"delta":"hello","item_id":"msg_0123456789","logprobs":[],"obfuscation":"abcdefgh","output_index":1,"sequence_number":42}` + "\n\n")
	acc := newSSEAccumulator()
	acc.Write(codexCreatedEvent())
	b.ReportAllocs()
	for b.Loop() {
		acc.Write(event)
	}
}
