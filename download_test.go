package pufferpanel

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_parseDispositionHeader(t *testing.T) {
	tests := []struct {
		name string
		args string
		want string
	}{
		{
			name: "simple",
			args: "attachment; filename=\"example.zip\"",
			want: "example.zip",
		},
		{
			name: "simple with just filename",
			args: "filename=\"example.zip\"",
			want: "example.zip",
		},
		{
			name: "nothing",
			args: "",
			want: "",
		},
		{
			name: "empty",
			args: "filename=",
			want: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equalf(t, tt.want, parseDispositionHeader(tt.args), "parseDispositionHeader(%v)", tt.args)
		})
	}
}
