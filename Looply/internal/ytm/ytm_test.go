package ytm

import (
	"context"
	"os"
	"testing"
)

func TestProbeLive(t *testing.T) {
	if os.Getenv("LOOPLY_LIVE") != "1" {
		t.Skip("canlı API testi (LOOPLY_LIVE=1)")
	}
	ctx := context.Background()
	c := New("tr")

	for _, f := range []string{"songs", "albums", "artists", "playlists"} {
		items, err := c.Search(ctx, "the weeknd", f)
		if err != nil {
			t.Fatalf("search %s: %v", f, err)
		}
		t.Logf("== search[%s] -> %d items", f, len(items))
		for i, it := range items {
			if i > 2 {
				break
			}
			t.Logf("   %s %s | %s | sub=%q dur=%q artist=%q thumb=%v", it.Kind, it.ID, it.Title, it.Subtitle, it.Duration, it.Artist, it.Thumb != "")
		}
	}

	home, err := c.Home(ctx)
	if err != nil {
		t.Fatalf("home: %v", err)
	}
	for _, s := range home.Sections {
		t.Logf("== home section %q -> %d", s.Title, len(s.Items))
		for i, it := range s.Items {
			if i > 1 {
				break
			}
			t.Logf("   %s %s | %s | sub=%q", it.Kind, it.ID, it.Title, it.Subtitle)
		}
	}

	pl, err := c.Collection(ctx, KindPlaylist, "PL-vXzn4hqhkEEDiHZKRXvL86zM1vap0eh")
	if err != nil {
		t.Fatalf("playlist: %v", err)
	}
	t.Logf("== playlist %q | sub=%q meta=%q | %d tracks thumb=%v", pl.Title, pl.Subtitle, pl.Meta, len(pl.Tracks), pl.Thumb != "")
	for i, it := range pl.Tracks {
		if i > 2 {
			break
		}
		t.Logf("   %s %s | %s | sub=%q dur=%q", it.Kind, it.ID, it.Title, it.Subtitle, it.Duration)
	}

	al, err := c.Collection(ctx, KindAlbum, "MPREb_nYpuJUvGALj")
	if err != nil {
		t.Fatalf("album: %v", err)
	}
	t.Logf("== album %q | sub=%q meta=%q | %d tracks", al.Title, al.Subtitle, al.Meta, len(al.Tracks))
	for i, it := range al.Tracks {
		if i > 2 {
			break
		}
		t.Logf("   %s %s | %s | sub=%q dur=%q", it.Kind, it.ID, it.Title, it.Subtitle, it.Duration)
	}

	ar, err := c.Artist(ctx, "UCq7VAQmXDurV-9VN2bSFXvw")
	if err != nil {
		t.Fatalf("artist: %v", err)
	}
	t.Logf("== artist %q | tracks=%d albums=%d singles=%d thumb=%v", ar.Name, len(ar.Tracks), len(ar.Albums), len(ar.Singles), ar.Thumb != "")
	for i, it := range ar.Tracks {
		if i > 1 {
			break
		}
		t.Logf("   track %s | %s | sub=%q", it.ID, it.Title, it.Subtitle)
	}
	for i, it := range ar.Albums {
		if i > 1 {
			break
		}
		t.Logf("   album %s | %s | sub=%q", it.ID, it.Title, it.Subtitle)
	}

	nx, err := c.Next(ctx, "WmcBE2wg8Vc")
	if err != nil {
		t.Fatalf("next: %v", err)
	}
	t.Logf("== next -> %d", len(nx))
	for i, it := range nx {
		if i > 4 {
			break
		}
		t.Logf("   %s | %s | artist=%q dur=%q", it.ID, it.Title, it.Artist, it.Duration)
	}

	sg, err := c.Suggestions(ctx, "the week")
	if err != nil {
		t.Fatalf("suggest: %v", err)
	}
	t.Logf("== suggestions: %v", sg)
}
