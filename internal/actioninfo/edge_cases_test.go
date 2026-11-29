package actioninfo

import (
	"bytes"
	"errors"
	"io"
	"log"
	"os"
	"reflect"
	"strings"
	"testing"
)

type recordingParser struct {
	current string
	parsed  []string
	actions []string
}

func (p *recordingParser) Parse(data string) error {
	p.parsed = append(p.parsed, data)
	if data == "bad-parse" {
		return errors.New("parse failed")
	}
	p.current = data
	return nil
}

func (p *recordingParser) ActionInfo() (string, error) {
	p.actions = append(p.actions, p.current)
	if p.current == "bad-action" {
		return "", errors.New("action failed")
	}
	return p.current, nil
}

func TestInfoContinuesAfterErrors(t *testing.T) {
	var logged bytes.Buffer
	oldOutput, oldFlags := log.Writer(), log.Flags()
	log.SetOutput(&logged)
	log.SetFlags(0)
	t.Cleanup(func() {
		log.SetOutput(oldOutput)
		log.SetFlags(oldFlags)
	})

	readEnd, writeEnd, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	oldStdout := os.Stdout
	os.Stdout = writeEnd
	t.Cleanup(func() {
		os.Stdout = oldStdout
		readEnd.Close()
		writeEnd.Close()
	})

	parser := &recordingParser{}
	dataset := []string{"first", "bad-parse", "bad-action", "last"}
	Info(dataset, parser)
	if err := writeEnd.Close(); err != nil {
		t.Fatal(err)
	}
	output, err := io.ReadAll(readEnd)
	if err != nil {
		t.Fatal(err)
	}
	if string(output) != "first\nlast\n" {
		t.Errorf("output = %q", output)
	}
	if !reflect.DeepEqual(parser.parsed, dataset) {
		t.Errorf("parsed = %v", parser.parsed)
	}
	if !reflect.DeepEqual(parser.actions, []string{"first", "bad-action", "last"}) {
		t.Errorf("ActionInfo calls = %v", parser.actions)
	}
	if !strings.Contains(logged.String(), "parse failed") || !strings.Contains(logged.String(), "action failed") {
		t.Errorf("errors were not logged: %q", logged.String())
	}
}
