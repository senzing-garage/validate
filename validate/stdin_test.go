package validate_test

import (
	"io"
	"os"
	"testing"

	"github.com/senzing-garage/validate/validate"
	"github.com/stretchr/testify/require"
)

func TestReadStdinPipe(t *testing.T) {
	const valid = `{"DATA_SOURCE":"TEST","RECORD_ID":"1"}`
	for _, sample := range []struct {
		name    string
		input   string
		summary string
	}{
		{"empty", "", "Validated 0 lines, 0 were bad"},
		{"valid without trailing newline", valid, "Validated 1 lines, 0 were bad"},
		{"mixed records", valid + "\n{}\n", "Validated 2 lines, 1 were bad"},
	} {
		t.Run(sample.name, func(t *testing.T) {
			reader, writer, err := os.Pipe()
			require.NoError(t, err)

			defer reader.Close()

			_, err = io.WriteString(writer, sample.input)
			require.NoError(t, err)
			require.NoError(t, writer.Close())

			output, err := os.CreateTemp(t.TempDir(), "stdout")
			require.NoError(t, err)

			defer output.Close()

			stdin, stdout := os.Stdin, os.Stdout
			defer func() { os.Stdin, os.Stdout = stdin, stdout }()

			os.Stdin, os.Stdout = reader, output

			validator := &validate.BasicValidate{}
			require.True(t, validator.ReadStdin())

			_, err = output.Seek(0, io.SeekStart)
			require.NoError(t, err)
			summary, err := io.ReadAll(output)
			require.NoError(t, err)
			require.Contains(t, string(summary), sample.summary)
		})
	}
}
