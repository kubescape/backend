// Package storageclient is the gRPC client for the Kubescape storage service: it
// uploads and fetches container profiles (SendContainerProfileStream,
// GetContainerProfileStream and the other profile calls) and SBOMs.
//
// It lives in its own package so a program that only talks to the storage service
// does not link the rest of pkg/client/v1 (the HTTP cloud API, reporters and their
// cloud-provider, OPA and k8s dependencies). pkg/client/v1 re-exports every exported
// name here, so existing callers keep compiling unchanged.
package storageclient
