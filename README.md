# ASCII Art Generator

A Go command-line application that converts text into ASCII art using one font template (standard.txt). The program takes a string input and renders it using stylized ASCII characters from predefined font files.

## Features

- **Multi-line Support**: Handle multi-line text input with `\n` sequences
- **Input Validation**: Validates input for printable ASCII characters only
- **Template Integrity**: Uses SHA256 hashing to verify template file integrity
- **Error Handling**: Comprehensive error handling for invalid inputs and corrupted files

## Project Structure

```
ascii-art/
├── 1.color/            # Color enhancement features (not included in the scope of program)
├── 2.output/           # Output formatting features (not included in the scope of program)
├── 3.fs/               # File system operations (not included in the scope of program)
├── 4.justify/          # Text justification features (not included in the scope of program)
└── 5.reverse/          # Reverse engineering features (not included in the scope of program)
├── main.go         # Main application logic
├── go.mod          # Go module definition
├── processor/      # Processing modules/packages
│   ├── printing.go     # Printing ascii-art to output
│   ├── processor.go    # Processing banner to generate ascii-art
├── banners/        # ASCII art template files directory
│   ├── standard.txt    # Standard font template
│   ├── shadow.txt      # Shadow font template
│   └── thinkertoy.txt  # Thinkertoy font template
└── README.md       # Project documentation
```

## Installation

1. **Clone or download the project**
2. **Ensure Go is installed** (version 1.24.2 or compatible)
3. **Navigate to the core module directory**

# ASCII Art Generator

## Usage

Convert any text to ASCII art:

```bash
go run . "Your text here"
```

### Examples

```bash
go run . "Hello World"
go run . "Special characters! @#$%"
go run . "Numbers 12345"
```

## Special Case: Text Containing `.go`

**If your text contains `.go` (like file patterns), you have two options:**

### Option 1: Use `go run .` (Recommended)
```bash
# ✅ Always works
go run . "*.go files" 
go run . "Check main.go"
go run . "Files: app.go, test.go"
```

### Option 2: Build first, then run
```bash
# ✅ Build once, use many times
go build .
./ascii-art "*.go files"
./ascii-art "Check main.go" 
./ascii-art "Files: app.go, test.go"
```

### ❌ What Doesn't Work
```bash
# This will cause "stat *.go: no such file or directory" error
go run main.go "*.go files"
```

**Why?** Go's toolchain treats arguments ending in `.go` as source files when using `go run main.go`. This is normal Go behavior, not a bug.

## ⚠️ Important Usage Notes

### Shell Character Escaping Issues

Be aware of the following shell interpretation issues that may cause unexpected behavior:

1. **Variables with Dollar Sign (`$`)**
   - **Issue**: Text containing `$text` doesn't work properly with double quotes
   - **Reason**: Shell interprets `$text` as a variable expansion
   - **Solution**: Use single quotes instead
   ```bash
   # ❌ Problematic - shell tries to expand $text variable
   go run . "$text example"
   
   # ✅ Correct - use single quotes to prevent variable expansion
   go run . '$text example'
   ```

2. **Exclamation Mark (`!`)**
   - **Issue**: Text containing `!` doesn't work properly with double quotes
   - **Reason**: Shell history expansion in bash
   - **Solution**: Use single quotes or escape with backslash
   ```bash
   # ❌ Problematic - shell history expansion
   go run . "Hello!"
   
   # ✅ Correct solutions
   go run . 'Hello!'
   go run . "Hello\!"
   ```

3. **File Pattern Matching**
   - **Issue**: Patterns like `*.go` or `*.txt` may be expanded by the shell
   - **Reason**: Shell glob expansion tries to match actual files
   - **Solution**: Use single quotes to prevent glob expansion
   ```bash
   # ❌ Problematic - shell expands to actual .go files in directory
   go run main.go "*.go files"
   
   # ✅ Correct - prevents file matching
   go run . "*.go files"
   go run . '*.go files'
   ```

### General Recommendation

**Use single quotes (`'`) instead of double quotes (`"`) for your input strings** to avoid most shell interpretation issues:

```bash
# Recommended approach
go run . 'Your $text with special! characters *.txt'
```

## Examples

**Input:** `go run . "Hello"`

**Output:**
```
 _    _          _   _        
| |  | |        | | | |       
| |__| |   ___  | | | |  ___  
|  __  |  / _ \ | | | | / _ \ 
| |  | | |  __/ | | | || (_) |
|_|  |_|  \___| |_| |_| \___/ 
                              
                              
```

**Input:** `go run . "Hello\nWorld"`

