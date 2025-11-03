package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	fmt.Println("╔═══════════════════════════════════════════════════════════╗")
	fmt.Println("║     Design Patterns in Go - Interactive Examples         ║")
	fmt.Println("╚═══════════════════════════════════════════════════════════╝")
	fmt.Println()

	reader := bufio.NewReader(os.Stdin)

	for {
		displayMenu()
		fmt.Print("\nSelect a pattern to explore (0-23): ")

		input, _ := reader.ReadString('\n')
		choice := strings.TrimSpace(input)

		if choice == "0" {
			break
		}

		fmt.Println()
		executePattern(choice)

		fmt.Println("\nPress Enter to continue...")
		reader.ReadString('\n')
		clearScreen()
	}

	fmt.Println("Thank you for exploring Design Patterns in Go!")
}

func displayMenu() {
	fmt.Println("═══════════════════════════════════════════════════════════")
	fmt.Println("CREATIONAL PATTERNS")
	fmt.Println("═══════════════════════════════════════════════════════════")
	fmt.Println("1.  Singleton Pattern")
	fmt.Println("2.  Factory Method Pattern")
	fmt.Println("3.  Abstract Factory Pattern")
	fmt.Println("4.  Builder Pattern")
	fmt.Println("5.  Prototype Pattern")
	fmt.Println()
	fmt.Println("═══════════════════════════════════════════════════════════")
	fmt.Println("STRUCTURAL PATTERNS")
	fmt.Println("═══════════════════════════════════════════════════════════")
	fmt.Println("6.  Adapter Pattern")
	fmt.Println("7.  Bridge Pattern")
	fmt.Println("8.  Composite Pattern")
	fmt.Println("9.  Decorator Pattern")
	fmt.Println("10. Facade Pattern")
	fmt.Println("11. Flyweight Pattern")
	fmt.Println("12. Proxy Pattern")
	fmt.Println()
	fmt.Println("═══════════════════════════════════════════════════════════")
	fmt.Println("BEHAVIORAL PATTERNS")
	fmt.Println("═══════════════════════════════════════════════════════════")
	fmt.Println("13. Chain of Responsibility Pattern")
	fmt.Println("14. Command Pattern")
	fmt.Println("15. Interpreter Pattern")
	fmt.Println("16. Iterator Pattern")
	fmt.Println("17. Mediator Pattern")
	fmt.Println("18. Memento Pattern")
	fmt.Println("19. Observer Pattern")
	fmt.Println("20. State Pattern")
	fmt.Println("21. Strategy Pattern")
	fmt.Println("22. Template Method Pattern")
	fmt.Println("23. Visitor Pattern")
	fmt.Println()
	fmt.Println("0.  Exit")
	fmt.Println("═══════════════════════════════════════════════════════════")
}

func executePattern(choice string) {
	switch choice {
	case "1":
		demoSingleton()
	case "2":
		demoFactory()
	case "3":
		demoAbstractFactory()
	case "4":
		demoBuilder()
	case "5":
		demoPrototype()
	case "6":
		demoAdapter()
	case "7":
		demoBridge()
	case "8":
		demoComposite()
	case "9":
		demoDecorator()
	case "10":
		demoFacade()
	case "11":
		demoFlyweight()
	case "12":
		demoProxy()
	case "13":
		demoChainOfResponsibility()
	case "14":
		demoCommand()
	case "15":
		demoInterpreter()
	case "16":
		demoIterator()
	case "17":
		demoMediator()
	case "18":
		demoMemento()
	case "19":
		demoObserver()
	case "20":
		demoState()
	case "21":
		demoStrategy()
	case "22":
		demoTemplateMethod()
	case "23":
		demoVisitor()
	default:
		fmt.Println("Invalid choice. Please try again.")
	}
}

func printHeader(patternName string) {
	fmt.Println("╔═══════════════════════════════════════════════════════════╗")
	fmt.Printf("║  %-57s║\n", patternName)
	fmt.Println("╚═══════════════════════════════════════════════════════════╝")
	fmt.Println()
}

func clearScreen() {
	// Simple clear - works on most terminals
	fmt.Print("\033[H\033[2J")
}

// Creational Patterns Demos
func demoSingleton() {
	printHeader("SINGLETON PATTERN")
	fmt.Println("Ensures a type has only one instance.")
	fmt.Println()
	fmt.Println("TODO: Implement Singleton pattern example")
	fmt.Println("Hint: Use sync.Once for thread-safe initialization")
}

func demoFactory() {
	printHeader("FACTORY METHOD PATTERN")
	fmt.Println("Creates objects without specifying exact type.")
	fmt.Println()
	fmt.Println("TODO: Implement Factory Method pattern example")
}

func demoAbstractFactory() {
	printHeader("ABSTRACT FACTORY PATTERN")
	fmt.Println("Creates families of related objects.")
	fmt.Println()
	fmt.Println("TODO: Implement Abstract Factory pattern example")
}

