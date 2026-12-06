# 🎶 Reverie Music Academy

> A full-stack web application and digital portal for **Reverie Music Academy**, crafted with modern **HTML5**, **CSS3 (Grid & Flexbox)**, **Vanilla JavaScript**, **Go**, and a dual-mode database engine (**SQLite** locally & **Turso** in the cloud).

---

## 📌 Project Overview

**Reverie Music Academy** is a comprehensive web application developed as the term project for CS 601. The application serves as an interactive community and information hub for a premier music academy, showcasing faculty members, recital sign-ups, and live program registries.

### 🎯 Key Goals & Learning Objectives
- **Semantic HTML5 Architecture**: Implemented strictly with semantic tags (`<header>`, `<nav>`, `<main>`, `<section>`, `<footer>`, `<datalist>`, etc.) and integrated HTML5 SVG graphics.
- **Pure CSS3 Layouts (Zero Frameworks)**: Engineered completely from scratch without external frameworks (no Bootstrap, Tailwind, etc.), relying entirely on native **CSS Grid** and **CSS Flexbox** with media queries for full cross-device responsiveness.
- **DOM & Client-Side JavaScript**: Interactive form validation, input sanitization, and real-time DOM feedback without third-party libraries.
- **Full-Stack Database Integration (Extra Credit)**: Dynamic data-driven architecture supporting database retrieval and management (CRUD: query faculty directories, register recital performers, view live rosters, and delete performers).
- **Dual Database Environment**: Zero-config local persistence using SQLite (`database.db`) alongside production-ready cloud deployment using Turso (libSQL).

---

## 🏛️ Architecture & Tech Stack

```mermaid
graph TD
    Client["Client Browser (HTML5 / CSS3 / Vanilla JS)"]
    Router["Go HTTP Multiplexer (net/http)"]
    Handler["Application Handlers & Template Cache"]
    DBLayer["Data Models Layer (models.Teacher & models.Performer)"]
    LocalDB[("Local SQLite (database.db)")]
    RemoteDB[("Cloud Turso (libSQL)")]

    Client -->|HTTP Requests| Router
    Router -->|Routes to Handlers| Handler
    Handler -->|Queries / Mutations| DBLayer
    DBLayer -->|Default Local| LocalDB
    DBLayer -->|Production / Env Set| RemoteDB
    Handler -->|Executes Templates & Serves HTML| Client
```

- **Backend / Web Server**: **Go (Golang 1.22+)**
  - Standard library `net/http` router utilizing clean path-matching patterns (`GET /{$}`, `GET /teachers/{id}`, `POST /recital/signup`).
  - Pre-compiled HTML template caching (`html/template`) with shared base layouts and modular partials.
- **Frontend**:
  - **HTML5**: Semantic document structuring, datalists, and custom inline SVG iconography.
  - **CSS3**: Custom properties (CSS variables), Grid layouts, Flexbox navigation, responsive breakpoints (`@media`).
  - **JavaScript**: Vanilla DOM manipulation, regex pattern validation, and form event handling.
- **Database**:
  - **Local Development**: Embedded SQLite database (`database.db`) using `github.com/mattn/go-sqlite3`.
  - **Production Deployment**: Cloud SQLite database on **Turso** accessed via `github.com/tursodatabase/libsql-client-go/libsql`.
- **Hosting & Deployment**: **Render** Web Service.

---

## 📄 Site Map & Pages

The application consists of a comprehensive suite of content and dynamic functional pages:

| Page | Route | Description |
| :--- | :--- | :--- |
| **Home** | `/` | Welcoming hero banner, academy mission statement ("About Us"), and curriculum highlights ("Our Teachers"). |
| **Teachers Directory** | `/teachers` | Responsive card grid displaying portraits and names of all 20 academy faculty members pulled dynamically from the database. |
| **Teacher Profile** | `/teachers/{id}` | Dedicated biography page showing an individual instructor's portrait, specialty instrument, and background details. |
| **Recital Signup** | `/recital/signup` | Interactive student sign-up form for the "Winter Wonderland Recital" featuring HTML5 datalists and client-side validation. |
| **Performers Roster** | `/recital/performers` | Dynamic, real-time registry displaying confirmed recital performers in a styled table, complete with deletion controls and flash notification alerts. |
| **Not Found (404)** | `/*` (catch-all) | Custom styled 404 error page with quick-navigation back to the homepage. |

---

## ✨ Major Features & Implementation Details

### 1. 📐 Responsive Layout with CSS Grid & Flexbox (No Frameworks)
- **CSS Grid**:
  - The **Home Page** utilizes a 4-column balanced grid to present introductory text and section headings, cleanly restructuring to single-column blocks on mobile screens (`@media (max-width: 1024px)`).
  - The **Teachers Page** features an auto-adjusting responsive card grid (`repeat(auto-fit, minmax(300px, 1fr))`) that smoothly adapts to any screen width.
  - The **Recital Page** utilizes CSS Grid `place-items: center` to center the glassmorphism-styled signup card over the winter backdrop.
- **CSS Flexbox**:
  - Sticky top navigation bar with hover effects and brand alignment, adjusting to a column layout on tablets and mobile devices.
  - Flex column document architecture with `min-height: 100vh` and `flex: 1` on `<main>`, guaranteeing footers remain docked at the bottom of the viewport.
  - Teacher detail layout pairing portraits and multi-paragraph biographies.

