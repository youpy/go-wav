package wav

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"io/ioutil"
	"math"
	"os"
	"strings"
	"testing"

	"gotest.tools/assert"
)

func TestRead(t *testing.T) {
	blockAlign := 4

	file, err := fixtureFile("a.wav")
	if err != nil {
		t.Fatalf("Failed to open fixture file")
	}

	reader := NewReader(file)
	fmt, err := reader.Format()
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, AudioFormatPCM, int(fmt.AudioFormat))
	assert.Equal(t, 2, int(fmt.NumChannels))
	assert.Equal(t, 44100, int(fmt.SampleRate))
	assert.Equal(t, 44100*4, int(fmt.ByteRate))
	assert.Equal(t, blockAlign, int(fmt.BlockAlign))
	assert.Equal(t, 16, int(fmt.BitsPerSample))

	duration, err := reader.Duration()
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, "1.381496598s", duration.String())

	samples, err := reader.ReadSamples(1)
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, 1, len(samples))

	sample := samples[0]

	assert.Equal(t, 318, reader.IntValue(sample, 0))
	assert.Equal(t, 289, reader.IntValue(sample, 1))
	assert.Assert(t, math.Abs(reader.FloatValue(sample, 0)-0.009705) <= 0.0001)
	assert.Assert(t, math.Abs(reader.FloatValue(sample, 1)-0.008820) <= 0.0001)

	bytes, err := ioutil.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, len(bytes), int(reader.WavData.Size)-(1*blockAlign))

	t.Logf("Data size: %d", len(bytes))
}

func TestReadMulaw(t *testing.T) {
	blockAlign := 1

	file, err := fixtureFile("mulaw.wav")
	if err != nil {
		t.Fatalf("Failed to open fixture file")
	}

	reader := NewReader(file)
	fmt, err := reader.Format()
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, AudioFormatMULaw, int(fmt.AudioFormat))
	assert.Equal(t, 1, int(fmt.NumChannels))
	assert.Equal(t, 8000, int(fmt.SampleRate))
	assert.Equal(t, 8000, int(fmt.ByteRate))
	assert.Equal(t, blockAlign, int(fmt.BlockAlign))
	assert.Equal(t, 8, int(fmt.BitsPerSample))

	duration, err := reader.Duration()
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, "4.591125s", duration.String())

	samples, err := reader.ReadSamples(1)
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, 1, len(samples))

	bytes, err := ioutil.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, len(bytes), int(reader.WavData.Size)-(1*blockAlign))

	t.Logf("Data size: %d", len(bytes))
}

func TestReadAlaw(t *testing.T) {
	blockAlign := 1

	file, err := fixtureFile("alaw.wav")
	if err != nil {
		t.Fatalf("Failed to open fixture file")
	}

	reader := NewReader(file)
	fmt, err := reader.Format()
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, AudioFormatALaw, int(fmt.AudioFormat))
	assert.Equal(t, 1, int(fmt.NumChannels))
	assert.Equal(t, 8000, int(fmt.SampleRate))
	assert.Equal(t, 8000, int(fmt.ByteRate))
	assert.Equal(t, blockAlign, int(fmt.BlockAlign))
	assert.Equal(t, 8, int(fmt.BitsPerSample))

	duration, err := reader.Duration()
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, "4.591125s", duration.String())

	samples, err := reader.ReadSamples(1)
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, 1, len(samples))

	bytes, err := ioutil.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, len(bytes), int(reader.WavData.Size)-(1*blockAlign))

	t.Logf("Data size: %d", len(bytes))
}

func TestReadOddSizedData(t *testing.T) {
	// PCM, mono, 8000 Hz, 8 bits, 3 bytes of data (80 81 82), then the pad byte
	file := strings.NewReader("RIFF\x28\x00\x00\x00WAVE" +
		"fmt \x10\x00\x00\x00\x01\x00\x01\x00\x40\x1f\x00\x00\x40\x1f\x00\x00\x01\x00\x08\x00" +
		"data\x03\x00\x00\x00\x80\x81\x82\x00")

	reader := NewReader(file)
	duration, err := reader.Duration()
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, "375µs", duration.String())

	var values []int
	for {
		samples, err := reader.ReadSamples()
		for _, sample := range samples {
			values = append(values, sample.Values[0])
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
	}

	assert.DeepEqual(t, []int{128, 129, 130}, values)
}

func BenchmarkReadSamples(b *testing.B) {
	n := []uint32{1, 10, 100, 1000, 2000, 3000, 5000, 8000, 10000, 20000, 40000}

	var t int

	for _, numSamples := range n {
		b.Run(fmt.Sprintf("%d", numSamples), func(b *testing.B) {
			for i := 0; i < b.N; i++ {

				file, _ := os.Open("./files/a.wav")
				reader := NewReader(file)

				for {
					samples, err := reader.ReadSamples(numSamples)
					if err == io.EOF {
						break
					}
					for _, sample := range samples {
						t += reader.IntValue(sample, 0)
						t += reader.IntValue(sample, 1)
					}
				}
			}
		})
	}
}

func TestReadSamplesRejectsMoreThanTwoChannels(t *testing.T) {
	maxChannels := len(Sample{}.Values)
	for _, channels := range []uint16{3, 6} {
		channels := channels
		t.Run(fmt.Sprintf("%dch", channels), func(t *testing.T) {
			// One frame is enough; ReadSamples indexes every channel.
			frame := make([]int16, channels)
			reader := NewReader(pcm16(channels, frame))
			samples, err := reader.ReadSamples(1)
			assert.Equal(t, 0, len(samples))
			assert.Error(t, err, fmt.Sprintf("wav: %d channels not supported (max %d)", channels, maxChannels))
		})
	}
}

// pcm16 builds a 16-bit little-endian PCM WAV. samples is interleaved.
func pcm16(numChannels uint16, samples []int16) *bytes.Reader {
	frames := len(samples) / int(numChannels)
	buf := &bytes.Buffer{}
	NewWriter(buf, uint32(frames), numChannels, 8000, 16)
	for _, sample := range samples[:frames*int(numChannels)] {
		binary.Write(buf, binary.LittleEndian, sample)
	}
	return bytes.NewReader(buf.Bytes())
}
