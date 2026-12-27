package main

import (
	"encoding/json"
	"testing"
)

func TestMsgMetaRoundTrip(t *testing.T) {
	orig := MsgMeta{"filename": "README.md"}
	b, err := json.Marshal(orig)
	if err != nil {
		t.Fatal(err)
	}
	var back MsgMeta
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatal(err)
	}
	if back["filename"] != "README.md" {
		t.Fatalf("got %v", back)
	}
}
