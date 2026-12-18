package tts

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unicode/utf8"

	sherpa "github.com/k2-fsa/sherpa-onnx-go/v2/sherpa_onnx"
)

var (
	// ErrUnavailable means the bundled speech model files or engine could not
	// be loaded.
	ErrUnavailable = errors.New("speech synthesis is unavailable")
	// ErrInvalidInput means the requested text cannot be synthesized.
	ErrInvalidInput = errors.New("invalid speech input")
)

const (
	maxInputRunes = 1000
	defaultVoice  = 0   // af (American female)
	defaultSpeed  = 1.0 // normal speaking rate
	numThreads    = 2
)

// Synthesizer wraps the local Kokoro TTS engine. The model is loaded lazily
// on first use and generation is serialized.
type Synthesizer struct {
	dir string

	mu     sync.Mutex
	engine *sherpa.OfflineTts
}

// NewSynthesizer creates a Synthesizer that loads model files from dir
// (the nlp/data/tts directory).
func NewSynthesizer(dir string) *Synthesizer {
	return &Synthesizer{dir: dir}
}

// Close releases the underlying TTS engine.
func (s *Synthesizer) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.engine != nil {
		sherpa.DeleteOfflineTts(s.engine)
		s.engine = nil
	}
}

// SynthesizeWAV synthesizes text into WAV audio bytes.
func (s *Synthesizer) SynthesizeWAV(text string) ([]byte, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, fmt.Errorf("%w: text is empty", ErrInvalidInput)
	}
	if utf8.RuneCountInString(text) > maxInputRunes {
		return nil, fmt.Errorf("%w: text is too long (max %d characters)", ErrInvalidInput, maxInputRunes)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	engine, err := s.ensureEngineLocked()
	if err != nil {
		return nil, err
	}

	cfg := sherpa.GenerationConfig{
		SilenceScale: 0.2,
		Speed:        defaultSpeed,
		Sid:          defaultVoice,
	}
	audio := engine.GenerateWithConfig(text, &cfg, nil)
	if audio == nil || len(audio.Samples) == 0 {
		return nil, errors.New("speech synthesis returned no audio")
	}
	wav := audio.ToBuffer()
	if len(wav) == 0 {
		return nil, errors.New("speech synthesis produced empty audio")
	}
	return wav, nil
}

func (s *Synthesizer) ensureEngineLocked() (*sherpa.OfflineTts, error) {
	if s.engine != nil {
		return s.engine, nil
	}
	if s.dir == "" {
		return nil, fmt.Errorf("%w: model directory is not configured", ErrUnavailable)
	}

	modelDir := filepath.Join(s.dir, "kokoro-int8-en-v0_19")
	files := map[string]string{
		"model":     filepath.Join(modelDir, "model.int8.onnx"),
		"voices":    filepath.Join(modelDir, "voices.bin"),
		"tokens":    filepath.Join(modelDir, "tokens.txt"),
		"lexicon":   filepath.Join(s.dir, "lexicon-en-us.txt"),
		"rule fsts": filepath.Join(s.dir, "english-tn", "english_tn.fst"),
	}
	for label, path := range files {
		if _, err := os.Stat(path); err != nil {
			return nil, fmt.Errorf("%w: missing %s (%s)", ErrUnavailable, label, path)
		}
	}

	config := sherpa.OfflineTtsConfig{
		Model: sherpa.OfflineTtsModelConfig{
			Kokoro: sherpa.OfflineTtsKokoroModelConfig{
				Model:   files["model"],
				Voices:  files["voices"],
				Tokens:  files["tokens"],
				Lexicon: files["lexicon"],
			},
			NumThreads: numThreads,
			Debug:      0,
			Provider:   "cpu",
		},
		RuleFsts:        files["rule fsts"],
		MaxNumSentences: 1,
		SilenceScale:    0.2,
	}

	engine := sherpa.NewOfflineTts(&config)
	if engine == nil {
		return nil, fmt.Errorf("%w: failed to initialize Kokoro engine", ErrUnavailable)
	}
	s.engine = engine
	return engine, nil
}
