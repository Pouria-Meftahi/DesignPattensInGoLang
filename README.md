# Design Patterns in Go

A comprehensive implementation of the 23 Gang of Four (GoF) Design Patterns in Go (Golang) with examples and tests. This project is the Go adaptation of [DesignPatternsInCSharp](https://github.com/Pouria-Meftahi/DesignPatternsInCSharp).

## 📚 Table of Contents

- [Overview](#overview)
- [Project Structure](#project-structure)
- [Patterns Implemented](#patterns-implemented)
- [Getting Started](#getting-started)
- [Running Examples](#running-examples)
- [Running Tests](#running-tests)
- [Documentation](#documentation)
- [Contributing](#contributing)
- [License](#license)
- [References](#references)

## 🎯 Overview

This repository contains complete implementations of all 23 classic Design Patterns from the "Gang of Four" book, organized into three categories:

- **Creational Patterns**: Deal with object creation mechanisms
- **Structural Patterns**: Deal with object composition
- **Behavioral Patterns**: Deal with object collaboration and responsibility distribution

Each pattern is implemented using idiomatic Go, leveraging Go's unique features like interfaces, goroutines, channels, and struct embedding where appropriate.

## 📁 Project Structure

```
DesignPatternsInGo/
├── README.md
├── .gitignore
├── go.mod
├── go.sum
├── pkg/
│   ├── creational/
│   │   ├── singleton/
│   │   ├── factory/
│   │   ├── abstractfactory/
│   │   ├── builder/
│   │   └── prototype/
│   ├── structural/
│   │   ├── adapter/
│   │   ├── bridge/
│   │   ├── composite/
│   │   ├── decorator/
│   │   ├── facade/
│   │   ├── flyweight/
│   │   └── proxy/
│   └── behavioral/
│       ├── chainofresponsibility/
│       ├── command/
│       ├── interpreter/
│       ├── iterator/
│       ├── mediator/
│       ├── memento/
│       ├── observer/
│       ├── state/
│       ├── strategy/
│       ├── templatemethod/
│       └── visitor/
├── examples/
│   └── main.go
├── tests/
├── docs/
    ├── images/
    └── patterns/
```

## 🎨 Patterns Implemented

### Creational Patterns (5)
- ✅ **Singleton**: Ensures a package has only one instance (using sync.Once)
- ✅ **Factory Method**: Creates objects without specifying exact type
- ✅ **Abstract Factory**: Creates families of related objects
- ✅ **Builder**: Constructs complex objects step by step
- ✅ **Prototype**: Creates new objects by copying existing ones

### Structural Patterns (7)
- ✅ **Adapter**: Allows incompatible interfaces to work together
- ✅ **Bridge**: Separates abstraction from implementation
- ✅ **Composite**: Composes objects into tree structures
- ✅ **Decorator**: Adds responsibilities to objects dynamically
- ✅ **Facade**: Provides simplified interface to complex subsystem
- ✅ **Flyweight**: Shares data to support large numbers of objects
- ✅ **Proxy**: Provides placeholder for another object

### Behavioral Patterns (11)
- ✅ **Chain of Responsibility**: Passes requests along a chain of handlers
- ✅ **Command**: Encapsulates requests as objects
- ✅ **Interpreter**: Defines grammar and interpreter for a language
- ✅ **Iterator**: Accesses elements sequentially without exposing structure
- ✅ **Mediator**: Defines simplified communication between classes
- ✅ **Memento**: Captures and restores object's internal state
- ✅ **Observer**: Defines one-to-many dependency between objects
- ✅ **State**: Allows object to alter behavior when state changes
- ✅ **Strategy**: Defines family of algorithms and makes them interchangeable
- ✅ **Template Method**: Defines skeleton of algorithm in base structure
- ✅ **Visitor**: Separates algorithms from objects they operate on

## 🚀 Getting Started

### Prerequisites

- [Go 1.21+](https://golang.org/dl/) or later
- A code editor (VS Code, GoLand, or any text editor)

### Building the Project

```bash
# Clone the repository
git clone https://github.com/Pouria-Meftahi/DesignPatternsInGo.git
cd DesignPatternsInGo

# Download dependencies
go mod download

# Build the project
go build ./...

# Run all tests
go test ./...
```

## 🎮 Running Examples

```bash
# Run the main example application
go run examples/main.go

# Run specific pattern examples
go run pkg/creational/singleton/example/main.go
go run pkg/structural/adapter/example/main.go
go run pkg/behavioral/observer/example/main.go
```

## 🧪 Running Tests

```bash
# Run all tests
go test ./...

# Run tests with verbose output
go test -v ./...

# Run tests for a specific category
go test ./pkg/creational/...
go test ./pkg/structural/...
go test ./pkg/behavioral/...

# Run tests with coverage
go test -cover ./...

# Generate detailed coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## 📖 Documentation

Detailed documentation for each pattern can be found in the `docs/patterns/` directory:

- Each pattern includes:
  - Intent and motivation
  - UML diagram
  - Real-world examples
  - Implementation details in Go
  - Usage guidelines
  - Advantages and disadvantages
  - Go-specific considerations

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## 📄 License

This project is licensed under the MIT License - see the LICENSE file for details.

## 📚 References

- "Design Patterns: Elements of Reusable Object-Oriented Software" by Gang of Four
- [Refactoring.Guru - Design Patterns](https://refactoring.guru/design-patterns)
- [Go by Example](https://gobyexample.com/)
- [Effective Go](https://golang.org/doc/effective_go)

## ⭐ Star History

If you find this repository helpful, please consider giving it a star!

---

**C# Version**: [DesignPatternsInCSharp](https://github.com/Pouria-Meftahi/DesignPatternsInCSharp)
