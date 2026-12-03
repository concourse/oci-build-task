package task

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOutputSpec(t *testing.T) {
	cases := []struct {
		name string
		cfg  Config
		want string
	}{
		{
			name: "default",
			cfg:  Config{},
			want: "type=docker,dest=/out/image.tar",
		},
		{
			name: "oci output",
			cfg:  Config{OutputOCI: true},
			want: "type=oci,dest=/out/image.tar",
		},
		{
			name: "multi-platform input forces oci output",
			cfg:  Config{ImagePlatform: "linux/amd64,linux/arm64"},
			want: "type=oci,dest=/out/image.tar",
		},
		{
			name: "uncompressed",
			cfg:  Config{OutputCompression: "uncompressed"},
			want: "type=docker,dest=/out/image.tar,compression=uncompressed",
		},
		{
			name: "gzip",
			cfg:  Config{OutputCompression: "gzip"},
			want: "type=docker,dest=/out/image.tar,compression=gzip",
		},
		{
			name: "estargz forces oci output",
			cfg:  Config{OutputCompression: "estargz"},
			want: "type=oci,dest=/out/image.tar,compression=estargz,oci-mediatypes=true",
		},
		{
			name: "zstd forces oci output",
			cfg:  Config{OutputCompression: "zstd"},
			want: "type=oci,dest=/out/image.tar,compression=zstd,oci-mediatypes=true",
		},
		{
			name: "estargz with force compression",
			cfg: Config{
				OutputCompression:      "estargz",
				OutputForceCompression: true,
			},
			want: "type=oci,dest=/out/image.tar,compression=estargz,force-compression=true,oci-mediatypes=true",
		},
		{
			name: "force compression without compression is ignored",
			cfg:  Config{OutputForceCompression: true},
			want: "type=docker,dest=/out/image.tar",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, tc.cfg.outputSpec("/out/image.tar"))
		})
	}
}

func TestValidate(t *testing.T) {
	cases := []struct {
		name    string
		cfg     Config
		wantErr bool
	}{
		{
			name: "no compression",
			cfg:  Config{},
		},
		{
			name: "uncompressed",
			cfg:  Config{OutputCompression: "uncompressed"},
		},
		{
			name: "gzip",
			cfg:  Config{OutputCompression: "gzip"},
		},
		{
			name: "estargz",
			cfg:  Config{OutputCompression: "estargz"},
		},
		{
			name: "zstd",
			cfg:  Config{OutputCompression: "zstd"},
		},
		{
			name: "force compression with gzip",
			cfg:  Config{OutputCompression: "gzip", OutputForceCompression: true},
		},
		{
			name: "force compression with estargz",
			cfg:  Config{OutputCompression: "estargz", OutputForceCompression: true},
		},
		{
			name: "force compression without compression",
			cfg:  Config{OutputForceCompression: true},
		},
		{
			name:    "unknown compression",
			cfg:     Config{OutputCompression: "lz4"},
			wantErr: true,
		},
		{
			name:    "compression value is case-sensitive",
			cfg:     Config{OutputCompression: "ESTARGZ"},
			wantErr: true,
		},
		{
			name:    "compression value must not contain a comma",
			cfg:     Config{OutputCompression: "estargz,oci-mediatypes=false"},
			wantErr: true,
		},
		{
			name:    "compression value must not have trailing whitespace",
			cfg:     Config{OutputCompression: "gzip "},
			wantErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.cfg.Validate()
			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestSanitizeForcesOCI(t *testing.T) {
	cases := []struct {
		name string
		cfg  Config
		want bool
	}{
		{
			name: "multi-platform",
			cfg:  Config{ImagePlatform: "linux/amd64,linux/arm64"},
			want: true,
		},
		{
			name: "estargz",
			cfg:  Config{OutputCompression: "estargz"},
			want: true,
		},
		{
			name: "zstd",
			cfg:  Config{OutputCompression: "zstd"},
			want: true,
		},
		{
			name: "single-platform gzip",
			cfg:  Config{ImagePlatform: "linux/amd64", OutputCompression: "gzip"},
			want: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.NoError(t, sanitize(&tc.cfg))
			require.Equal(t, tc.want, tc.cfg.OutputOCI)
		})
	}
}
