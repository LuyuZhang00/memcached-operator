# AGENTS.md

This file provides guidance to Qoder (qoder.com) when working with code in this repository.

## Project Overview

This is a Kubernetes operator for Memcached built using the Kubebuilder framework. The operator follows the standard Kubernetes operator pattern to manage custom resources of type `Memcached` in the `cache.example.com` API group.

## Code Architecture

### High-Level Structure
- `api/v1alpha1/` - Contains the Custom Resource Definitions (CRDs) for Memcached
- `cmd/` - Contains the main entry point for the operator
- `internal/controller/` - Contains the controller implementation that reconciles Memcached resources
- `test/` - Contains end-to-end tests

### Key Components
1. **Main Entry Point** (`cmd/main.go`): 
   - Initializes the controller manager
   - Sets up the scheme with CRD types
   - Configures metrics, webhooks, and health checks
   - Registers the Memcached controller

2. **API Definitions** (`api/v1alpha1/memcached_types.go`):
   - Defines the `Memcached` custom resource with `Spec` and `Status`
   - Currently contains placeholder fields (`Foo`)

3. **Controller** (`internal/controller/memcached_controller.go`):
   - Implements the reconciliation loop for Memcached resources
   - Currently contains placeholder implementation

## Common Development Commands

### Building and Running
- `make build` - Build the manager binary
- `make run` - Run the controller locally
- `make docker-build` - Build the Docker image
- `make docker-push` - Push the Docker image

### Code Generation
- `make manifests` - Generate CRD manifests, RBAC roles, and webhooks
- `make generate` - Generate code (DeepCopy methods)

### Testing
- `make test` - Run unit tests
- `make test-e2e` - Run end-to-end tests (requires Kind cluster)
- `make setup-test-e2e` - Set up Kind cluster for e2e tests

### Code Quality
- `make fmt` - Format code
- `make vet` - Run go vet
- `make lint` - Run golangci-lint
- `make lint-fix` - Run golangci-lint and apply fixes

### Deployment
- `make install` - Install CRDs into the cluster
- `make uninstall` - Uninstall CRDs from the cluster
- `make deploy` - Deploy the controller to the cluster
- `make undeploy` - Undeploy the controller from the cluster

### Help
- `make help` - Display all available make targets

## Development Workflow

1. Modify API definitions in `api/v1alpha1/` when changing the CRD structure
2. Run `make manifests` and `make generate` after API changes
3. Implement reconciliation logic in `internal/controller/memcached_controller.go`
4. Test changes locally with `make run` or in a Kind cluster
5. Run tests with `make test` and `make test-e2e`
6. Check code quality with `make fmt`, `make vet`, and `make lint`