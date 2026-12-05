package wav

import (
	"bufio"
	"encoding/binary"
	"io"
	"math"

	"github.com/youpy/go-riff"
)

type Writer struct {
	io.Writer
	Format *WavFormat

	dataSize uint32
	written  uint32
}

func NewWriter(w io.Writer, numSamples uint32, numChannels uint16, sampleRate uint32, bitsPerSample uint16) (writer *Writer) {
	blockAlign := numChannels * bitsPerSample / 8
	byteRate := sampleRate * uint32(blockAlign)
	format := &WavFormat{AudioFormatPCM, numChannels, sampleRate, byteRate, blockAlign, bitsPerSample}
	dataSize := numSamples * uint32(format.BlockAlign)
	// an odd-sized data chunk is followed by a pad byte (see WriteSamples)
	riffSize := 4 + 8 + 16 + 8 + dataSize + dataSize%2
	riffWriter := riff.NewWriter(w, []byte("WAVE"), riffSize)

	writer = &Writer{Writer: riffWriter, Format: format, dataSize: dataSize}
	riffWriter.WriteChunk([]byte("fmt "), 16, func(w io.Writer) {
		binary.Write(w, binary.LittleEndian, format)
	})
	riffWriter.WriteChunk([]byte("data"), dataSize, func(w io.Writer) {})

	return writer
}

func (w *Writer) WriteSamples(samples []Sample) (err error) {
	if err = checkChannelCount(int(w.Format.NumChannels)); err != nil {
		return err
	}

	bitsPerSample := w.Format.BitsPerSample
	numChannels := w.Format.NumChannels
	bytesPerSample := int(bitsPerSample/8) * int(numChannels)
	by := make([]byte, 0, len(samples)*bytesPerSample)

	for _, sample := range samples {
		for i := uint16(0); i < numChannels; i++ {
			value := toUint(sample.Values[i], int(bitsPerSample))
			for b := uint16(0); b < bitsPerSample; b += 8 {
				by = append(by, uint8((value>>b)&math.MaxUint8))
			}
		}
	}

	// write the pad byte once the last byte of an odd-sized data chunk is written
	if w.dataSize%2 == 1 && w.written < w.dataSize && w.written+uint32(len(by)) == w.dataSize {
		by = append(by, 0)
	}

	bufWriter := bufio.NewWriter(w.Writer)
	_, err = bufWriter.Write(by)
	if err != nil {
		return err
	}
	w.written += uint32(len(by))
	return bufWriter.Flush()
}

func toUint(value int, bits int) uint {
	var result uint

	switch bits {
	case 32:
		result = uint(uint32(value))
	case 16:
		result = uint(uint16(value))
	case 8:
		result = uint(value)
	default:
		if value < 0 {
			result = uint((1 << uint(bits)) + value)
		} else {
			result = uint(value)
		}
	}

	return result
}
