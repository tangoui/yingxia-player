package playback

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetchXMLDanmaku(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("title") != "Sample + &" || r.URL.Query().Get("episode") != "E 2" {
			http.Error(w, "bad query", http.StatusBadRequest)
			return
		}
		fmt.Fprint(w, `<i><d p="4,5,25,16777215">top</d><d p="2.5,4,25,123">bottom</d><d p="NaN,1,25,123">bad</d><d p="0,7,25,123">unsupported</d></i>`)
	}))
	addr := server.URL + "/test?title={title}&episode={episode}"
	comments, err := FetchDanmaku(t.Context(), server.Client(), addr, "Sample + &", "E 2")
	if err != nil || len(comments) != 2 {
		t.Fatalf("comments = %+v, err = %v", comments, err)
	}
	if comments[0].Mode != DanmakuBottom || comments[0].Position != 2.5 || comments[1].Mode != DanmakuTop {
		t.Fatalf("parsed comments %+v", comments)
	}
	server.Close()
	if _, err := FetchDanmaku(t.Context(), server.Client(), addr, "", ""); err == nil {
		t.Fatal("expected offline error")
	}
}
