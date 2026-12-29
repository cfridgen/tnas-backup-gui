package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRcloneConfRoundtrip(t *testing.T) {
	dir := t.TempDir()
	app := &App{cfg: &Config{StateDir: dir}}
	if err := app.confSet("od", [][2]string{{"type", "onedrive"}, {"token", `{"a":"b = c"}`}}); err != nil {
		t.Fatal(err)
	}
	if err := app.confSet("gd", [][2]string{{"type", "drive"}, {"scope", driveScope}}); err != nil {
		t.Fatal(err)
	}
	if err := app.confSet("od_crypt", [][2]string{{"type", "crypt"}, {"remote", "od:TNAS-verschluesselt"}}); err != nil {
		t.Fatal(err)
	}
	if err := app.confDelete("od", "od_crypt"); err != nil {
		t.Fatal(err)
	}
	secs, order := app.confSections()
	if len(order) != 1 || order[0] != "gd" || secs["gd"][1][1] != driveScope {
		t.Fatalf("unerwartet: %v %v", order, secs)
	}
	fi, _ := os.Stat(filepath.Join(dir, "rclone.conf"))
	if fi.Mode().Perm() != 0600 {
		t.Fatalf("Rechte %v", fi.Mode().Perm())
	}
	// Token mit " = " im Wert bleibt erhalten
	_ = app.confSet("x", [][2]string{{"token", `{"a":"b = c"}`}})
	secs, _ = app.confSections()
	if secs["x"][0][1] != `{"a":"b = c"}` {
		t.Fatalf("Token verändert: %q", secs["x"][0][1])
	}
}

func TestCloudNames(t *testing.T) {
	for n, ok := range map[string]bool{"onedrive": true, "gdrive": true, "a": false, "Onedrive": false, "x y": false, "od_crypt": true} {
		if cloudNameRe.MatchString(n) != ok {
			t.Errorf("%q: erwartet %v", n, ok)
		}
	}
}

func TestCloudExtraSources(t *testing.T) {
	d := t.TempDir()
	bd := filepath.Join(d, "OMV-Backup")
	os.MkdirAll(filepath.Join(bd, "Dokumente"), 0755)
	os.MkdirAll(filepath.Join(d, "Nur-auf-TNAS"), 0755)
	c := defaultConfig()
	app := &App{cfg: &c}
	app.cfg.DataDir, app.cfg.BackupDir, app.cfg.SnapshotDir = d, bd, filepath.Join(d, ".snapshots")
	app.cfg.CloudExtraSources = map[string]string{"Nur-auf-TNAS": filepath.Join(d, "Nur-auf-TNAS"),
		"fehlt": filepath.Join(d, "gibtsnicht"), "aussen": "/etc", "bad name": filepath.Join(d, "Nur-auf-TNAS")}
	got := strings.Join(app.cloudSources(), ",")
	if got != "Dokumente,Nur-auf-TNAS" {
		t.Fatalf("Quellen = %q", got)
	}
	if p := app.sourcePath("Nur-auf-TNAS"); p != filepath.Join(d, "Nur-auf-TNAS") {
		t.Fatalf("sourcePath = %q", p)
	}
}

func TestCloudNightWindow(t *testing.T) {
	loc := time.Local
	at := func(h, m int) time.Time { return time.Date(2026, 12, 30, h, m, 0, 0, loc) }
	six := 6 * time.Hour
	cases := []struct {
		now  time.Time
		stop string
		want time.Duration
	}{
		{at(2, 54), "06:45", 3*time.Hour + 41*time.Minute}, // 06:45 − 10 min Nachfrist
		{at(23, 0), "06:45", six},                          // Stoppzeit weiter weg als max
		{at(6, 40), "06:45", 0},                            // zu spät gestartet
		{at(2, 54), "", six},
		{at(2, 54), "kaputt", six},
		{at(7, 0), "06:45", six}, // tagsüber von Hand: nächste 06:45 ist morgen
	}
	for _, c := range cases {
		if got := cloudNightWindow(c.now, six, c.stop); got != c.want {
			t.Errorf("%s stop=%q: %v, erwartet %v", c.now.Format("15:04"), c.stop, got, c.want)
		}
	}
}
