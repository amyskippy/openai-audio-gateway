package server

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/crawlingweapon/openai-audio-gateway/config"
	"github.com/crawlingweapon/openai-audio-gateway/transcode"
)

func TestTTSStreamsMP3BeforeUpstreamFinishes(t *testing.T) {
	if err := transcode.Available(); err != nil {
		t.Skipf("ffmpeg unavailable: %v", err)
	}
	finish := make(chan struct{})
	pcm := make([]byte, 48000) // One second of 24 kHz mono silence.
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Model          string `json:"model"`
			Input          string `json:"input"`
			Voice          string `json:"voice"`
			ResponseFormat string `json:"response_format"`
			StreamFormat   string `json:"stream_format"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode upstream request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if body.Model != "qwen3-tts" || body.Input != "read this" || body.Voice != "voicea" || body.ResponseFormat != "pcm" || body.StreamFormat != "audio" {
			t.Errorf("unexpected upstream request: %+v", body)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Write(pcm)
		w.(http.Flusher).Flush()
		select {
		case <-finish:
			w.Write(pcm)
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(upstream.Close)
	gateway, _ := testServer(t, upstream.URL, upstream.URL, func(cfg *config.Config) {
		cfg.TTS.Streaming = &config.TTSStreaming{SampleRate: 24000, Channels: 1}
		cfg.TTS.ResponseFormatIfUnspecified = "mp3"
		enabled := true
		cfg.TTS.TextProcessing = config.TextProcessing{
			Enabled:  &enabled,
			Markdown: config.TextStage{Enabled: &enabled},
		}
	})
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, gateway.URL+"/v1/audio/speech",
		strings.NewReader(`{"model":"voice/female-warm","input":"**read this**"}`))
	if err != nil {
		t.Fatal(err)
	}
	resp, err := gateway.Client().Do(req)
	if err != nil {
		t.Fatalf("waiting for first MP3 frames while upstream was still open: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != "audio/mpeg" || resp.ContentLength != -1 {
		t.Fatalf("unexpected streaming response: %d, %v", resp.StatusCode, resp.Header)
	}
	head := make([]byte, 2)
	if _, err := io.ReadFull(resp.Body, head); err != nil {
		t.Fatalf("read first MP3 frame with upstream still open: %v", err)
	}
	if head[0] != 0xff || head[1]&0xe0 != 0xe0 {
		t.Fatalf("missing MP3 frame sync: %x", head)
	}
	close(finish)
	if n, err := io.Copy(io.Discard, resp.Body); n == 0 || err != nil {
		t.Fatalf("read remaining MP3: %d bytes, %v", n, err)
	}
}

func TestTTSStreamingRejectsWAVUpstream(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "audio/wav")
		w.Write(mockWAV())
	}))
	t.Cleanup(upstream.Close)
	gateway, _ := testServer(t, upstream.URL, upstream.URL, func(cfg *config.Config) {
		cfg.TTS.Streaming = &config.TTSStreaming{SampleRate: 24000, Channels: 1}
	})
	resp := doJSON(t, gateway.URL+"/v1/audio/speech", `{"input":"read this","response_format":"mp3"}`)
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil || resp.StatusCode != http.StatusBadGateway || !strings.Contains(string(body), "speech_stream_failed") {
		t.Fatalf("expected a gateway error for WAV, got %d: %s (%v)", resp.StatusCode, body, err)
	}
}
