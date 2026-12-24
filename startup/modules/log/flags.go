package log

import "strings"

const (
	Ldate uint32 = 1 << iota
	Ltime
	Lmicroseconds
	Llongfile
	Lshortfile
	Lfuncname
	Lshortfuncname
	LUTC
	Llevelinitial
	Llevel
	Lgopid

	Lmedfile = Lshortfile | Llongfile

	LstdFlags = Ldate |
		Ltime |
		Lmedfile |
		Lshortfuncname |
		Llevelinitial
)

type Flags struct {
	defined bool
	flags   uint32
}

func (f Flags) Bits() uint32 {
	if !f.defined {
		return Ldefault
	}

	return f.flags
}

const Ldefault = LstdFlags

var flagFromString = map[string]uint32{
	"date":          Ldate,
	"time":          Ltime,
	"microseconds":  Lmicroseconds,
	"longfile":      Llongfile,
	"shortfile":     Lshortfile,
	"funcname":      Lfuncname,
	"shortfuncname": Lshortfuncname,
	"utc":           LUTC,
	"levelinitial":  Llevelinitial,
	"level":         Llevel,
	"gopid":         Lgopid,

	"medfile":  Lmedfile,
	"stdflags": LstdFlags,
}

func FlagsFromBits(bits uint32) Flags {
	return Flags{
		defined: true,
		flags:   bits,
	}
}

// FlagsFromString("Date, Time, ShortFile")
func FlagsFromString(from string, def ...uint32) Flags {
	from = strings.TrimSpace(from) // loại bỏ 2 khoảng trắng 2 đầu

	if from == "" && len(def) > 0 {
		return FlagsFromBits(def[0])
	}

	var flags uint32

	for flag := range strings.SplitSeq(
		strings.ToLower(from), ",", // ("date", " time", " shortfile")
	) {
		flags |= flagFromString[strings.TrimSpace(flag)] // -> tích lũy 00010011 -> 19
	}

	return FlagsFromBits(flags)
}
