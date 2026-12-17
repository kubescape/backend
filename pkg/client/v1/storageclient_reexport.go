package v1

import (
	"io"
	"time"

	"github.com/kubescape/backend/pkg/client/v1/storageclient"
	"github.com/kubescape/storage/pkg/apis/softwarecomposition/v1beta1"
)

// The gRPC storage client lives in pkg/client/v1/storageclient, so programs that need
// only the storage client don't link this package's other dependencies. The names
// below re-export it, so existing callers of pkg/client/v1 compile unchanged. New code
// should import pkg/client/v1/storageclient directly.

// ErrProfileUnchanged is storageclient.ErrProfileUnchanged; errors.Is matches either.
var ErrProfileUnchanged = storageclient.ErrProfileUnchanged

const (
	// ChecksumAlgorithmSHA256Prefix is storageclient.ChecksumAlgorithmSHA256Prefix.
	ChecksumAlgorithmSHA256Prefix = storageclient.ChecksumAlgorithmSHA256Prefix
	// ContainerProfileChecksumAnnotationKey is storageclient.ContainerProfileChecksumAnnotationKey.
	ContainerProfileChecksumAnnotationKey = storageclient.ContainerProfileChecksumAnnotationKey
	// DefaultGRPCPort is storageclient.DefaultGRPCPort.
	DefaultGRPCPort = storageclient.DefaultGRPCPort
	// DefaultGRPCSPort is storageclient.DefaultGRPCSPort.
	DefaultGRPCSPort = storageclient.DefaultGRPCSPort
)

type (
	// StorageClient is storageclient.StorageClient.
	StorageClient = storageclient.StorageClient
	// GRPCConfig is storageclient.GRPCConfig.
	GRPCConfig = storageclient.GRPCConfig
	// StorageClientOption is storageclient.StorageClientOption.
	StorageClientOption = storageclient.StorageClientOption
	// StorageClientOptions is storageclient.StorageClientOptions.
	StorageClientOptions = storageclient.StorageClientOptions
	// ProfileOption is storageclient.ProfileOption.
	ProfileOption = storageclient.ProfileOption
	// ProfileOptions is storageclient.ProfileOptions.
	ProfileOptions = storageclient.ProfileOptions
)

// NewStorageClient calls storageclient.NewStorageClient.
func NewStorageClient(grpcURL, accountID, accessKey, cluster string, opts ...StorageClientOption) (*StorageClient, error) {
	return storageclient.NewStorageClient(grpcURL, accountID, accessKey, cluster, opts...)
}

// ParseGRPCURL calls storageclient.ParseGRPCURL.
func ParseGRPCURL(grpcURL string) (*GRPCConfig, error) {
	return storageclient.ParseGRPCURL(grpcURL)
}

// MarshalSBOM calls storageclient.MarshalSBOM.
func MarshalSBOM(sbom *v1beta1.SBOMSyft) (io.Reader, error) {
	return storageclient.MarshalSBOM(sbom)
}

// UnmarshalSBOM calls storageclient.UnmarshalSBOM.
func UnmarshalSBOM(r io.Reader) (*v1beta1.SBOMSyft, error) {
	return storageclient.UnmarshalSBOM(r)
}

// WithCallTimeout calls storageclient.WithCallTimeout.
func WithCallTimeout(timeout time.Duration) StorageClientOption {
	return storageclient.WithCallTimeout(timeout)
}

// WithStorageTrace calls storageclient.WithStorageTrace.
func WithStorageTrace(enabled bool) StorageClientOption {
	return storageclient.WithStorageTrace(enabled)
}

// WithHostType calls storageclient.WithHostType.
func WithHostType(hostType string) StorageClientOption {
	return storageclient.WithHostType(hostType)
}

// WithHostID calls storageclient.WithHostID.
func WithHostID(hostID string) StorageClientOption {
	return storageclient.WithHostID(hostID)
}

// WithProfileRegion calls storageclient.WithProfileRegion.
func WithProfileRegion(region string) ProfileOption {
	return storageclient.WithProfileRegion(region)
}

// WithProfileCloudAccountIdentifier calls storageclient.WithProfileCloudAccountIdentifier.
func WithProfileCloudAccountIdentifier(cloudAccountIdentifier string) ProfileOption {
	return storageclient.WithProfileCloudAccountIdentifier(cloudAccountIdentifier)
}

// WithProfileKnownChecksum calls storageclient.WithProfileKnownChecksum.
func WithProfileKnownChecksum(checksum string) ProfileOption {
	return storageclient.WithProfileKnownChecksum(checksum)
}