**Output:**
```
 _    _          _   _        
| |  | |        | | | |       
| |__| |   ___  | | | |  ___  
|  __  |  / _ \ | | | | / _ \ 
| |  | | |  __/ | | | || (_) |
|_|  |_|  \___| |_| |_| \___/ 
                              
                              

__          __           _       _  
\ \        / /          | |     | | 
 \ \  /\  / /___   _ __ | |   __| | 
  \ \/  \/ // _ \ | '__|| |  / _` | 
   \  /\  /| (_) || |   | | | (_| | 
    \/  \/  \___/ |_|   |_|  \__,_| 
                                   
                                   
```

## Font Templates

The application comes with three built-in font templates:

### 1. Standard (`standard.txt`)
- Classic, clean ASCII art style
- Good readability and standard proportions

### 2. Shadow (`shadow.txt`) - Not included in scope of this project
- Bold, blocky characters with shadow effect
- Higher visual impact

### 3. Thinkertoy (`thinkertoy.txt`) - Not included in scope of this project
- Unique, artistic style
- More decorative appearance

## Technical Details

### Input Validation

- **Character Set**: Only printable ASCII characters (ASCII 32-126) and newlines are allowed
- **Argument Count**: Exactly one string argument is required
- **Empty Input**: Empty strings are handled gracefully
- **Shell Escaping**: Be careful with special shell characters (`$`, `!`, `*`) - use single quotes to avoid issues

### Error Handling

The application provides detailed error messages for:
- Incorrect number of arguments
- Invalid characters in input
- Corrupted template files
- Hash verification failures


## Development

### Building

```bash
go build .
```

### Working with Other Modules

These modules are under development and not included in the scope of this project:

```bash
# Color features
cd ../1.color

# Output features  
cd ../2.output

# File system features
cd ../3.fs

# Justification features
cd ../4.justify

# Reverse engineering features
cd ../5.reverse
```

**Note**: Currently, the application uses the standard template by default. Future versions may include command-line options to select different font templates.

## Common Problems

### Problem 1: Single Quote Characters
```bash
# ❌ This doesn't work - shell gets confused
go run . '''
quote> 

# ❌ This is overly complex
go run . '"'"'
```

### Problem 2: Special Characters
```bash
# ❌ Shell tries to expand * as file glob
go run . *+,-./
go:165: no matches found: *+,-./

# ❌ Shell interprets $ as variable
go run . $hello
```

### Problem 3: Mixed Quotes in Text
```bash
# ❌ Incomplete quoting
go run . 'Hello "world"'
# May work but is inconsistent with other patterns
```

## ✅ Solutions

### For Single Quotes
```bash
# ✅ Best: Use double quotes
go run . "'"           # One single quote
go run . "'''"         # Three single quotes
go run . "Don't stop"  # Single quote in text
```

### For Special Characters
```bash
# ✅ Use double quotes for most special chars
go run . "*+,-./"
go run . "#$%&()"
go run . "@!^"

# ✅ Escape backslashes in double quotes
go run . "\\"
go run . "C:\\Users"
```

### For Complex Strings
```bash
# ✅ Double quotes handle most cases
go run . "Hello 'world' with *special* chars!"

# ✅ For strings with both quote types, use double quotes and escape
go run . "She said \"Hello\" and didn't stop"
```

## Quick Reference

| Character Type | Example | Solution |
|---|---|---|
| Single quotes | `'` | `go run . "'"` |
| Double quotes | `"` | `go run . '"'` |
| Asterisk | `*` | `go run . "*"` |
| Dollar sign | `$` | `go run . "$"` |
| Backslash | `\` | `go run . "\\"` |
| Mixed quotes | `'"` | `go run . "'\""` |

## General Rules

1. **Use double quotes by default** - they handle most special characters
2. **Escape backslashes** with `\\` inside double quotes  
3. **Test simple strings first** before complex ones
4. **Avoid mixing quote types** unless necessary

## Testing Your Strings

Always test with a simple example first:

```bash
# Test 1: Simple text
go run . "Hello"

# Test 2: Add your special characters
go run . "Hello*"

# Test 3: Your full complex string
go run . "Your full string with 'quotes' and *special* chars"
```

## Why This Happens

The shell processes your command line **before** passing arguments to your Go program. Special characters like `'`, `"`, `*`, `$`, and `\` have special meaning to the shell, so they need to be quoted or escaped to be treated as literal text.

Remember: The goal is to get your exact text passed to the Go program without shell interference!

## TEAM:
Madina
Talgat
Aniyar