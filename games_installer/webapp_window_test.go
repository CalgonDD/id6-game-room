package main

import (
	"errors"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestWindowReportKeepsSmallReportsWhole(t *testing.T) {
	got := windowReport("Saved to X", "=== a ===\nline")
	if got != "Saved to X\n\n=== a ===\nline" {
		t.Fatalf("small report changed: %q", got)
	}
}

func TestWindowReportCapsBigReportsAtALineBreak(t *testing.T) {
	report := strings.Repeat("0123456789 abcdefghij\n", 40000) // ~880 KB, like a full pull
	got := windowReport("Saved to X", report)
	if len(got) > diagnosticsWindowLimit+400 {
		t.Fatalf("window text is %d bytes", len(got))
	}
	if !strings.HasPrefix(got, "Saved to X\n\n0123456789") || !strings.Contains(got, "report.txt in the folder above") {
		t.Fatalf("missing summary or pointer: %q", got[len(got)-200:])
	}
	shown := got[len("Saved to X\n\n"):strings.Index(got, "\n\n... (")]
	if strings.Count(shown, "\n")+1 != strings.Count(shown+"\n", "\n") || !strings.HasSuffix(shown, "abcdefghij") {
		t.Fatalf("not cut at a line break: %q", shown[len(shown)-40:])
	}
}

func TestTermsAreAskedOncePerInstallerVersion(t *testing.T) {
	isolateConfig(t)
	old := buildLabel
	defer func() { buildLabel = old }()
	buildLabel = "Game Room v1"
	a := &app{}
	if data, _ := a.bootstrap(); data.Agreed {
		t.Fatal("agreed before anyone was asked")
	}
	if _, err := a.agree(); err != nil {
		t.Fatal(err)
	}
	clearSavedConnection()
	if data, _ := a.bootstrap(); !data.Agreed {
		t.Fatal("asked again for the same version")
	}
	buildLabel = "Game Room v2"
	if data, _ := a.bootstrap(); data.Agreed {
		t.Fatal("a new version must ask again")
	}
}

// Everything the installer saves goes in its own folder.
func TestSettingsLiveInGameRoomsOwnFolder(t *testing.T) {
	dir := isolateConfig(t)
	if err := saveConnection(savedConnection{Head: "169.254.1.2"}, ""); err != nil {
		t.Fatal(err)
	}
	if err := saveTermsAgreed(); err != nil {
		t.Fatal(err)
	}
	logAction("test")
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 || entries[0].Name() != "ID6GameRoom" {
		t.Fatalf("wrote %v, %v", entries, err)
	}
}

func TestTheUsualAddressAndPasswordAreFilledIn(t *testing.T) {
	isolateConfig(t)
	a := &app{}
	if data, _ := a.bootstrap(); data.Head != mainHead || data.Password != bavarianPassword || data.Remembered {
		t.Fatalf("defaults: %+v", data)
	}
	if err := saveConnection(savedConnection{Head: "169.254.1.2"}, "their own"); err != nil {
		t.Fatal(err)
	}
	if data, _ := a.bootstrap(); data.Head != "169.254.1.2" || data.Password != "their own" {
		t.Fatalf("remembered: %+v", data)
	}
}

func TestEveryReasonHasItsTexts(t *testing.T) {
	for _, c := range []struct {
		err  error
		want string
	}{
		{errors.New("ssh: unable to authenticate"), "password"},
		{errors.New("could not reach head unit SSH: connection refused"), "locked"},
		{errors.New("could not reach head unit SSH: i/o timeout"), "noreply"},
		{errors.New("ssh: handshake failed: EOF"), "slow"},
		{because("nopassword", errors.New("x")), "nopassword"},
		{errors.New("something else"), "unknown"},
	} {
		if got, _ := connectProblem(c.err); got != c.want {
			t.Errorf("%v: %s, want %s", c.err, got, c.want)
		}
	}
	page, err := webAssets.ReadFile("web/app.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"install.go", "problem.go", "enet.go", "vehicle_actions.go"} {
		source, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range regexp.MustCompile(`(?:Problem(?:, \w+\.Vars)? = |because\(|return )"([a-z]+)"`).FindAllSubmatch(source, -1) {
			if !strings.Contains(string(page), "\n  "+string(m[1])+": {tips:") {
				t.Errorf("%s: the page has no box for %q", file, m[1])
			}
		}
	}
}

func TestAddFlashOnlyReportsWhatTheCarSaid(t *testing.T) {
	var known, unknown inspection
	known.addFlash(flashInfo{ok: true, totalMB: 492, freeMB: 120.6})
	if known.TotalMB != 492 || known.FreeMB != 120 || !strings.Contains(known.Result, "of 492 MB") {
		t.Fatalf("known: %+v", known)
	}
	unknown.addFlash(flashInfo{})
	if unknown.TotalMB != 0 || !strings.Contains(unknown.Result, "unavailable") {
		t.Fatalf("unknown: %+v", unknown)
	}
}
