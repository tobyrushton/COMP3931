# Serverless Workflows 

A CLI designed for developing, deploying, executing and monitoring DAG based workflows to the cloud.

## Installation

### Prerequisites
- Must have cloud platforms configured with the desired deployment targets.
- Development environments for the languages required to be installed.
- Docker for container development.

Install by selecting the required binary for your system from the releases page on this repository.

## Docs

View the docs for information on development, deployment, executio and monitoring:
- [Commands](./docs/COMMANDS.MD)
- [Project structure](./docs/PROJECT-.MD)
- [Schema](./docs/SCHEMA.MD)
- [Intermediate memory management](./docs/INTERMEDIATE-MEMORY.MD)
- [Directed acyclic graph](./docs/DAG.MD)
- Cloud platform specific
    - [AWS](./docs/AWS.MD)
    - [GCP](./docs/GCP.MD)

## Examples

View the examples to get a better understanding of how to develop workflows:
- [Simple scatter example](./examples/simple-scatter/README.MD)
- [More complicated scatter example](./examples/complicated-scatter/README.MD)
