package main

import "testing"

func TestLoadPlayerProfile(t *testing.T) {
	path := writeFixture(t, t.TempDir(), "player.json", `{"Extensions":{"ChallengeProgression":{
		"done":{"Completed":true,"CurrentState":"Success","Ticked":true},
		"pending":{"Completed":false,"CurrentState":"Start"}
	}}}`)
	profile, err := loadPlayerProfile(path)
	if err != nil {
		t.Fatal(err)
	}
	got := profile.Extensions.ChallengeProgression
	if len(got) != 2 || got["done"] != (ObjectiveStatus{Completed: true, CurrentState: "Success", Ticked: true}) || got["pending"].Completed {
		t.Fatalf("unexpected progression: %#v", got)
	}
}

func TestFindPlayerProfile(t *testing.T) {
	home := t.TempDir()
	if _, err := findPlayerProfile(home); err == nil {
		t.Fatal("expected an error when no profiles exist")
	}
	writeFixture(t, home, "peacock/userdata/users/notes.txt", "not a profile")
	if _, err := findPlayerProfile(home); err == nil {
		t.Fatal("non-JSON files must not be selected")
	}
	want := writeFixture(t, home, "peacock/userdata/users/player.json", `{}`)
	got, err := findPlayerProfile(home)
	if err != nil || got != want {
		t.Fatalf("got %q, %v; want %q", got, err, want)
	}
}
