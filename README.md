# Go Learning Journey

A structured learning repository to master Go programming fundamentals, from basic syntax to control flow.

## 📚 Project Structure

```
GoLang/
├── 01_Basics/
│   └── hello.go          # Hello World - Getting started with Go
├── 02_variables/
│   └── variabel.go       # Variable declaration and types
├── 03_constants/
│   └── constant.go       # Constants and immutability
├── 04_for/
│   └── for.go           # For loops and iteration
├── 05_if_else/
│   └── ifelse.go        # Conditional statements (if-else)
└── README.md
```

## 🎯 Learning Topics

### 01_Basics

**File:** `hello.go`

- Introduction to Go syntax
- Your first "Hello World" program
- Understanding package declaration and imports

### 02_variables

**File:** `variabel.go`

- Variable declaration (var, const, short assignment :=)
- Data types (int, string, bool, float64, etc.)
- Type inference
- Zero values in Go

### 03_constants

**File:** `constant.go`

- Declaring constants with const keyword
- Constant types and restrictions
- Enumeration patterns
- Best practices for constants

### 04_for

**File:** `for.go`

- For loop syntax variations
- Loops with range keyword
- Breaking and continuing loops
- Infinite loops

### 05_if_else

**File:** `ifelse.go`

- Conditional statements (if, else, else if)
- Boolean expressions
- Comparison and logical operators
- Short if statements

## 🚀 Getting Started

### Prerequisites

- Go 1.x installed on your system
- A text editor or IDE (VS Code, GoLand, etc.)
- Basic command line knowledge

### Installation

Download Go from: https://golang.org/dl/

### Running Programs

Run any Go program using:

```bash
go run <filename>.go
```

Examples:

```bash
cd 01_Basics
go run hello.go

cd ../02_variables
go run variabel.go
```

Or build and execute:

```bash
go build <filename>.go
./<filename>  # On Windows: <filename>.exe
```

## 📖 How to Use This Repository

1. **Start from the beginning:** Begin with `01_Basics/hello.go`
2. **Follow the sequence:** Work through each folder in numerical order
3. **Experiment:** Modify the code and run it to see results
4. **Understand concepts:** Read the comments in each file
5. **Practice:** Try writing your own variations

## 💡 Key Go Concepts Covered

- ✅ Package system and imports
- ✅ Variable and constant declarations
- ✅ Basic data types
- ✅ Control flow (if-else statements)
- ✅ Loops and iteration
- ✅ Go idioms and conventions

## 📝 Notes

- Go uses **camelCase** for variable names
- Package names should be lowercase
- Go enforces formatting with `gofmt`
- Unused imports will cause compilation errors

## 🔗 Useful Resources

- [Official Go Documentation](https://golang.org/doc/)
- [Go Tour](https://tour.golang.org/)
- [Effective Go](https://golang.org/doc/effective_go)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)

## 🎓 Next Steps

After completing these basics, explore:

- Functions and packages
- Arrays and slices
- Maps
- Structs and methods
- Interfaces
- Goroutines and channels
- Error handling

---

**Happy Learning! 🐹**
