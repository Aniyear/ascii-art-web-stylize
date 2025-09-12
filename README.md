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
├── static/      # ASCII art logic
│   └── css/
│       └── style.css
├── main.go
└── README.md
```

---

## Allowed packages
Only standard Go packages are used.


