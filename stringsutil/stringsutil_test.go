package stringsutil

import "testing"

func TestRepeatN(t *testing.T) {
	t.Run("Repat a character", func(t *testing.T) {
		got := RepeatN("a", 5)
		want := "aaaaa"

		testHelper(t, got, want)

	})

	t.Run("countDown", func(t *testing.T) {
		got := CountDown(3)
		want := "3 2 1 Go !"

		testHelper(t, got, want)
	})

}

func testHelper(t testing.TB, got, want string) {
	t.Helper()

	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}