### 2. 🛡️ Client-Side Form Validation (Vanilla DOM)
The Recital sign-up form (`/recital/signup`) is equipped with custom JavaScript validation (`ui/static/js/main.js`):
- **Full Field Verification**: Validates that required fields (Name, Age, Email, Instrument, Song, Composer) are not empty.
- **Age Bounds Checking**: Verifies age is a numeric integer between 3 and 120.
- **Regex Email Validation**: Enforces standard email formatting via regular expression checking (`/^[^\s@]+@[^\s@]+\.[^\s@]+$/`).
- **Interactive Datalist Validation**: Checks the entered instrument against a predefined whitelist of approved academy instruments (`validInstruments`), clearing the field and flagging invalid choices.
- **Real-Time Error Reporting**: Dynamic insertion of inline red error messages directly below the corresponding input without full-page reloads.

### 3. 💾 Dynamic Database CRUD & Flash Notifications
- **Performers Registry**: Submitting the recital form inserts a new record into the database (`INSERT INTO performers (...)`) and redirects to `/recital/performers`.
- **Instant Deletion**: Each performer row provides a deletion action (`POST /recital/performers/{id}`) executing `DELETE FROM performers WHERE id = ?`.
- **Cookie Flash Messages**: Removing a performer triggers a secure temporary HTTP cookie that displays a green success notification banner upon redirection, automatically invalidated upon receipt (`Cache-Control: no-store`).

---

## 🚀 Running the Project

To make running the project as effortless as possible, **pre-compiled standalone executable binaries** are included directly in the root directory for all major operating systems. **No Go installation or compilation is necessary to test the project locally.**

### 📦 Pre-Compiled Binaries

| Binary Name | Target Platform / OS | Description |
| :--- | :--- | :--- |
| **`app`** *(Default)* | **macOS (Apple Silicon / ARM64)** | Default binary for M1/M2/M3/M4 Macs. |
| **`app-mac-intel`** | **macOS (Intel / x86_64)** | For Intel-based Macs. |
| **`app-linux`** | **Linux (x86_64)** | For standard Linux distributions. |
| **`app-windows.exe`** | **Windows (x64)** | For Windows workstations. |

---

### 💻 Step-by-Step Instructions

#### Option A: Running the Pre-Compiled Binary (Recommended)

1. Open your terminal and navigate to the project directory:
   ```bash
   cd reverie
   ```

2. Run the binary matching your operating system:
   - **macOS Apple Silicon (Default)**:
     ```bash
     ./app
     ```
   - **macOS Intel**:
     ```bash
     ./app-mac-intel
     ```
   - **Linux**:
     ```bash
     ./app-linux
     ```
   - **Windows (Command Prompt / PowerShell)**:
     ```powershell
     .\app-windows.exe
     ```

3. Open your browser and navigate to:
   ```
   http://localhost:4000
   ```

#### ⚠️ Troubleshooting: "Permission Denied"
When unzipping project archives on macOS or Linux, the operating system may remove execution permissions from binaries. If you see an error like `permission denied: ./app`, run:
```bash
chmod +x app
```
*(Or `chmod +x app-mac-intel` / `chmod +x app-linux` depending on the binary you are running).*

---

### 🗄️ Local Database vs. Cloud Database

- **Local Execution (Default)**: When running the binaries or starting the application locally without extra configuration, the server detects that no cloud credentials are provided and automatically connects to the included local SQLite file:
  ```
  reverie/database.db
  ```
  All reads, sign-ups, and deletions will persist locally in this file.
- **Cloud Execution (Render)**: In the deployed cloud environment on Render, the application reads the `TURSO_DB_URL` and `TURSO_DB_TOKEN` environment variables and connects directly to the remote distributed **Turso** database.

---

### Option B: Running from Source (Optional)

If you have **Go (1.22+)** installed and wish to run directly from source:
```bash
go run ./cmd/web
```
The server will start on port `4000` (`http://localhost:4000`).

---

## 🌐 Deployment Details

- **Web Hosting**: Deployed on **Render** as a managed web service.
- **Database Service**: Hosted on **Turso** (distributed serverless SQLite via libSQL).
- **Environment Configuration**: Render injects `PORT`, `TURSO_DB_URL`, and `TURSO_DB_TOKEN` at startup to automatically connect the production service to the cloud database.

---

## 🤖 AI Usage Disclosure

In compliance with academic integrity and course guidelines, the scope of artificial intelligence assistance used in this project is disclosed as follows:

- **AI-Assisted Assets & Content Generation**:
  - **Imagery**: AI generation tools were used to produce graphic assets, including the homepage hero banner (`hero.png`), decorative background imagery (`snowflakes.png`), and all 20 teacher portraits in `ui/static/img/teachers/`.
  - **Text Content & Bios**: AI was used to generate all text content across the site, including the academy's "About Us" and introductory paragraphs, as well as the 20 fictional faculty biographies. This was done to avoid infringing on other's privacy with real biographies.
  - **Validation Regex**: AI was used to generate the regular expression used for email validation.
  - **Documentation & Consultation**: AI was utilized to assist in drafting this `README.md` file and for general consultation.
- **Student-Authored Code**:
  - **All Go backend code** (`cmd/web/`, `internal/models/`), routing, HTTP handlers, template caching, and database queries were written by the student.
  - **All HTML5 templates** (`ui/html/`), custom partials, and semantic layout tags were written by the student.
  - **All CSS3 stylesheets** (`ui/static/css/main.css`), including custom Grid systems, Flexbox structures, media query responsiveness, and color variables, were written by the student.
  - **All JavaScript code** (`ui/static/js/main.js`), form event listeners, DOM error bindings, and validation logic were written by the student.
