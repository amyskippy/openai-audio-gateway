package server

import (
	"context"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"time"

	"github.com/crawlingweapon/openai-audio-gateway/config"
	"github.com/crawlingweapon/openai-audio-gateway/logging"
	"github.com/crawlingweapon/openai-audio-gateway/transcode"
)

type mp3Response struct {
	http.ResponseWriter
	controller *http.ResponseController
	deadline   time.Time
	started    bool
}

func (w *mp3Response) Write(p []byte) (int, error) {
	if !w.started {
		w.controller.SetWriteDeadline(w.deadline)
		w.Header().Set("Content-Type", transcode.ContentTypeFor("mp3"))
		w.Header().Set("X-Accel-Buffering", "no")
		w.started = true
	}
	n, err := w.ResponseWriter.Write(p)
	if err == nil {
		err = w.controller.Flush()
	}
	return n, err
}

func (s *Server) streamMP3(w http.ResponseWriter, r *http.Request, cfg *config.Config, req speechRequest, chunks []string) {
	ctx, cancel := context.WithTimeout(r.Context(), time.Duration(cfg.TTS.TranscodeTimeoutSeconds)*time.Second)
	defer cancel()
	pool := s.poolFor("tts-out", cfg.TTS.MaxConcurrent)
	if err := pool.Acquire(ctx); err != nil {
		writeError(w, http.StatusServiceUnavailable, "busy", "Transcode pool saturated.")
		return
	}
	defer pool.Release()

	controller := http.NewResponseController(w)
	deadline, _ := ctx.Deadline()
	output := &mp3Response{ResponseWriter: w, controller: controller, deadline: deadline}
	defer func() {
		if output.started {
			controller.SetWriteDeadline(time.Time{})
		}
	}()
	id := r.Header.Get("X-Request-Id")
	req.ResponseFormat = "pcm"
	for _, chunk := range chunks {
		req.Input = chunk
		err := s.streamMP3Chunk(ctx, id, cfg, req, output)
		if err == nil {
			continue
		}
		s.log.Warn("tts stream failed", logging.F("req_id", id), logging.F("error", errText(err)))
		if output.started {
			// Signal a transport error so clients cannot cache partial audio as complete.
			panic(http.ErrAbortHandler)
		}
		var upstreamErr *upstreamHTTPError
		if errors.As(err, &upstreamErr) {
			upstreamErr.relay(w)
			return
		}
		writeError(w, http.StatusBadGateway, "speech_stream_failed", "Could not stream text-to-speech audio.")
		return
	}
	s.metrics.IncTranscode("out", "mp3")
}

func (s *Server) streamMP3Chunk(ctx context.Context, id string, cfg *config.Config, req speechRequest, output *mp3Response) error {
	upstream, err := s.requestSpeech(ctx, id, cfg, req, "tts", "audio")
	if err != nil {
		return err
	}
	if upstream.status != http.StatusOK {
		body, err := readBody(upstream.body, 64<<20)
		if err != nil {
			return err
		}
		return &upstreamHTTPError{Status: upstream.status, Body: body, ContentType: upstream.header.Get("Content-Type")}
	}
	contentType, _, _ := mime.ParseMediaType(upstream.header.Get("Content-Type"))
	if contentType != "application/octet-stream" {
		upstream.body.Close()
		return fmt.Errorf("upstream returned %q instead of raw PCM", contentType)
	}
	format := cfg.TTS.Streaming
	return transcode.StreamPCMToMP3(ctx, output, upstream.body, format.SampleRate, format.Channels)
}
