# Contributing to Tekton Pipeline Toolkit

Thank you for your interest in contributing!

## Development Setup

### Prerequisites
- Go 1.21 or later
- Git
- Make (optional)

### Clone and Build

```bash
git clone https://github.com/vjranagit/tekton-pipeline
cd tekton-pipeline
go mod download
make build
```

## Development Workflow

### Running Tests

```bash
make test
```

### Code Formatting

```bash
make fmt
```

### Linting

```bash
make lint
```

## Adding New Tasks

To add a new task to the catalog:

1. Create a new YAML file in `pkg/catalog/tasks/`
2. Follow the Tekton Task v1 spec
3. Include metadata annotations:
   - `tekton.dev/categories`
   - `tekton.dev/tags`
   - `tekton.dev/displayName`
   - `tekton.dev/platforms`

Example:

```yaml
apiVersion: tekton.dev/v1
kind: Task
metadata:
  name: my-task
  labels:
    app.kubernetes.io/version: "0.1"
  annotations:
    tekton.dev/categories: Build
    tekton.dev/tags: build, custom
    tekton.dev/displayName: my task
    tekton.dev/platforms: "linux/amd64"
spec:
  description: My custom task
  params:
    - name: param1
      description: Parameter description
      type: string
  steps:
    - name: step1
      image: alpine:latest
      script: |
        echo "Hello from my task"
```

## Pull Request Process

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Make your changes
4. Add tests for new functionality
5. Ensure tests pass (`make test`)
6. Format code (`make fmt`)
7. Commit your changes (`git commit -m 'Add amazing feature'`)
8. Push to your fork (`git push origin feature/amazing-feature`)
9. Open a Pull Request

## Coding Standards

- Follow standard Go conventions
- Write tests for new code
- Document public APIs
- Keep functions focused and small
- Use meaningful variable names

## License

By contributing, you agree that your contributions will be licensed under the Apache 2.0 License.
