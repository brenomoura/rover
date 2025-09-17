# Mars Rover CLI

This project is a command-line application that simulates the navigation of Mars Rovers on a plateau, based on input instructions. It is implemented in Go.

## Features

- Parse input files describing plateau size, rover positions, and movement instructions
- Simulate rover navigation and print final positions
- Modular design with domain, input parsing, and navigation services

## Usage

> **Prerequisite:** Ensure [Go](https://golang.org/doc/install) is installed on your system.

Build the CLI:

```sh
go build -o rover-cli ./cmd/cli
```

Run the CLI with an input file:

```sh
./rover-cli -f testdata/input.txt
```

Or run directly without building:

```sh
go run cmd/cli/main.go -f testdata/input.txt
```

Expected output:

```
1 3 N
5 1 E
```

## Input File Format

The input file should follow this format:

```
<plateau_width> <plateau_height>
<rover1_x> <rover1_y> <rover1_orientation>
<rover1_instructions>
<rover2_x> <rover2_y> <rover2_orientation>
<rover2_instructions>
... (repeat for more rovers)
```

Example (`testdata/input.txt`):

```
5 5
1 2 N
LMLMLMLMM
3 3 E
MMRMMRMRRM
```

## Project Structure

```
cmd/cli/main.go         # CLI entry point
internal/domain/        # Core domain models (Rover, Plateau)
internal/input/         # Input parsing logic
internal/service/       # Navigation service
testdata/input.txt      # Example input file
```

## Makefile Commands

The following commands are available via the Makefile (ensure [Docker](https://docs.docker.com/get-docker/) and [Make](https://www.gnu.org/software/make/) are installed to use these commands):

| Command             | Description                                      |
|---------------------|--------------------------------------------------|
| `make build`        | Build the CLI binary to `bin/cli`                |
| `make run`          | Run the CLI using the binary with the example input file (Necessary to run `make build` before)         |
| `make test.all`     | Run all unit and integration tests               |
| `make docker.build` | Build the Docker image `rover-project`           |
| `make docker.test`  | Run the CLI in Docker with example input         |


### Examples

Build the project:
```sh
make build
```

Run the CLI:
```sh
make run
```

Run all tests:
```sh
make test.all
```

Build Docker image:
```sh
make docker.build
```

Test in Docker:
```sh
make docker.test
```
