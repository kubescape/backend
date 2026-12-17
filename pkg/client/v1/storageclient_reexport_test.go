package v1

import (
	"errors"
	"testing"
	"time"

	"github.com/kubescape/backend/pkg/client/v1/storageclient"
	"github.com/kubescape/storage/pkg/apis/softwarecomposition/v1beta1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// Compile-time checks that the re-exported names are the storageclient types
// themselves (aliases), not copies, so values pass freely between the two packages.
var (
	_ *storageclient.StorageClient        = (*StorageClient)(nil)
	_ *storageclient.GRPCConfig           = (*GRPCConfig)(nil)
	_ storageclient.StorageClientOption   = StorageClientOption(nil)
	_ *storageclient.StorageClientOptions = (*StorageClientOptions)(nil)
	_ storageclient.ProfileOption         = ProfileOption(nil)
	_ *storageclient.ProfileOptions       = (*ProfileOptions)(nil)
)

func TestStorageClientReexports(t *testing.T) {
	assert.True(t, errors.Is(ErrProfileUnchanged, storageclient.ErrProfileUnchanged))
	assert.Equal(t, storageclient.ChecksumAlgorithmSHA256Prefix, ChecksumAlgorithmSHA256Prefix)
	assert.Equal(t, storageclient.ContainerProfileChecksumAnnotationKey, ContainerProfileChecksumAnnotationKey)
	assert.Equal(t, storageclient.DefaultGRPCPort, DefaultGRPCPort)
	assert.Equal(t, storageclient.DefaultGRPCSPort, DefaultGRPCSPort)

	cfg, err := ParseGRPCURL("grpcs://storage.example.com:443")
	require.NoError(t, err)
	want, err := storageclient.ParseGRPCURL("grpcs://storage.example.com:443")
	require.NoError(t, err)
	assert.Equal(t, want, cfg)

	client, err := NewStorageClient("grpc://storage.example.com:50051", "account", "key", "cluster",
		WithCallTimeout(time.Second), WithStorageTrace(false), WithHostType("lambda"), WithHostID("host-1"))
	require.NoError(t, err)
	assert.Equal(t, "account", client.GetAccountID())
	assert.Equal(t, "storage.example.com:50051", client.GetAddress())

	var opts ProfileOptions
	for _, o := range []ProfileOption{
		WithProfileRegion("eu-west-1"),
		WithProfileCloudAccountIdentifier("123456789012"),
		WithProfileKnownChecksum(ChecksumAlgorithmSHA256Prefix + "00"),
	} {
		o(&opts)
	}
	var wantOpts storageclient.ProfileOptions
	for _, o := range []storageclient.ProfileOption{
		storageclient.WithProfileRegion("eu-west-1"),
		storageclient.WithProfileCloudAccountIdentifier("123456789012"),
		storageclient.WithProfileKnownChecksum(storageclient.ChecksumAlgorithmSHA256Prefix + "00"),
	} {
		o(&wantOpts)
	}
	assert.Equal(t, wantOpts, opts)

	_, err = MarshalSBOM(nil)
	require.Error(t, err)
	in := &v1beta1.SBOMSyft{ObjectMeta: metav1.ObjectMeta{Name: "sbom"}}
	r, err := MarshalSBOM(in)
	require.NoError(t, err)
	out, err := UnmarshalSBOM(r)
	require.NoError(t, err)
	assert.Equal(t, "sbom", out.Name)
}
