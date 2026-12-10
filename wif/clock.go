package wif

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

const testClockEnv = "ELEVENLABS_TEST_CLOCK_PATH"

var (
	processStart = time.Now()

	// readClocks returns the monotonic and wall-clock readings in seconds; tests replace it.
	readClocks = func() (monotonic, wall float64) {
		t := time.Now()
		return t.Sub(processStart).Seconds(), float64(t.UnixNano()) / 1e9
	}

	clockMu   sync.Mutex
	lastClock *clockReading

	testClockWarning sync.Once
)

type clockReading struct {
	monotonic, wall, value float64
}

// now is seconds on the WIF clock, or the test clock file when ELEVENLABS_TEST_CLOCK_PATH is set. Each step is
// the larger of the monotonic and wall-clock steps: the monotonic clock stops while the host is suspended, and
// the wall clock can be set back, so either alone could make a token look younger.
func now() (float64, error) {
	path := os.Getenv(testClockEnv)
	if path == "" {
		return suspendAwareNow(), nil
	}
	testClockWarning.Do(func() {
		logger().Warn("ElevenLabs WIF test clock active: token expiry follows " + testClockEnv + ", not real time")
	})
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, configInvalid(fmt.Sprintf("test clock %s is unreadable (%s)", path, osReason(err)))
	}
	value, err := strconv.ParseFloat(strings.TrimSpace(string(data)), 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, configInvalid(fmt.Sprintf("test clock %s is not a number", path))
	}
	return value, nil
}

func suspendAwareNow() float64 {
	clockMu.Lock()
	defer clockMu.Unlock()
	monotonic, wall := readClocks()
	value := monotonic
	if last := lastClock; last != nil {
		value = last.value + math.Max(math.Max(monotonic-last.monotonic, wall-last.wall), 0)
	}
	lastClock = &clockReading{monotonic: monotonic, wall: wall, value: value}
	return value
}
