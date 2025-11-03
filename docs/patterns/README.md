# Design Patterns Overview

This directory contains detailed documentation for all 23 Gang of Four design patterns implemented in Go.

## Pattern Categories

### Creational Patterns
Creational patterns provide various object creation mechanisms that increase flexibility and reuse of existing code.

- **Singleton** - Ensures a type has only one instance (using sync.Once)
- **Factory Method** - Creates objects without specifying exact type
- **Abstract Factory** - Creates families of related objects
- **Builder** - Constructs complex objects step by step
- **Prototype** - Creates new objects by copying existing ones

### Structural Patterns
Structural patterns explain how to assemble objects and structs into larger structures while keeping them flexible and efficient.

- **Adapter** - Allows incompatible interfaces to work together
- **Bridge** - Separates abstraction from implementation
- **Composite** - Composes objects into tree structures
- **Decorator** - Adds responsibilities to objects dynamically
- **Facade** - Provides simplified interface to complex subsystem
- **Flyweight** - Shares data to support large numbers of objects
- **Proxy** - Provides placeholder for another object

### Behavioral Patterns
Behavioral patterns are concerned with algorithms and the assignment of responsibilities between objects.

- **Chain of Responsibility** - Passes requests along a chain of handlers
- **Command** - Encapsulates requests as objects
- **Interpreter** - Defines grammar and interpreter for a language
- **Iterator** - Accesses elements sequentially
- **Mediator** - Defines simplified communication between objects
- **Memento** - Captures and restores object's internal state
- **Observer** - Defines one-to-many dependency between objects
- **State** - Allows object to alter behavior when state changes
- **Strategy** - Defines family of interchangeable algorithms
- **Template Method** - Defines skeleton of algorithm in base structure
- **Visitor** - Separates algorithms from objects they operate on

## Documentation Structure

Each pattern documentation includes:

1. **Intent** - What problem does the pattern solve?
2. **Motivation** - Why do we need this pattern?
3. **Structure** - UML diagram showing the pattern structure
4. **Implementation** - Go code examples
5. **Go-Specific Considerations** - Unique Go implementation details
6. **Real-World Examples** - Practical use cases
7. **Advantages** - Benefits of using the pattern
8. **Disadvantages** - Drawbacks and limitations
9. **When to Use** - Appropriate scenarios
10. **When Not to Use** - Situations to avoid
11. **Related Patterns** - Connections to other patterns
12. **Best Practices** - Tips for effective implementation in Go
13. **Testing Considerations** - How to test the pattern

## Go-Specific Implementation Notes

### No Classes - Use Structs and Interfaces
Go doesn't have classes, so patterns are adapted using:
```go
// Instead of class inheritance
type Base struct {
    field string
}

type Derived struct {
    Base  // Composition through embedding
    extra string
}

// Interface for polymorphism
type Pattern interface {
    Execute()
}
```

### Concurrency with Goroutines and Channels
Some patterns benefit from Go's concurrency primitives:
```go
// Singleton with sync.Once
var (
    instance *Singleton
    once     sync.Once
)

func GetInstance() *Singleton {
    once.Do(func() {
        instance = &Singleton{}
    })
    return instance
}

// Observer with channels
type Observer chan string
```

### Interface Satisfaction is Implicit
```go
type Writer interface {
    Write([]byte) (int, error)
}

// Any type with Write method satisfies Writer
type MyWriter struct{}

func (m *MyWriter) Write(p []byte) (int, error) {
    // Implementation
    return len(p), nil
}
```

## Pattern Selection Guide

### Choose Based on Your Need:

**Need to create objects?** → Creational Patterns
- Single instance? → **Singleton** (with sync.Once)
- Family of objects? → **Abstract Factory**
- Complex object construction? → **Builder** (fluent API)
- Clone objects? → **Prototype**
- Defer instantiation? → **Factory Method**

**Need to structure objects?** → Structural Patterns
- Interface incompatibility? → **Adapter**
- Separate abstraction from implementation? → **Bridge**
- Tree structures? → **Composite**
- Add responsibilities dynamically? → **Decorator**
- Simplify complex interface? → **Facade**
- Share object data? → **Flyweight**
- Control access? → **Proxy**

**Need to define object behavior?** → Behavioral Patterns
- Chain of handlers? → **Chain of Responsibility**
- Encapsulate requests? → **Command** (with closures)
- Parse language? → **Interpreter**
- Traverse collection? → **Iterator** (or use channels)
- Centralize communication? → **Mediator**
- Save/restore state? → **Memento**
- Notify changes? → **Observer** (with channels or callbacks)
- Behavior depends on state? → **State**
- Interchangeable algorithms? → **Strategy**
- Define algorithm skeleton? → **Template Method**
- Operations on object structure? → **Visitor**

## Learning Path

### Beginner (Start Here)
1. Singleton
2. Factory Method
3. Adapter
4. Decorator
5. Observer
6. Strategy

### Intermediate
7. Builder
8. Prototype
9. Composite
10. Facade
11. Proxy
12. Command
13. Iterator
14. Template Method
15. State

### Advanced
16. Abstract Factory
17. Bridge
18. Flyweight
19. Chain of Responsibility
20. Mediator
21. Memento
22. Interpreter
23. Visitor

## Additional Resources

### Go-Specific Pattern Resources
- [Go Patterns](https://github.com/tmrts/go-patterns) - Curated list of Go patterns
- [Effective Go](https://golang.org/doc/effective_go) - Official Go best practices
- [Go by Example](https://gobyexample.com/) - Hands-on introduction to Go

### General Design Patterns
- [Refactoring.Guru](https://refactoring.guru/design-patterns) - Interactive pattern catalog
- [Source Making](https://sourcemaking.com/design_patterns) - Pattern explanations
- [Design Patterns: GoF Book](https://www.amazon.com/Design-Patterns-Elements-Reusable-Object-Oriented/dp/0201633612) - The original book

### Go Language Resources
- [A Tour of Go](https://tour.golang.org/) - Interactive Go tutorial
- [Go Blog](https://blog.golang.org/) - Official Go blog
- [Go Playground](https://play.golang.org/) - Try Go online

## Contributing to Documentation

When documenting a pattern:
1. Use clear, concise language
2. Include code examples in Go
3. Show both correct usage and common mistakes
4. Explain Go-specific implementations
5. Add UML diagrams (save in `docs/images/`)
6. Link to related patterns
7. Include unit test examples

---

**Happy Learning!** 🎓
