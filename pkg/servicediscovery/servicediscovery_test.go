package servicediscovery

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kubescape/backend/pkg/servicediscovery/schema"
	v1 "github.com/kubescape/backend/pkg/servicediscovery/v1"
	v2 "github.com/kubescape/backend/pkg/servicediscovery/v2"
	v3 "github.com/kubescape/backend/pkg/servicediscovery/v3"
	v4 "github.com/kubescape/backend/pkg/servicediscovery/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// v1
var _ schema.IServiceDiscoveryServer = &v1.ServiceDiscoveryServerV1{}
var _ schema.IServiceDiscoveryClient = &v1.ServiceDiscoveryClientV1{}

// v2
var _ schema.IServiceDiscoveryServer = &v2.ServiceDiscoveryServerV2{}
var _ schema.IServiceDiscoveryClient = &v2.ServiceDiscoveryClientV2{}

// v3
var _ schema.IServiceDiscoveryServer = &v3.ServiceDiscoveryServerV3{}
var _ schema.IServiceDiscoveryClient = &v3.ServiceDiscoveryClientV3{}

// v4
var _ schema.IServiceDiscoveryServer = &v4.ServiceDiscoveryServerV4{}
var _ schema.IServiceDiscoveryClient = &v4.ServiceDiscoveryClientV4{}

var testUrl string
var testVersion string

func init() {
	flag.StringVar(&testUrl, "url", "", "Service Discovery Server To Test Against")
	flag.StringVar(&testVersion, "version", "", "Service Discovery Version To Test Against")
}

func TestServiceDiscoveryClientV1(t *testing.T) {
	flag.Parse()
	if testUrl == "" {
		t.Skip("skipping test because no URL was provided")
	}

	if testVersion != "v1" {
		t.Skip()
	}

	client, err := v1.NewServiceDiscoveryClientV1(testUrl)
	if err != nil {
		t.Fatalf("failed to create client: %s", err.Error())
	}
	sdUrl := client.GetServiceDiscoveryUrl()
	t.Logf("testing URL: %s", sdUrl)
	services, err := GetServices(client)
	if err != nil {
		assert.FailNowf(t, fmt.Sprintf("failed to get services from url: %s (HTTP GET)", sdUrl), err.Error())
	}

	assert.NotNil(t, services)
	assert.NotEmpty(t, services.GetApiServerUrl())
	assert.NotEmpty(t, services.GetGatewayUrl())
	assert.NotEmpty(t, services.GetMetricsUrl())
	assert.NotEmpty(t, services.GetReportReceiverHttpUrl())
	assert.NotEmpty(t, services.GetReportReceiverWebsocketUrl())
}

func TestServiceDiscoveryFileV1(t *testing.T) {
	file := v1.NewServiceDiscoveryFileV1("testdata/v1.json")
	services, err := GetServices(file)
	if err != nil {
		assert.FailNowf(t, "failed to get services from file: %s", err.Error())
	}

	assert.NotNil(t, services)
	assert.NotEmpty(t, services.GetApiServerUrl())
	assert.NotEmpty(t, services.GetGatewayUrl())
	assert.NotEmpty(t, services.GetMetricsUrl())
	assert.NotEmpty(t, services.GetReportReceiverHttpUrl())
	assert.NotEmpty(t, services.GetReportReceiverWebsocketUrl())
}

func TestServiceDiscoveryStreamV1(t *testing.T) {
	stream := []byte("{\"version\": \"v1\",\"response\": {\"event-receiver-http\": \"https://er-test.com\",\"event-receiver-ws\": \"wss://er-test.com\",\"gateway\": \"https://gw.test.com\",\"api-server\": \"https://api.test.com\",\"metrics\": \"https://metrics.test.com\"}}")
	services, err := GetServices(
		v1.NewServiceDiscoveryStreamV1(stream),
	)
	if err != nil {
		assert.FailNowf(t, "failed to get services from stream: %s", err.Error())
	}

	assert.NotNil(t, services)
	assert.NotEmpty(t, services.GetApiServerUrl())
	assert.NotEmpty(t, services.GetGatewayUrl())
	assert.NotEmpty(t, services.GetMetricsUrl())
	assert.NotEmpty(t, services.GetReportReceiverHttpUrl())
	assert.NotEmpty(t, services.GetReportReceiverWebsocketUrl())
}

