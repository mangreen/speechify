# Speechify DSA Functional Test (Golang)

## Project Overview

The project's goal is to implement an LRU Cache, an SSML Parser

## Setup & Run

Install dependencies:
```bash
make install
```

To run all tests:
```bash
make test
```

To run individual tests:
```bash
# lru
make test-lru

# ssml
make test-ssml
```

## Task Details

The problems to solve are in `./src/lru` and `./src/ssml`

### Implementation Checklist

- [ ] CreateLRUCacheProvider: Implement a LRU Cache Provider that implements the `CacheProvider` interface i.e has `Has`, `Get`, and `Set` methods
- [ ] ParseSSML: Implement a SSML Parser that takes a SSML string and returns a SSML Node Tree (_Do NOT use or refer to any pre-existing XML parsing libraries_)
    - [ ] SSMLNodeToText: Implement a function that takes a SSML Node Tree and recursively converts it to a plain text string

### Time to Implement

1 Hour 30 Minutes

## Development Guidelines

### Do's

- Write idiomatic Go code following standard Go conventions
- Use Go's built-in testing framework for unit tests
- Follow Go best practices and coding standards
- Test cases are provided for all methods; use them to ensure your code is correct
- You are free to use any official documentation (golang.org, pkg.go.dev, etc)
- You can use debugging tools and native IDE features (only standard Auto-Completion)

### Don'ts

- Do NOT use any external libraries for the implementation
- DO NOT use any Coding Assistants like GitHub Copilot, ChatGPT, etc or any other AI based tools
- DO NOT visit direct blogs or articles related to implementation of the tasks
- DO NOT use Stackoverflow or any other forum websites