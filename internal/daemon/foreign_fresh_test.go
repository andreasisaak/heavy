package daemon

import (
	"testing"
	"time"
)

func TestTheBiggestContainersStayShownUntilTheNextLookHasEnded(t *testing.T) {
	const lookTakesAtMost = time.Second
	nextLookStartsAtTheLatest := foreignEvery + sampleEvery
	if want := nextLookStartsAtTheLatest + lookTakesAtMost; foreignFresh < want {
		t.Fatalf("foreignFresh = %s; want at least %s, since the next look starts up to %s after the last and takes up to %s",
			foreignFresh, want, nextLookStartsAtTheLatest, lookTakesAtMost)
	}
}
