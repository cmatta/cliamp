package model

import (
	"testing"

	"github.com/bjarneo/cliamp/external/plex"
	"github.com/bjarneo/cliamp/playlist"
)

func TestPlexBrowseCollectionsStartsAlbumsSection(t *testing.T) {
	album := playlist.PlaylistInfo{ID: "42", Name: "Kind of Blue", Section: "Albums"}
	list := playlist.PlaylistInfo{ID: "pl:7", Name: "Jazz", Section: "Playlists"}
	for _, lists := range [][]playlist.PlaylistInfo{{list, album}, {album}} {
		rows := providerListsWithBrowse(&plex.Provider{}, lists)
		if len(rows) != len(lists)+1 || rows[len(rows)-1].ID != album.ID ||
			(len(lists) == 2 && rows[0].ID != list.ID) {
			t.Fatalf("unexpected Plex row order: %+v", rows)
		}
		shortcut := rows[len(rows)-2]
		if shortcut.Section != "Albums" || shortcut.Name != "Browse collections" {
			t.Fatalf("expected Browse collections at the start of Albums, got %+v", shortcut)
		}
	}
}
