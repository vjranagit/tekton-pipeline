# Tekton Pipeline Toolkit

> A local-first Tekton pipeline development toolkit

[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.21%2B-blue)](https://golang.org/doc/devel/release.html)

This project reimplements features from the [Tekton Catalog](https://github.com/tektoncd/catalog) and [OpenShift Pipelines Tutorial](https://github.com/openshift-pipelines/pipelines-tutorial) with a focus on local development and enhanced developer experience.

## What's Different?

### Inspired By

**Tekton Catalog**: 172+ reusable tasks for CI/CD operations
**OpenShift Pipelines Tutorial**: Complete pipeline examples with webhook integration

### Our Approach

- **Local-first execution**: Run pipelines without Kubernetes using Docker
- **Embedded task catalog**: Built-in library of common tasks with fast search
- **Interactive pipeline builder**: Wizard-based pipeline creation
- **Mock webhook server**: Test triggers locally without GitHub integration
- **Tekton-compatible YAML**: Generate valid Tekton resources

## Features

- Task Catalog Management
  - 5+ embedded tasks (git-clone, buildah, kubectl, helm, pytest)
  - Full-text search across tasks
  - Semantic versioning support
  - Detailed task inspection

- Pipeline Development
  - Interactive pipeline creation
  - DAG validation
  - Local execution with Docker
  - YAML export

- Developer Tools
  - Catalog browsing and search
  - Task metadata inspection
  - Pipeline validation

## Installation

### From Source

```bash
git clone https://github.com/vjranagit/tekton-pipeline
cd tekton-pipeline
go build -o tknctl ./cmd/tknctl
sudo mv tknctl /usr/local/bin/
```

### Verify Installation

```bash
tknctl version
```

## Quick Start

### Browse the Task Catalog

```bash
# List all tasks
tknctl catalog list

# Search for tasks
tknctl catalog search git

# Show task details
tknctl catalog show git-clone
```

### Export Pipeline YAML

```bash
# Generate Tekton-compatible YAML
tknctl pipeline export my-pipeline.yaml
```

## Architecture

```
tknctl/
├── cmd/
│   └── tknctl/              Main CLI application
├── pkg/
│   ├── catalog/             Task library management (SQLite + embedded YAML)
│   ├── builder/             Pipeline generation and DAG validation
│   ├── runner/              Local execution engine (Docker backend)
│   └── types/               Core data structures
├── internal/
│   ├── docker/              Docker API wrapper
│   └── storage/             Local cache and state
└── tasks/                   Embedded task definitions
```

### Key Design Decisions

| Component | Tekton Approach | Our Approach | Rationale |
|-----------|----------------|--------------|-----------|
| Task Storage | Git + OCI Registry | Embedded YAML | Offline capability, faster access |
| Execution | Kubernetes Pods | Docker containers | Local development, no cluster required |
| Discovery | Manual browsing | Full-text search | Better developer experience |
| Configuration | K8s CRDs | Compatible YAML | Maintain Tekton compatibility |

## Embedded Tasks

### Source Control
- `git-clone`: Clone git repositories

### Build
- `buildah`: Build container images with Buildah

### Deployment
- `kubectl`: Execute kubectl commands
- `helm-upgrade`: Upgrade Helm chart releases

### Testing
- `pytest`: Run Python tests with pytest

## Usage Examples

### Example 1: List Available Tasks

```bash
$ tknctl catalog list

NAME           VERSION   CATEGORY      DESCRIPTION
git-clone      0.10      Git           Clone a git repository into a workspace
buildah        0.8       Image Build   Build container images using Buildah
kubectl        0.2       Kubernetes    Execute kubectl commands
helm-upgrade   0.3       Deployment    Upgrade a Helm chart release
pytest         0.2       Testing       Run Python tests using pytest
```

### Example 2: Search Tasks

```bash
$ tknctl catalog search build

NAME           VERSION   CATEGORY      DESCRIPTION
buildah        0.8       Image Build   Build container images using Buildah
```

### Example 3: Task Details

```bash
$ tknctl catalog show git-clone

Name: git-clone
Version: 0.10
Category: Git
Description: Clone a git repository into a workspace

Parameters:
  - url (string): Repository URL to clone from
  - revision (string): Revision to checkout (branch, tag, sha, ref)
    Default: main
  - depth (string): Perform a shallow clone with specified depth
    Default: 1

Workspaces:
  - output: The git repo will be cloned onto this workspace

Results:
  - commit: The commit SHA that was checked out
  - url: The URL that was cloned
```

## Roadmap

- [x] Task catalog with embedded definitions
- [x] CLI framework with Cobra
- [x] Task listing and search
- [ ] Docker-based local execution
- [ ] Interactive pipeline builder
- [ ] Pipeline DAG visualization
- [ ] Mock webhook server for testing
- [ ] GitHub Actions integration
- [ ] Remote task installation

## Development

### Prerequisites

- Go 1.21+
- Docker (for local execution)

### Build

```bash
make build
```

### Test

```bash
make test
```

### Run Locally

```bash
go run cmd/tknctl/main.go catalog list
```

## Contributing

Contributions are welcome! This project follows standard Go development practices.

1. Fork the repository
2. Create a feature branch
3. Make your changes with tests
4. Submit a pull request

## Acknowledgments

- **Original project**: [Tekton Pipelines](https://github.com/tektoncd/pipeline)
- **Inspiration**: [Tekton Catalog](https://github.com/tektoncd/catalog) and [OpenShift Pipelines Tutorial](https://github.com/openshift-pipelines/pipelines-tutorial)
- **Re-implemented by**: vjranagit

This project maintains compatibility with Tekton YAML formats while providing enhanced local development capabilities.

## License

Apache License 2.0 - See [LICENSE](LICENSE) for details