func TestServiceDiscoveryClientV2(t *testing.T) {
	flag.Parse()
	if testUrl == "" {
		t.Skip("skipping test because no URL was provided")
	}
	if testVersion != "v2" {
		t.Skip()
	}

	client, err := v2.NewServiceDiscoveryClientV2(testUrl)
	if err != nil {
		t.Fatalf("failed to create client: %s", err.Error())
	}
	sdUrl := client.GetServiceDiscoveryUrl()
	t.Logf("testing URL: %s", sdUrl)
	services, err := GetServices(client)
	if err != nil {
		assert.FailNowf(t, fmt.Sprintf("failed to get services from url: %s (HTTP GET)", sdUrl), err.Error())
	}

	assert.NotNil(t, services)
	assert.NotEmpty(t, services.GetApiServerUrl())
	assert.NotEmpty(t, services.GetMetricsUrl())
	assert.NotEmpty(t, services.GetGatewayUrl())
	assert.NotEmpty(t, services.GetReportReceiverHttpUrl())
	assert.NotEmpty(t, services.GetReportReceiverWebsocketUrl())
	assert.NotEmpty(t, services.GetSynchronizerUrl())
}

func TestServiceDiscoveryFileV2(t *testing.T) {
	file := v2.NewServiceDiscoveryFileV2("testdata/v2.json")
	services, err := GetServices(file)
	if err != nil {
		assert.FailNowf(t, "failed to get services from file: %s", err.Error())
	}

	assert.NotNil(t, services)
	assert.NotEmpty(t, services.GetApiServerUrl())
	assert.NotEmpty(t, services.GetGatewayUrl())
	assert.NotEmpty(t, services.GetMetricsUrl())
	assert.NotEmpty(t, services.GetReportReceiverHttpUrl())
	assert.NotEmpty(t, services.GetReportReceiverWebsocketUrl())
	assert.NotEmpty(t, services.GetSynchronizerUrl())
}

func TestServiceDiscoveryStreamV2(t *testing.T) {
	stream := []byte("{\"version\": \"v2\",\"response\": {\"event-receiver-http\": \"https://er-test.com\",\"event-receiver-ws\": \"wss://er-test.com\",\"gateway\": \"https://gw.test.com\",\"api-server\": \"https://api.test.com\",\"metrics\": \"https://metrics.test.com\", \"synchronizer\": \"wss://synchronizer.test.com\"}}")
	services, err := GetServices(
		v2.NewServiceDiscoveryStreamV2(stream),
	)
	if err != nil {
		assert.FailNowf(t, "failed to get services from stream: %s", err.Error())
	}

	assert.NotNil(t, services)
	assert.NotEmpty(t, services.GetApiServerUrl())
	assert.NotEmpty(t, services.GetGatewayUrl())
	assert.NotEmpty(t, services.GetMetricsUrl())
	assert.NotEmpty(t, services.GetReportReceiverHttpUrl())
	assert.NotEmpty(t, services.GetReportReceiverWebsocketUrl())
	assert.NotEmpty(t, services.GetSynchronizerUrl())
}

func TestServiceDiscoveryClientV3(t *testing.T) {
	flag.Parse()
	if testUrl == "" {
		t.Skip("skipping test because no URL was provided")
	}
	if testVersion != "v3" {
		t.Skip()
	}

	client, err := v3.NewServiceDiscoveryClientV3(testUrl)
	if err != nil {
		t.Fatalf("failed to create client: %s", err.Error())
	}
	sdUrl := client.GetServiceDiscoveryUrl()
	t.Logf("testing URL: %s", sdUrl)
	services, err := GetServices(client)
	if err != nil {
		assert.FailNowf(t, fmt.Sprintf("failed to get services from url: %s (HTTP GET)", sdUrl), err.Error())
	}

	assert.NotNil(t, services)

	// deprecated methods
	assert.Panics(t, func() { services.GetReportReceiverWebsocketUrl() })
	assert.Panics(t, func() { services.GetGatewayUrl() })

	// supported methods
	assert.NotEmpty(t, services.GetApiServerUrl())
	assert.NotEmpty(t, services.GetMetricsUrl())
	assert.NotEmpty(t, services.GetReportReceiverHttpUrl())
	assert.NotEmpty(t, services.GetSynchronizerUrl())
	assert.NotEmpty(t, services.GetStorageUrl())

}

