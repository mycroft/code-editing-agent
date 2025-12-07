# Code Editing Agent

A Go-based AI agent that can interact with your codebase using Claude AI from Anthropic. The agent can read, edit, search, and manage files, as well as commit changes to git.

## Features

The agent comes with the following built-in tools:

- **read_file**: Read the contents of files
- **list_files**: List files and directories in a given path
- **edit_file**: Make targeted edits to text files
- **search_in_files**: Search for text patterns across files (supports regex)
- **git_status**: Check the status of the git repository
- **commit_changes**: Stage and commit changes to git

## Prerequisites

- Go 1.25.4 or higher
- An Anthropic API key

## Installation

1. Clone this repository:
```bash
git clone https://github.com/mycroft/code-editing-agent.git
cd code-editing-agent
```

2. Install dependencies:
```bash
go mod download
```

3. Set your Anthropic API key:
```bash
export ANTHROPIC_API_KEY=your-api-key-here
```

## Usage

Run the agent:
```bash
go run .
```

The agent will start an interactive session where you can give it instructions about your codebase. For example:

- "Read the main.go file"
- "Search for all TODO comments in the project"
- "Add a function to calculate the sum of two numbers in utils.go"
- "Show me the git status"
- "Commit all changes with message 'Add new feature'"

## Architecture

The project consists of:

- **main.go**: Entry point that initializes the agent and tools
- **agent.go**: Core agent logic that handles the conversation loop with Claude
- **tool.go**: Base tool definition interface
- **tool_*.go**: Individual tool implementations

Each tool is defined with a JSON schema that Claude uses to understand how to invoke it.

## How It Works

1. The agent receives user input via stdin
2. Claude processes the request and decides which tools to use
3. Tools are executed in the local environment
4. Results are sent back to Claude
5. Claude formulates a response and can continue using more tools or respond to the user

## License

MIT

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.
