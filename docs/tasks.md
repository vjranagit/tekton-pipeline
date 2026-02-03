# Task Catalog Reference

This document provides details on all embedded tasks in the Tekton Pipeline Toolkit.

## Source Control Tasks

### git-clone (v0.10)

Clone a git repository into a workspace.

**Parameters:**
- `url` (string, required): Repository URL to clone from
- `revision` (string, default: "main"): Revision to checkout
- `depth` (string, default: "1"): Shallow clone depth
- `subdirectory` (string, default: ""): Clone into subdirectory
- `deleteExisting` (string, default: "true"): Clean before cloning

**Workspaces:**
- `output`: Destination for cloned repository

**Results:**
- `commit`: SHA of the checked out commit
- `url`: URL that was cloned

**Example:**
```yaml
- name: fetch-source
  taskRef:
    name: git-clone
  params:
    - name: url
      value: https://github.com/example/repo
    - name: revision
      value: main
  workspaces:
    - name: output
      workspace: shared-data
```

## Build Tasks

### buildah (v0.8)

Build container images using Buildah.

**Parameters:**
- `IMAGE` (string, required): Image reference to produce
- `BUILDER_IMAGE` (string, default: "quay.io/buildah/stable:v1"): Builder image
- `DOCKERFILE` (string, default: "./Dockerfile"): Dockerfile path
- `CONTEXT` (string, default: "."): Build context path
- `TLSVERIFY` (string, default: "true"): Verify TLS on registry
- `FORMAT` (string, default: "oci"): Container format (oci/docker)

**Workspaces:**
- `source`: Source code containing Dockerfile

**Results:**
- `IMAGE_DIGEST`: Digest of the built image
- `IMAGE_URL`: Image repository URL

### docker-build (v0.1)

Build container images using Docker.

**Parameters:**
- `IMAGE` (string, required): Image reference to produce
- `DOCKERFILE` (string, default: "./Dockerfile"): Dockerfile path
- `CONTEXT` (string, default: "."): Build context
- `BUILD_ARGS` (array, default: []): Build arguments

**Workspaces:**
- `source`: Source code

**Results:**
- `IMAGE_DIGEST`: Image digest

## Deployment Tasks

### kubectl (v0.2)

Execute kubectl commands.

**Parameters:**
- `SCRIPT` (string, default: "kubectl help"): kubectl script to execute
- `VERSION` (string, default: "latest"): kubectl version

**Workspaces:**
- `manifest-dir` (optional): Directory with K8s manifests
- `kubeconfig-dir` (optional): kubeconfig location

### helm-upgrade (v0.3)

Upgrade a Helm chart release.

**Parameters:**
- `chart` (string, required): Helm chart reference
- `release_name` (string, required): Release name
- `release_namespace` (string, default: "default"): Target namespace
- `values_file` (string, default: ""): Path to values file
- `helm_version` (string, default: "3.12"): Helm version

**Workspaces:**
- `source` (optional): Chart files location

## Testing Tasks

### pytest (v0.2)

Run Python tests using pytest.

**Parameters:**
- `PYTHON_VERSION` (string, default: "3.11"): Python version
- `REQUIREMENTS_FILE` (string, default: "requirements.txt"): Requirements file path
- `ARGS` (string, default: "-v"): pytest arguments
- `SOURCE_PATH` (string, default: "."): Source code path

**Workspaces:**
- `source`: Source code with tests

**Results:**
- `test-result`: Test execution result (passed/failed)

## Security Tasks

### trivy-scan (v0.1)

Scan container images for vulnerabilities.

**Parameters:**
- `IMAGE` (string, required): Image to scan
- `SEVERITY` (string, default: "HIGH,CRITICAL"): Minimum severity
- `FORMAT` (string, default: "table"): Output format

**Workspaces:**
- `manifest-dir` (optional): Manifest directory

**Results:**
- `scan-result`: Scan summary

## Notification Tasks

### send-slack (v0.1)

Send notifications to Slack webhook.

**Parameters:**
- `webhook-url` (string, required): Slack webhook URL
- `message` (string, required): Message to send
- `channel` (string, default: ""): Slack channel (optional)

## Task Usage Patterns

### Sequential Tasks

Tasks that depend on each other:

```yaml
tasks:
  - name: clone
    taskRef:
      name: git-clone

  - name: test
    taskRef:
      name: pytest
    runAfter:
      - clone

  - name: build
    taskRef:
      name: buildah
    runAfter:
      - test
```

### Parallel Tasks

Independent tasks that run simultaneously:

```yaml
tasks:
  - name: lint
    taskRef:
      name: golangci-lint

  - name: test
    taskRef:
      name: pytest
```

### Conditional Execution

Tasks with conditions:

```yaml
- name: deploy-prod
  taskRef:
    name: kubectl
  when:
    - input: "$(params.environment)"
      operator: in
      values: ["production"]
```