func TestServiceDiscoveryClientV3URL(t *testing.T) {
	tests := []struct {
		name    string
		address string
		scheme  string
		host    string
		prefix  string
	}{
		{"https host", "https://x.y.z", "https", "x.y.z", ""},
		{"default scheme", "x.y.z", "https", "x.y.z", ""},
		{"path prefix", "https://x.y.z/ks-multi-hub", "https", "x.y.z", "/ks-multi-hub"},
		{"trailing slash", "x.y.z/", "https", "x.y.z", ""},
		{"HTTPS trailing slash", "https://x.y.z/", "https", "x.y.z", ""},
		{"prefix trailing slash", "https://x.y.z/kubescape/", "https", "x.y.z", "/kubescape"},
		{"nested prefix", "https://x.y.z/gateway/kubescape/", "https", "x.y.z", "/gateway/kubescape"},
		{"schemeless prefix", "x.y.z/kubescape/", "https", "x.y.z", "/kubescape"},
		{"HTTP and port", "http://localhost:8080/kubescape/", "http", "localhost:8080", "/kubescape"},
		{"schemeless port", "localhost:8080/kubescape/", "https", "localhost:8080", "/kubescape"},
		{"IPv6", "https://[::1]:8080/kubescape/", "https", "[::1]:8080", "/kubescape"},
		{"escaped space", "https://x.y.z/team%20one/", "https", "x.y.z", "/team%20one"},
		{"escaped slash", "https://x.y.z/team%2Fone/", "https", "x.y.z", "/team%2Fone"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := v3.NewServiceDiscoveryClientV3(tt.address)
			require.NoError(t, err)
			assert.Equal(t, tt.scheme, client.GetScheme())
			assert.Equal(t, tt.host, client.GetHost())
			assert.Equal(t, tt.scheme+"://"+tt.host+tt.prefix+v3.ServiceDiscoveryPathV3, client.GetServiceDiscoveryUrl())
		})
	}
}

func TestServiceDiscoveryClientV3InvalidURL(t *testing.T) {
	for _, address := range []string{"", "https://", "https:///kubescape", "https://x.y.z/%zz", "https://x.y.z:invalid/kubescape"} {
		t.Run(address, func(t *testing.T) {
			client, err := v3.NewServiceDiscoveryClientV3(address)
			require.Error(t, err)
			assert.Nil(t, client)
		})
	}
}

func TestServiceDiscoveryClientV3PrefixedRequest(t *testing.T) {
	for _, prefix := range []string{"/ks-multi-hub", "/kubescape/", "/team%2Fone/"} {
		t.Run(prefix, func(t *testing.T) {
			requests := make(chan string, 1)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests <- r.URL.EscapedPath()
				w.Header().Set("Content-Type", "application/json")
				_, _ = io.WriteString(w, `{"version":"v3","response":{"api-server":"https://api.example.com"}}`)
			}))
			t.Cleanup(server.Close)

			client, err := v3.NewServiceDiscoveryClientV3(server.URL + prefix)
			require.NoError(t, err)
			services, err := GetServices(client)
			require.NoError(t, err)
			assert.Equal(t, "https://api.example.com", services.GetApiServerUrl())
			select {
			case path := <-requests:
				assert.Equal(t, strings.TrimRight(prefix, "/")+v3.ServiceDiscoveryPathV3, path)
			default:
				t.Fatal("discovery request did not reach the server")
			}
		})
	}
}

func TestServiceDiscoveryFileV3(t *testing.T) {
	file := v3.NewServiceDiscoveryFileV3("testdata/v3.json")
	services, err := GetServices(file)
	if err != nil {
		assert.FailNowf(t, "failed to get services from file: %s", err.Error())
	}

	assert.NotNil(t, services)

	// deprecated methods
	assert.Panics(t, func() { services.GetReportReceiverWebsocketUrl() })
	assert.Panics(t, func() { services.GetGatewayUrl() })

	// supported methods
	assert.NotEmpty(t, services.GetApiServerUrl())
	assert.NotEmpty(t, services.GetMetricsUrl())
	assert.NotEmpty(t, services.GetReportReceiverHttpUrl())
	assert.NotEmpty(t, services.GetSynchronizerUrl())
	assert.NotEmpty(t, services.GetStorageUrl())
	// otel-events lives in v4: v3 never carries it
	assert.Empty(t, services.GetOtelEventsUrl())
}

