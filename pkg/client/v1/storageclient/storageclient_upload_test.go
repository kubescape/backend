package storageclient

import (
	"bytes"
	"context"
	"io"
	"net"
	"testing"
	"time"

	"github.com/kubescape/backend/pkg/client/v1/proto"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

// earlyEndServer ends an upload after its first chunk, with a status or with a response.
type earlyEndServer struct {
	proto.UnimplementedStorageServiceServer
	err     error
	message string
}

func (s *earlyEndServer) PutSBOMStream(stream grpc.ClientStreamingServer[proto.PutSBOMChunk, proto.PutSBOMResponse]) error {
	if _, err := stream.Recv(); err != nil {
		return err
	}
	if s.err != nil {
		return s.err
	}
	return stream.SendAndClose(&proto.PutSBOMResponse{ErrorMessage: s.message})
}

func (s *earlyEndServer) SendContainerProfileStream(stream grpc.ClientStreamingServer[proto.ContainerProfileChunk, proto.SendContainerProfileResponse]) error {
	if _, err := stream.Recv(); err != nil {
		return err
	}
	if s.err != nil {
		return s.err
	}
	return stream.SendAndClose(&proto.SendContainerProfileResponse{ErrorMessage: s.message})
}

// An upload that the server ends before the last chunk makes Send return io.EOF. The
// caller must still get what the server said.
func TestStorageClient_UploadEndedByServer(t *testing.T) {
	// larger than the gRPC flow control window, so the client is still sending
	const payloadSize = 8 << 20

	uploads := map[string]func(context.Context, *StorageClient) (string, error){
		"PutSBOMStream": func(ctx context.Context, client *StorageClient) (string, error) {
			resp, err := client.PutSBOMStream(ctx, "sha256:abc", "v1", proto.SBOMSource_SBOM_SOURCE_UNSPECIFIED, bytes.NewReader(make([]byte, payloadSize)))
			return resp.GetErrorMessage(), err
		},
		"SendContainerProfileStream": func(ctx context.Context, client *StorageClient) (string, error) {
			profile := sampleContainerProfile()
			profile.Annotations = map[string]string{"large": string(bytes.Repeat([]byte("a"), payloadSize))}
			resp, err := client.SendContainerProfileStream(ctx, profile)
			return resp.GetErrorMessage(), err
		},
	}

	connect := func(t *testing.T, server *earlyEndServer) (context.Context, *StorageClient) {
		listener := bufconn.Listen(1 << 20)
		grpcServer := grpc.NewServer()
		proto.RegisterStorageServiceServer(grpcServer, server)
		go func() { _ = grpcServer.Serve(listener) }()
		t.Cleanup(grpcServer.Stop)
		conn, err := grpc.NewClient("passthrough:///bufnet",
			grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }),
			grpc.WithTransportCredentials(insecure.NewCredentials()))
		require.NoError(t, err)
		t.Cleanup(func() { _ = conn.Close() })
		client, err := NewStorageClient("grpc://example.com:50051", "account", "key", "cluster")
		require.NoError(t, err)
		client.conn, client.protoClient = conn, proto.NewStorageServiceClient(conn)
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		t.Cleanup(cancel)
		return ctx, client
	}

	for name, upload := range uploads {
		t.Run(name+" status", func(t *testing.T) {
			ctx, client := connect(t, &earlyEndServer{err: status.Error(codes.PermissionDenied, "access key is not valid")})
			_, err := upload(ctx, client)
			require.Error(t, err)
			assert.NotErrorIs(t, err, io.EOF)
			assert.Equal(t, codes.PermissionDenied, status.Code(err))
			assert.ErrorContains(t, err, "access key is not valid")
		})
		t.Run(name+" response", func(t *testing.T) {
			ctx, client := connect(t, &earlyEndServer{message: "quota exceeded"})
			message, err := upload(ctx, client)
			require.NoError(t, err)
			assert.Equal(t, "quota exceeded", message)
		})
	}
}
