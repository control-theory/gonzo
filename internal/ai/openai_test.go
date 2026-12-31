package ai

import "testing"

func TestSelectBestDefaultModelPrefersCurrentOpenAIModel(t *testing.T) {
	c := &OpenAIClient{}
	// /v1/models lists speech and transcription models next to chat models, in
	// no particular order. A preference that only matches by substring (such as
	// "gpt-4") could pick one of those, which then fails on /chat/completions.
	available := []string{
		"gpt-4o-mini-tts",
		"gpt-4o-transcribe",
		"gpt-6-luna",
		"gpt-6.2-sol",
	}
	if got := c.selectBestDefaultModel(available); got != "gpt-6-luna" {
		t.Fatalf("selectBestDefaultModel() = %q, want %q", got, "gpt-6-luna")
	}
}

func TestSelectBestDefaultModelKeepsOllamaPreference(t *testing.T) {
	c := &OpenAIClient{}
	available := []string{"qwen3:8b", "gpt-oss:20b", "llama3"}
	if got := c.selectBestDefaultModel(available); got != "gpt-oss:20b" {
		t.Fatalf("selectBestDefaultModel() = %q, want %q", got, "gpt-oss:20b")
	}
}