func TestServiceDiscoveryStreamV3(t *testing.T) {
	stream := []byte("{\"version\": \"v3\",\"response\": {\"storage\":\"https://grpc.test.com\",\"event-receiver-http\": \"https://er-test.com\",\"api-server\": \"https://api.test.com\",\"metrics\": \"https://metrics.test.com\", \"synchronizer\": \"wss://synchronizer.test.com\"}}")
	services, err := GetServices(
		v3.NewServiceDiscoveryStreamV3(stream),
	)
	if err != nil {
		assert.FailNowf(t, "failed to get services from stream: %s", err.Error())
	}

	assert.NotNil(t, services)
	// deprecated methods
	assert.Panics(t, func() { services.GetReportReceiverWebsocketUrl() })
	assert.Panics(t, func() { services.GetGatewayUrl() })

	// supported methods
	assert.NotEmpty(t, services.GetApiServerUrl())
	assert.NotEmpty(t, services.GetMetricsUrl())
	assert.NotEmpty(t, services.GetReportReceiverHttpUrl())
	assert.NotEmpty(t, services.GetSynchronizerUrl())
	assert.NotEmpty(t, services.GetStorageUrl())
	assert.Empty(t, services.GetOtelEventsUrl())
}

func TestServiceDiscoveryClientV4(t *testing.T) {
	flag.Parse()
	if testUrl == "" {
		t.Skip("skipping test because no URL was provided")
	}
	if testVersion != "v4" {
		t.Skip()
	}

	client, err := v4.NewServiceDiscoveryClientV4(testUrl)
	if err != nil {
		t.Fatalf("failed to create client: %s", err.Error())
	}
	sdUrl := client.GetServiceDiscoveryUrl()
	t.Logf("testing URL: %s", sdUrl)
	services, err := GetServices(client)
	if err != nil {
		assert.FailNowf(t, fmt.Sprintf("failed to get services from url: %s (HTTP GET)", sdUrl), err.Error())
	}

	assert.NotNil(t, services)

	// deprecated methods
	assert.Panics(t, func() { services.GetReportReceiverWebsocketUrl() })
	assert.Panics(t, func() { services.GetGatewayUrl() })

	// supported methods
	assert.NotEmpty(t, services.GetApiServerUrl())
	assert.NotEmpty(t, services.GetMetricsUrl())
	assert.NotEmpty(t, services.GetReportReceiverHttpUrl())
	assert.NotEmpty(t, services.GetSynchronizerUrl())
	assert.NotEmpty(t, services.GetStorageUrl())
	// otel-events is optional: a backend without the collector omits it
}

func TestServiceDiscoveryFileV4(t *testing.T) {
	file := v4.NewServiceDiscoveryFileV4("testdata/v4.json")
	services, err := GetServices(file)
	if err != nil {
		assert.FailNowf(t, "failed to get services from file: %s", err.Error())
	}

	assert.NotNil(t, services)

	// deprecated methods
	assert.Panics(t, func() { services.GetReportReceiverWebsocketUrl() })
	assert.Panics(t, func() { services.GetGatewayUrl() })

	// supported methods
	assert.NotEmpty(t, services.GetApiServerUrl())
	assert.NotEmpty(t, services.GetMetricsUrl())
	assert.NotEmpty(t, services.GetReportReceiverHttpUrl())
	assert.NotEmpty(t, services.GetSynchronizerUrl())
	assert.NotEmpty(t, services.GetStorageUrl())
	assert.Equal(t, "otel-events.test.com:443", services.GetOtelEventsUrl())
}

