package main

import (
	"strings"
	"testing"

	"github.com/jessevdk/go-flags"
)

func TestRecordData(t *testing.T) {
	ptr := func(s string) *string { return &s }
	tests := []struct {
		name    string
		data    *string
		encoded *string
		want    string
		wantErr string
	}{
		{name: "plain", data: ptr("aGVsbG8="), want: "aGVsbG8="},
		{name: "encoded", encoded: ptr("aGVsbG8="), want: "hello"},
		{name: "unicode", encoded: ptr("44GT44KT44Gr44Gh44Gv"), want: "こんにちは"},
		{name: "empty plain", data: ptr(""), want: ""},
		{name: "empty encoded", encoded: ptr(""), want: ""},
		{name: "missing", wantErr: "either --data or --data-base64 is required"},
		{name: "both", data: ptr(""), encoded: ptr(""), wantErr: "cannot be used together"},
		{name: "malformed", encoded: ptr("not base64"), wantErr: "invalid --data-base64"},
		{name: "missing padding", encoded: ptr("aGVsbG8"), wantErr: "invalid --data-base64"},
		{name: "invalid UTF-8", encoded: ptr("/w=="), wantErr: "decoded data must be UTF-8"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := recordData(tt.data, tt.encoded)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil || got != tt.want {
				t.Fatalf("recordData() = %q, %v; want %q, nil", got, err, tt.want)
			}
		})
	}
}

func TestRecordCommandsDataOptions(t *testing.T) {
	for _, command := range []string{"radd", "rset", "rdelete"} {
		for _, args := range [][]string{
			{"--data", "hello"},
			{"--data-base64", "aGVsbG8="},
		} {
			t.Run(command+"/"+args[0], func(t *testing.T) {
				var opts mainOpts
				var target interface{}
				switch command {
				case "radd":
					target = &opts.RAddCmd
				case "rset":
					target = &opts.RSetCmd
				case "rdelete":
					target = &opts.RDelCmd
				}
				parser := flags.NewParser(target, flags.None)
				parser.CommandHandler = func(_ flags.Commander, _ []string) error { return nil }
				_, err := parser.ParseArgs(append([]string{"--name", "test", "--type", "TXT"}, args...))
				if err != nil {
					t.Fatal(err)
				}
				var data, encoded *string
				switch command {
				case "radd":
					data, encoded = opts.RAddCmd.RData, opts.RAddCmd.RDataBase64
				case "rset":
					data, encoded = opts.RSetCmd.RData, opts.RSetCmd.RDataBase64
				case "rdelete":
					data, encoded = opts.RDelCmd.RData, opts.RDelCmd.RDataBase64
				}
				got, err := recordData(data, encoded)
				if err != nil || got != "hello" {
					t.Fatalf("recordData() = %q, %v; want hello, nil", got, err)
				}
			})
		}
	}
}

func TestRecordCommandsRejectInvalidDataBeforeAPI(t *testing.T) {
	for _, command := range []string{"radd", "rset", "rdelete"} {
		for _, args := range [][]string{
			nil,
			{"--data", "hello", "--data-base64", "aGVsbG8="},
			{"--data-base64", "invalid"},
		} {
			var opts mainOpts
			parser := flags.NewParser(&opts, flags.None)
			input := append([]string{command, "--name", "test", "--type", "TXT"}, args...)
			_, err := parser.ParseArgs(input)
			if err == nil || !(strings.Contains(err.Error(), "--data") && strings.Contains(err.Error(), "--data-base64")) {
				t.Errorf("%v: expected data option error, got %v", input, err)
			}
		}
	}
}
