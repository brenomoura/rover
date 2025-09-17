# Mars Rover CLI

This project is a command-line application that simulates the navigation of Mars Rovers on a plateau, based on input instructions. It is implemented in Go.

## Features

- Parse input files describing plateau size, rover positions, and movement instructions
- Simulate rover navigation and print final positions
- Modular design with domain, input parsing, and navigation services

## Usage

Build the CLI:

```sh
go build -o rover-cli ./cmd/cli
```

Run the CLI with an input file:

```sh
./rover-cli -f testdata/input.txt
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