func TestServiceDiscoveryStreamV4(t *testing.T) {
	stream := []byte("{\"version\": \"v4\",\"response\": {\"storage\":\"https://grpc.test.com\",\"event-receiver-http\": \"https://er-test.com\",\"api-server\": \"https://api.test.com\",\"metrics\": \"https://metrics.test.com\", \"synchronizer\": \"wss://synchronizer.test.com\"}}")
	services, err := GetServices(
		v4.NewServiceDiscoveryStreamV4(stream),
	)
	if err != nil {
		assert.FailNowf(t, "failed to get services from stream: %s", err.Error())
	}

	assert.NotNil(t, services)
	// deprecated methods
	assert.Panics(t, func() { services.GetReportReceiverWebsocketUrl() })
	assert.Panics(t, func() { services.GetGatewayUrl() })

	// supported methods
	assert.NotEmpty(t, services.GetApiServerUrl())
	assert.NotEmpty(t, services.GetMetricsUrl())
	assert.NotEmpty(t, services.GetReportReceiverHttpUrl())
	assert.NotEmpty(t, services.GetSynchronizerUrl())
	assert.NotEmpty(t, services.GetStorageUrl())
	// otel-events is optional: absent in the stream above, so it parses to empty
	assert.Empty(t, services.GetOtelEventsUrl())
}

func TestServiceDiscoveryServerV4OtelEventsOmittedWhenUnset(t *testing.T) {
	withOtel := v4.NewServiceDiscoveryServerV4(v4.ServicesV4{
		EventReceiverHttpUrl: "https://er-test.com",
		ApiServerUrl:         "https://api.test.com",
		MetricsUrl:           "metrics.test.com:443",
		SynchronizerUrl:      "wss://synchronizer.test.com",
		StorageUrl:           "grpcs://grpc.test.com:443",
		OtelEventsUrl:        "otel-events.test.com:443",
	})
	assert.Contains(t, string(withOtel.GetResponse()), `"otel-events":"otel-events.test.com:443"`)

	withoutOtel := v4.NewServiceDiscoveryServerV4(v4.ServicesV4{
		EventReceiverHttpUrl: "https://er-test.com",
		ApiServerUrl:         "https://api.test.com",
		MetricsUrl:           "metrics.test.com:443",
		SynchronizerUrl:      "wss://synchronizer.test.com",
		StorageUrl:           "grpcs://grpc.test.com:443",
	})
	assert.NotContains(t, string(withoutOtel.GetResponse()), "otel-events")

	// round trip through the client parser
	services, err := GetServices(v4.NewServiceDiscoveryStreamV4([]byte(`{"version":"v4","response":` + string(withOtel.GetResponse()) + `}`)))
	assert.NoError(t, err)
	assert.Equal(t, "otel-events.test.com:443", services.GetOtelEventsUrl())
}

func TestV3ResponseNeverCarriesOtelEvents(t *testing.T) {
	server := v3.NewServiceDiscoveryServerV3(v3.ServicesV3{
		EventReceiverHttpUrl: "https://er-test.com",
		ApiServerUrl:         "https://api.test.com",
		MetricsUrl:           "metrics.test.com:443",
		SynchronizerUrl:      "wss://synchronizer.test.com",
		StorageUrl:           "grpcs://grpc.test.com:443",
	})
	assert.NotContains(t, string(server.GetResponse()), "otel-events")
	var services v3.ServicesV3
	services.SetOtelEventsUrl("ignored")
	assert.Empty(t, services.GetOtelEventsUrl())
}

func TestOtelEventsUrlIsEmptyOnV1AndV2(t *testing.T) {
	v1Services, err := GetServices(v1.NewServiceDiscoveryFileV1("testdata/v1.json"))
	assert.NoError(t, err)
	assert.NotPanics(t, func() { v1Services.SetOtelEventsUrl("ignored") })
	assert.Empty(t, v1Services.GetOtelEventsUrl())

	v2Services, err := GetServices(v2.NewServiceDiscoveryFileV2("testdata/v2.json"))
	assert.NoError(t, err)
	assert.NotPanics(t, func() { v2Services.SetOtelEventsUrl("ignored") })
	assert.Empty(t, v2Services.GetOtelEventsUrl())
}

func TestServiceDiscoveryV4ParseErrorIsSurfaced(t *testing.T) {
	_, err := GetServices(v4.NewServiceDiscoveryStreamV4([]byte(`{"version":"v4","response":"not-an-object"}`)))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid response")
	assert.Contains(t, err.Error(), "json")
}
