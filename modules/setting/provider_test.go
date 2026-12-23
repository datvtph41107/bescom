package setting

import (
	"slices"
	"testing"

	"github.com/datvtph41107/bescom/modules/log"
	"gopkg.in/ini.v1"
)

func TestWriterLevelLookup(t *testing.T) {
	for _, tc := range []struct {
		name, writer string
		want         log.Level
		invalid      bool
	}{
		{"inherited", "", log.ERROR, false},
		{"explicit", "LEVEL=debug", log.DEBUG, false},
		{"empty", "LEVEL=", log.UNDEFINED, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			t.Setenv("LOG_LEVEL", "error")
			data := []byte("[log]\nLEVEL=warn\nlogger.router.MODE=router\n[log.router]\nMODE=console\n" + tc.writer + "\n")
			file, err := ini.Load(data)
			if err != nil {
				t.Fatal(err)
			}
			mode, err := file.GetSection("log.router")
			if err != nil {
				t.Fatal(err)
			}
			local := slices.Contains(mode.KeyStrings(), "LEVEL")
			visible := mode.HasKey("LEVEL")
			key, err := mode.GetKey("LEVEL")
			if err != nil {
				t.Fatal(err)
			}
			raw := key.String()
			override, err := envValues(nil).logLevelOverride()
			if err != nil {
				t.Fatal(err)
			}
			got, err := loadLogFrom(file, log.INFO, override)
			t.Logf("HasKey=%t local=%t raw=%q override=%s", visible, local, raw, override)
			if !visible || local != (tc.writer != "") || (!local && raw != "warn") {
				t.Fatal("unexpected INI lookup")
			}
			if tc.invalid {
				if err == nil {
					t.Fatal("empty level accepted")
				}
				t.Log(err)
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.Router.Console == nil {
				t.Fatal("missing router writer")
			}
			actual := got.Router.Console.Mode.Level
			t.Logf("application=%s router=%s", got.Level, actual)
			if got.Level != log.ERROR || actual != tc.want {
				t.Fatal("unexpected thresholds")
			}
		})
	}
}

func TestINIMustStringChangesMemory(t *testing.T) {
	file, err := ini.Load([]byte("[log]\n"))
	if err != nil {
		t.Fatal(err)
	}
	sec, err := file.GetSection("log")
	if err != nil {
		t.Fatal(err)
	}
	before := sec.HasKey("LEVEL")
	key := sec.Key("LEVEL")
	afterKey := sec.HasKey("LEVEL")
	original := key.Value()
	key.MustString("info")
	t.Logf("before=%t afterKey=%t valueBefore=%q valueAfter=%q", before, afterKey, original, key.Value())
	if before || !afterKey || original != "" || key.Value() != "info" {
		t.Fatal("unexpected INI mutation")
	}
}
