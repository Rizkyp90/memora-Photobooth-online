package services

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"memora/backend/internal/models"
)

func sess() models.PhotoSession {
	return models.PhotoSession{ID: "s", PhotoCount: 2, Photos: []models.Photo{{ID: "aaaa"}, {ID: "bbbb"}}}
}

func doc(elements string) json.RawMessage {
	return json.RawMessage(fmt.Sprintf(`{"version":1,"width":600,"height":1800,"elements":[%s]}`, elements))
}

func TestValidateDocument(t *testing.T) {
	good := doc(`{"id":"e1","type":"photo","photoId":"aaaa","x":10,"y":10,"width":500,"height":300,"rotation":0},{"id":"e2","type":"sticker","stickerId":4,"x":0,"y":0,"width":80,"height":80,"rotation":15},{"id":"e3","type":"text","text":"hi","fontFamily":"Caveat","x":5,"y":5,"width":200,"height":40,"rotation":0}`)
	if w, h, err := validateDocument(good, sess()); err != nil || w != 600 || h != 1800 {
		t.Fatalf("good document rejected: %v", err)
	}
	bad := map[string]json.RawMessage{
		"foreign photo": doc(`{"id":"e1","type":"photo","photoId":"zzzz","x":0,"y":0,"width":10,"height":10}`),
		"unknown type":  doc(`{"id":"e1","type":"script","x":0,"y":0,"width":10,"height":10}`),
		"duplicate id":  doc(`{"id":"e1","type":"sticker","x":0,"y":0,"width":10,"height":10},{"id":"e1","type":"sticker","x":0,"y":0,"width":10,"height":10}`),
		"bad id":        doc(`{"id":"a b<","type":"sticker","x":0,"y":0,"width":10,"height":10}`),
		"huge position": doc(`{"id":"e1","type":"sticker","x":99999999,"y":0,"width":10,"height":10}`),
		"negative size": doc(`{"id":"e1","type":"sticker","x":0,"y":0,"width":-5,"height":10}`),
		"long text":     doc(`{"id":"e1","type":"text","text":"` + strings.Repeat("a", 501) + `","x":0,"y":0,"width":10,"height":10}`),
		"wrong version": json.RawMessage(`{"version":2,"width":600,"height":1800,"elements":[]}`),
		"tiny canvas":   json.RawMessage(`{"version":1,"width":10,"height":10,"elements":[]}`),
		"not json":      json.RawMessage(`{nope`),
		"too large":     json.RawMessage(`{"version":1,"width":600,"height":1800,"pad":"` + strings.Repeat("x", maxDocumentBytes) + `","elements":[]}`),
	}
	for name, d := range bad {
		if _, _, err := validateDocument(d, sess()); !isInvalid(err) {
			t.Errorf("%s: expected invalid, got %v", name, err)
		}
	}
	many := make([]string, maxElements+1)
	for i := range many {
		many[i] = fmt.Sprintf(`{"id":"e%d","type":"sticker","x":0,"y":0,"width":1,"height":1}`, i)
	}
	if _, _, err := validateDocument(doc(strings.Join(many, ",")), sess()); !isInvalid(err) {
		t.Error("too many elements accepted")
	}
}
