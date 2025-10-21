package audio

import (
	"context"
	"fmt"
	"time"

	"github.com/XetPy1030/matrishy-assistant/internal/config"

	"github.com/gordonklaus/portaudio"
)

// Recorder записывает аудио с микрофона
type Recorder struct {
	config config.AudioConfig
	stream *portaudio.Stream
}

// NewRecorder создает новый рекордер
func NewRecorder(cfg config.AudioConfig) (*Recorder, error) {
	if err := portaudio.Initialize(); err != nil {
		return nil, fmt.Errorf("инициализация PortAudio: %w", err)
	}

	return &Recorder{
		config: cfg,
	}, nil
}

// Record записывает короткий фрагмент для детекции wake word
func (r *Recorder) Record(ctx context.Context) ([]int16, error) {
	buffer := make([]int16, r.config.FrameSize)

	stream, err := portaudio.OpenDefaultStream(
		r.config.Channels,
		0,
		float64(r.config.SampleRate),
		r.config.FrameSize,
		buffer,
	)
	if err != nil {
		return nil, fmt.Errorf("открытие аудио потока: %w", err)
	}
	defer stream.Close()

	if err := stream.Start(); err != nil {
		return nil, fmt.Errorf("запуск потока: %w", err)
	}
	defer stream.Stop()

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		if err := stream.Read(); err != nil {
			return nil, fmt.Errorf("чтение аудио: %w", err)
		}
	}

	return buffer, nil
}

// RecordCommand записывает более длинный фрагмент для команды
func (r *Recorder) RecordCommand(ctx context.Context) ([]int16, error) {
	duration := 3 * time.Second
	samplesCount := int(duration.Seconds() * float64(r.config.SampleRate))
	buffer := make([]int16, samplesCount)
	chunkSize := r.config.FrameSize
	chunk := make([]int16, chunkSize)

	stream, err := portaudio.OpenDefaultStream(
		r.config.Channels,
		0,
		float64(r.config.SampleRate),
		chunkSize,
		chunk,
	)
	if err != nil {
		return nil, fmt.Errorf("открытие аудио потока: %w", err)
	}
	defer stream.Close()

	if err := stream.Start(); err != nil {
		return nil, fmt.Errorf("запуск потока: %w", err)
	}
	defer stream.Stop()

	for i := 0; i < samplesCount; i += chunkSize {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
			if err := stream.Read(); err != nil {
				return nil, fmt.Errorf("чтение аудио: %w", err)
			}
			copy(buffer[i:], chunk)
		}
	}

	return buffer, nil
}

// Close закрывает рекордер
func (r *Recorder) Close() error {
	return portaudio.Terminate()
}
