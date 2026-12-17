package connector

import "testing"

func TestMessageLink(t *testing.T) {
	for _, c := range []struct {
		username string
		topic    int
		want     string
	}{
		{"extyl_outstaff", 0, "https://t.me/extyl_outstaff/6650"},
		{"extyl_outstaff", 7, "https://t.me/extyl_outstaff/7/6650"},
		{"", 0, "https://t.me/c/1570400379/6650"},
		{"", 7, "https://t.me/c/1570400379/7/6650"},
	} {
		if got := messageLink(c.username, 1570400379, c.topic, 6650); got != c.want {
			t.Errorf("messageLink(%q, %d) = %s, want %s", c.username, c.topic, got, c.want)
		}
	}
}
