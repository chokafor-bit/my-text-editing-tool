# My Text Editing Tool

## Description

My Text Editing Tool is a Go program that reads text from a file, applies a series of text transformations, and writes the modified text to a new file.

The tool can process text by:

* Converting numbers in different formats.
* Changing the case of words when required.
* Fixing punctuation spacing.
* Correcting quotation marks.
* Adjusting the use of articles such as **a** and **an**.

## How It Works

The program takes two arguments:

1. The input file containing the text to process.
2. The output file where the processed text will be saved.

Example:

```bash
go run . sample.txt result.txt
```

The program reads the content of `sample.txt`, applies all text transformations, and saves the final result in `result.txt`.

## Project Structure

```text
.
├── main.go
├── processor.go
├── go.mod
├── sample.txt
└── result.txt
```

## Installation

Clone the repository:

```bash
git clone <repository-url>
cd my-text-editing-tool
```

Initialize Go modules if needed:

```bash
go mod tidy
```

## Usage

Run the program with:

```bash
go run . input.txt output.txt
```

Example:

```bash
go run . sample.txt result.txt
```

After execution, the processed text will be written to `result.txt`.

## Requirements

* Go 1.24 or later

## Author

Chekus Joseph

## License

This project was created for learning and educational purposes.
