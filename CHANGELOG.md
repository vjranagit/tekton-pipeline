# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.1.0] - 2024-12-15

### Added
- Initial release of Tekton Pipeline Toolkit
- Embedded task catalog with 8 tasks
- Pipeline builder with DAG validation
- CLI tool `tknctl` for catalog management
- Task search and inspection capabilities
- Example pipelines for common CI/CD workflows
- Comprehensive unit test coverage

### Tasks Included
- git-clone (v0.10): Clone git repositories
- buildah (v0.8): Build images with Buildah
- kubectl (v0.2): Execute kubectl commands
- helm-upgrade (v0.3): Upgrade Helm releases
- pytest (v0.2): Run Python tests
- docker-build (v0.1): Build images with Docker
- send-slack (v0.1): Send Slack notifications
- trivy-scan (v0.1): Scan images for vulnerabilities

### Features
- Fluent API for pipeline construction
- Cycle detection in pipeline DAGs
- Workspace binding validation
- ASCII pipeline visualization
- Tekton YAML compatibility

[0.1.0]: https://github.com/vjranagit/tekton-pipeline/releases/tag/v0.1.0