func demoBuilder() {
	printHeader("BUILDER PATTERN")
	fmt.Println("Constructs complex objects step by step.")
	fmt.Println()
	fmt.Println("TODO: Implement Builder pattern example")
	fmt.Println("Hint: Use method chaining for fluent API")
}

func demoPrototype() {
	printHeader("PROTOTYPE PATTERN")
	fmt.Println("Creates new objects by copying existing ones.")
	fmt.Println()
	fmt.Println("TODO: Implement Prototype pattern example")
}

// Structural Patterns Demos
func demoAdapter() {
	printHeader("ADAPTER PATTERN")
	fmt.Println("Allows incompatible interfaces to work together.")
	fmt.Println()
	fmt.Println("TODO: Implement Adapter pattern example")
}

func demoBridge() {
	printHeader("BRIDGE PATTERN")
	fmt.Println("Separates abstraction from implementation.")
	fmt.Println()
	fmt.Println("TODO: Implement Bridge pattern example")
}

func demoComposite() {
	printHeader("COMPOSITE PATTERN")
	fmt.Println("Composes objects into tree structures.")
	fmt.Println()
	fmt.Println("TODO: Implement Composite pattern example")
}

func demoDecorator() {
	printHeader("DECORATOR PATTERN")
	fmt.Println("Adds responsibilities to objects dynamically.")
	fmt.Println()
	fmt.Println("TODO: Implement Decorator pattern example")
}

func demoFacade() {
	printHeader("FACADE PATTERN")
	fmt.Println("Provides simplified interface to complex subsystem.")
	fmt.Println()
	fmt.Println("TODO: Implement Facade pattern example")
}

func demoFlyweight() {
	printHeader("FLYWEIGHT PATTERN")
	fmt.Println("Shares data to support large numbers of objects efficiently.")
	fmt.Println()
	fmt.Println("TODO: Implement Flyweight pattern example")
}

func demoProxy() {
	printHeader("PROXY PATTERN")
	fmt.Println("Provides placeholder for another object.")
	fmt.Println()
	fmt.Println("TODO: Implement Proxy pattern example")
}

// Behavioral Patterns Demos
func demoChainOfResponsibility() {
	printHeader("CHAIN OF RESPONSIBILITY PATTERN")
	fmt.Println("Passes requests along a chain of handlers.")
	fmt.Println()
	fmt.Println("TODO: Implement Chain of Responsibility pattern example")
}

func demoCommand() {
	printHeader("COMMAND PATTERN")
	fmt.Println("Encapsulates requests as objects.")
	fmt.Println()
	fmt.Println("TODO: Implement Command pattern example")
}

func demoInterpreter() {
	printHeader("INTERPRETER PATTERN")
	fmt.Println("Defines grammar and interpreter for a language.")
	fmt.Println()
	fmt.Println("TODO: Implement Interpreter pattern example")
}

func demoIterator() {
	printHeader("ITERATOR PATTERN")
	fmt.Println("Accesses elements sequentially without exposing structure.")
	fmt.Println()
	fmt.Println("TODO: Implement Iterator pattern example")
	fmt.Println("Hint: Can use channels for Go-idiomatic iteration")
}

func demoMediator() {
	printHeader("MEDIATOR PATTERN")
	fmt.Println("Defines simplified communication between objects.")
	fmt.Println()
	fmt.Println("TODO: Implement Mediator pattern example")
}

func demoMemento() {
	printHeader("MEMENTO PATTERN")
	fmt.Println("Captures and restores object's internal state.")
	fmt.Println()
	fmt.Println("TODO: Implement Memento pattern example")
}

func demoObserver() {
	printHeader("OBSERVER PATTERN")
	fmt.Println("Defines one-to-many dependency between objects.")
	fmt.Println()
	fmt.Println("TODO: Implement Observer pattern example")
	fmt.Println("Hint: Can use channels for Go-idiomatic pub/sub")
}

func demoState() {
	printHeader("STATE PATTERN")
	fmt.Println("Allows object to alter behavior when state changes.")
	fmt.Println()
	fmt.Println("TODO: Implement State pattern example")
}

func demoStrategy() {
	printHeader("STRATEGY PATTERN")
	fmt.Println("Defines family of algorithms and makes them interchangeable.")
	fmt.Println()
	fmt.Println("TODO: Implement Strategy pattern example")
}

func demoTemplateMethod() {
	printHeader("TEMPLATE METHOD PATTERN")
	fmt.Println("Defines skeleton of algorithm in base structure.")
	fmt.Println()
	fmt.Println("TODO: Implement Template Method pattern example")
}

func demoVisitor() {
	printHeader("VISITOR PATTERN")
	fmt.Println("Separates algorithms from objects they operate on.")
	fmt.Println()
	fmt.Println("TODO: Implement Visitor pattern example")
}
