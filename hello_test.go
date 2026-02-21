package main

import "testing"

func TestHello(t *testing.T) {
	t.Run("in Spanish", func(t *testing.T) {
		got := Hello("Elodie", "Spanish")
		want := "Hola, Elodie"
		assertCorrectMessage(t, got, want)
	})

	t.Run("in French", func(t *testing.T) {
		got := Hello("Dachi", "French")
		want := "Bonjour, Dachi"
		assertCorrectMessage(t, got, want)
	})

	t.Run("in Georgian", func(t *testing.T) {
		got := Hello("Giorgi", "Georgian")
		want := "Gamarjoba, Giorgi"
		assertCorrectMessage(t, got, want)
	})

}

func assertCorrectMessage(t testing.TB, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}
