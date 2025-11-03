# Quick Start Guide

## Running the Project

### Option 1: Interactive Demo (Recommended for Learning)
```bash
go run examples/main.go
```

This launches an interactive menu where you can explore all 23 design patterns with live examples.

### Option 2: Run Specific Pattern Tests
```bash
# Test all Creational Patterns
go test ./pkg/creational/...

# Test all Structural Patterns
go test ./pkg/structural/...

# Test all Behavioral Patterns
go test ./pkg/behavioral/...

# Run all tests
go test ./...
```

### Option 3: Build and Explore the Code
```bash
# Build everything
go build ./...

# Format code
go fmt ./...

# Run linters
go vet ./...

# Open in VS Code
code .
```

## Pattern Quick Reference

### When to Use Each Pattern

**Object Creation Problems?** → Creational Patterns
- Need ONE instance? → **Singleton** (use sync.Once)
- Creating objects without knowing exact type? → **Factory Method**
- Creating families of related objects? → **Abstract Factory**
- Building complex objects step-by-step? → **Builder**
- Copying objects? → **Prototype**

**Object Structure Problems?** → Structural Patterns
- Incompatible interfaces? → **Adapter**
- Separate abstraction from implementation? → **Bridge**
- Tree structures (part-whole)? → **Composite**
- Adding features dynamically? → **Decorator**
- Simplifying complex APIs? → **Facade**
- Too many similar objects? → **Flyweight**
- Controlling access to objects? → **Proxy**

**Object Behavior Problems?** → Behavioral Patterns
- Passing requests through chain? → **Chain of Responsibility**
- Encapsulating actions as objects? → **Command**
- Implementing a language/grammar? → **Interpreter**
- Traversing collections? → **Iterator**
- Centralizing object communication? → **Mediator**
- Saving/restoring object state? → **Memento**
- Notifying dependents of changes? → **Observer**
- Behavior depends on state? → **State**
- Swappable algorithms? → **Strategy**
- Defining algorithm skeleton? → **Template Method**
- Operations on object structures? → **Visitor**

## Example Usage

### Singleton Pattern (Go-specific)
```go
import "github.com/Pouria-Meftahi/DesignPatternsInGo/pkg/creational/singleton"

// Get the singleton instance (thread-safe using sync.Once)
instance := singleton.GetInstance()
```

### Observer Pattern with Channels
```go
import "github.com/Pouria-Meftahi/DesignPatternsInGo/pkg/behavioral/observer"

// Create subject and observers
subject := observer.NewSubject()
observer1 := observer.NewConcreteObserver("Observer1")
subject.Attach(observer1)

// Notify all observers
subject.Notify("Event occurred!")
```

### Builder Pattern (Fluent API)
```go
import "github.com/Pouria-Meftahi/DesignPatternsInGo/pkg/creational/builder"

// Build complex object step by step
computer := builder.NewComputerBuilder().
    SetCPU("Intel i9").
    SetRAM(32).
    SetStorage(1000).
    Build()
```

## Project Structure Quick View

```
pkg/
├── creational/        # Object creation
├── structural/        # Object composition  
└── behavioral/        # Object collaboration

examples/
└── main.go           # Interactive demos

tests/                # Test files

docs/
└── patterns/         # Detailed documentation
```

## Common Tasks

### Add a New Pattern
1. Create folder in appropriate category
2. Implement the pattern (pattern.go)
3. Add tests (pattern_test.go)
4. Add example (example/main.go)
5. Document in docs/patterns/

### Run Specific Test
```bash
go test -v ./pkg/creational/singleton
```

### Check Code Coverage
```bash
go test -cover ./...
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### Benchmark Tests
```bash
go test -bench=. ./...
go test -bench=. -benchmem ./pkg/creational/singleton
```

## Troubleshooting

### Build Errors
```bash
# Clean build cache
go clean -cache

# Download dependencies
go mod download

# Verify dependencies
go mod verify
```

### Test Failures
```bash
# Run tests with verbose output
go test -v ./...

# Run specific test
go test -v -run TestSingleton ./pkg/creational/singleton
```

### Missing Dependencies
```bash
# Tidy up dependencies
go mod tidy
```

## Learning Path

**Beginners** - Start here:
1. Singleton
2. Factory Method
3. Decorator
4. Observer
5. Strategy

**Intermediate**:
6. Builder
7. Adapter
8. Composite
9. Command
10. State

**Advanced**:
11. Abstract Factory
12. Bridge
13. Flyweight
14. Chain of Responsibility
15. Visitor

## Tips

📚 **Best Practices:**
- Start with the examples to see patterns in action
- Read the pattern documentation before diving into code
- Try modifying examples to understand the patterns better
- Look at the tests to see how patterns are used
- Use Go's interfaces and composition effectively

🚀 **Next Level:**
- Combine multiple patterns in real projects
- Understand when NOT to use a pattern
- Learn pattern relationships and variations
- Study Go-specific implementations (channels, goroutines, etc.)

## Getting Help

- 📖 Check `docs/patterns/README.md` for detailed guides
- 🧪 Review test files for usage examples
- 🎮 Run the example app for interactive demos
- 📚 See README.md for additional resources

---

Happy Learning! 🎓
