# Echo Operator

A Kubernetes operator that manages EchoServer custom resources. This operator creates and manages Deployments and Services to run echo servers in your cluster.

## Overview

The Echo Operator is a simple example of a Kubernetes operator built with the [controller-runtime](https://github.com/kubernetes-sigs/controller-runtime) framework. It demonstrates:

- Custom Resource Definition (CRD) management
- Controller reconciliation loops
- Deployment and Service management
- Status updates and conditions
- Minikube integration

## Architecture

```
EchoServer CRD
     ↓
EchoServerReconciler
     ↓
┌─────────────┬─────────────┐
│ Deployment  │   Service   │
│ (Pods)      │ (NodePort)  │
└─────────────┴─────────────┘
```

## Project Structure

```
echo-operator/
├── api/
│   └── v1alpha1/
│       ├── echoserver_types.go    # CRD type definitions
│       └── groupversion_info.go   # API group version info
├── controllers/
│   └── echoserver_controller.go   # Main controller logic
├── config/
│   └── crd/
│       └── bases/                 # Generated CRD manifests
├── main.go                        # Operator entry point
├── go.mod                         # Go module dependencies
├── Makefile                       # Build and deployment targets
├── echo-server-crd.yaml          # CRD manifest
├── echo-server.yaml              # Example EchoServer resource
└── README.md                      # This file
```

## Prerequisites

- Go 1.21+
- Kubernetes cluster (Minikube recommended for development)
- kubectl configured to access your cluster
- Docker (for building container images)

## Quick Start with Minikube

### 1. Start Minikube

```bash
make minikube-start
# or
minikube start
```

### 2. Deploy the CRD

```bash
kubectl apply -f echo-server-crd.yaml
```

### 3. Run the Operator

```bash
# Option 1: Run directly (for development)
make run

# Option 2: Build and run
make build
./bin/manager
```

### 4. Create an EchoServer Resource

```bash
kubectl apply -f echo-server.yaml
```

### 5. Check the Status

```bash
# Check the EchoServer resource
kubectl get echoservers

# Check the created Deployment and Service
kubectl get deployments,services

# Check the pods
kubectl get pods
```

### 6. Access the Echo Server

```bash
# Get the service URL
make minikube-service

# Or manually get the URL
minikube service <service-name> --url

# Test the echo server
curl <service-url>
```

## Development

### Building

```bash
# Build the operator binary
make build

# Run tests
make test

# Generate code (DeepCopy methods, etc.)
make generate

# Format code
make fmt

# Run linter
make vet
```

### Code Generation

The operator uses code generation for:
- DeepCopy methods for custom types
- CRD manifests
- RBAC manifests

```bash
# Generate all code
make generate

# Generate manifests
make manifests
```

### Running Locally

```bash
# Ensure your kubectl context is set to minikube
kubectl config use-context minikube

# Run the operator
make run
```

## Custom Resource Definition

The EchoServer CRD defines the following fields:

```yaml
apiVersion: example.com/v1alpha1
kind: EchoServer
metadata:
  name: my-echo-server
spec:
  replicas: 2                    # Number of pods (1-10)
  message: "Hello from my app!"  # Custom echo message
  port: 8080                     # Port for the echo server (1024-65535)
status:
  availableReplicas: 2           # Set by the operator
  conditions:                    # Status conditions
    - type: Ready
      status: "True"
      reason: DeploymentReady
```

## API Reference

### EchoServerSpec

| Field | Type | Required | Default | Description |
|-------|------|----------|---------|-------------|
| `replicas` | int32 | Yes | 1 | Number of echo server pods to run (1-10) |
| `message` | string | No | "Hello from EchoServer!" | Custom message to echo back |
| `port` | int32 | No | 8080 | Port for the echo server (1024-65535) |

### EchoServerStatus

| Field | Type | Description |
|-------|------|-------------|
| `availableReplicas` | int32 | Number of ready pods |
| `conditions` | []Condition | Status conditions (Ready, etc.) |

## Troubleshooting

### Operator Not Starting

1. Check kubectl context:
   ```bash
   kubectl config current-context
   # Should show: minikube
   ```

2. Check cluster connectivity:
   ```bash
   kubectl get nodes
   ```

### EchoServer Not Creating Resources

1. Check operator logs:
   ```bash
   kubectl logs -f deployment/echo-operator-controller-manager
   ```

2. Check EchoServer status:
   ```bash
   kubectl describe echoserver <name>
   ```

3. Check events:
   ```bash
   kubectl get events --sort-by=.metadata.creationTimestamp
   ```

### Service Not Accessible

1. Check service type (should be NodePort):
   ```bash
   kubectl get svc
   ```

2. Get service URL:
   ```bash
   minikube service <service-name> --url
   ```

3. Check pod status:
   ```bash
   kubectl get pods
   kubectl describe pod <pod-name>
   ```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Run tests: `make test`
5. Submit a pull request

## License

This project is licensed under the MIT License.
