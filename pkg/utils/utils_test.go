package utils

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseHost(t *testing.T) {
	t.Parallel()

	t.Run("should recognize http scheme", func(t *testing.T) {
		t.Parallel()

		const input = "http://localhost:7555"
		scheme, host, err := ParseHost(input)
		require.NoError(t, err)
		require.Equal(t, "http", scheme)
		require.Equal(t, "localhost:7555", host)
	})

	t.Run("should recognize https scheme", func(t *testing.T) {
		t.Parallel()

		const input = "https://localhost:7555"
		scheme, host, err := ParseHost(input)
		require.NoError(t, err)
		require.Equal(t, "https", scheme)
		require.Equal(t, "localhost:7555", host)
	})

	t.Run("should adopt https scheme by default", func(t *testing.T) {
		t.Parallel()

		const input = "portal-dev.armo.cloud"
		scheme, host, err := ParseHost(input)
		require.NoError(t, err)
		require.Equal(t, "https", scheme)
		require.Equal(t, "portal-dev.armo.cloud", host)
	})
}

func Test_ReadString(t *testing.T) {
	type args struct {
		rdr      io.Reader
		sizeHint int64
	}
	tests := []struct {
		name    string
		args    args
		want    string
		wantErr bool
	}{
		{
			name: "should return empty string if sizeHint is negative",
			args: args{
				rdr:      nil,
				sizeHint: -1,
			},
			want:    "",
			wantErr: false,
		},
		{
			name: "should return empty string if sizeHint is zero",
			args: args{
				rdr:      &io.LimitedReader{},
				sizeHint: 0,
			},
			want:    "",
			wantErr: false,
		},
		{
			name: "should return empty string if sizeHint is positive",
			args: args{
				rdr:      &io.LimitedReader{},
				sizeHint: 1,
			},
			want:    "",
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ReadString(tt.args.rdr, tt.args.sizeHint)
			if (err != nil) != tt.wantErr {
				t.Errorf("readString() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("readString() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestErrAPIReason(t *testing.T) {
	const reason = `{"error":"account is not active"}`
	tests := map[string]struct {
		handler http.HandlerFunc
		want    string
	}{
		"with Content-Length": {
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusForbidden)
				_, _ = io.WriteString(w, reason)
			},
			want: reason,
		},
		"chunked": {
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusForbidden)
				w.(http.Flusher).Flush()
				_, _ = io.WriteString(w, reason)
			},
			want: reason,
		},
		"compressed": {
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Encoding", "gzip")
				w.WriteHeader(http.StatusForbidden)
				zw := gzip.NewWriter(w)
				_, _ = io.WriteString(zw, reason)
				_ = zw.Close()
			},
			want: reason,
		},
		"long and chunked": {
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusForbidden)
				w.(http.Flusher).Flush()
				_, _ = io.WriteString(w, strings.Repeat("x", 5000))
			},
			want: strings.Repeat("x", 1024),
		},
		"no body": {
			handler: func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusForbidden) },
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			server := httptest.NewServer(tt.handler)
			defer server.Close()
			resp, err := http.Get(server.URL)
			require.NoError(t, err)

			require.EqualError(t, ErrAPI(resp), "http-error: '403 Forbidden', reason: '"+tt.want+"'")
		})
	}
}
