# Ascii Art Web | Stylized version

## Description
This is a simple web version of the **ascii-art** project.  
You can enter text, choose a banner style (`standard`, `shadow`, or `thinkertoy`), and see the generated ASCII art in your browser.

The server is written in Go and uses HTML templates for the web page.

---

## Features

- **Multi-line Support**: Handle multi-line text input with `\n` sequences
- **Input Validation**: Validates input for printable ASCII characters only
- **Template Integrity**: Uses SHA256 hashing to verify template file integrity
- **Error Handling**: Comprehensive error handling for invalid inputs and corrupted files

---
## Implementation details

1. Read the input text and split it into lines.
2. Validate that all characters are within printable ASCII (32–126).
3. Load the chosen banner file from `/banners` (standard, shadow, thinkertoy).
4. For each character in the input:
   - Calculate its ASCII code.
   - Map it to the corresponding ASCII art lines in the banner file.
   - Append to the output line by line.
5. Return the full ASCII art string to the template.

---

## Authors
- Aniyar Baibossyn
- Daniyar Kenzhegulov
- Medet Naukhanbekov

---

## Usage
1. Clone this repository:
   ```bash
   git clone https://01.tomorrow-school.ai/git/abaiboss/ascii-art-web-stylize
   cd ascii-art-web-stylize
   ```

2. Run the server:
   ```bash
   go run main.go
   ```

3. Open in browser:
   ```
   http://localhost:8080/ascii-art/
   ```

---

## Project Structure
```
ascii-art-web/
├── banners/        # Banner style files
├── templates/      # HTML templates
│   └── index.html
├── processor/      # ASCII art logic
│   └── processor.go
│   └── printing.go
├── static/      
│   └── css/
│       └── style.css
├── main.go
└── README.md
```

---

## Allowed packages
Only standard Go packages are used.


