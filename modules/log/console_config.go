package log

// ConsoleConfig describes one optional stderr writer. A nil config disables it.
// The same config may be used on successive runs, but a writer cannot be reused.
type ConsoleConfig struct {
	Name string
	Mode WriterMode
}

func (c *ConsoleConfig) NewWriter() EventWriter {
	if c == nil {
		return nil
	}
	mode := c.Mode
	mode.WriterOption = WriterConsoleOption{Stderr: true}
	return NewEventWriterConsole(c.Name, mode)
}

// StartConsole installs the application logger. The caller owns shutdown.
func StartConsole(level Level) func() bool {
	app := ConsoleConfig{Name: "console-stderr", Mode: WriterMode{Level: level, Colorize: CanColorStderr}}
	return StartDefault(app.NewWriter())
}
