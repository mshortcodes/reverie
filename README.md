# Music Academy Website - Term Project

## Project Overview

This project is a comprehensive website for a Music Academy, developed as the term project for METCS601. The goal is to create a dynamic, database-driven website that fulfills the course requirements while exploring backend development with Go.

## Technology Stack

- **Backend:** Go (using standard library `html/template`)
- **Frontend:** Vanilla HTML5, CSS3, and JavaScript
- **Database:** Turso (SQLite)
- **Hosting:** Render or Fly.io (TBD)

## Key Features & Architecture

- **Monolithic Architecture:** A Go server will serve all HTML pages and handle form submissions.
- **Database Integration:** Turso is used to store dynamic content, specifically teacher biographies and recital sign-ups.
- **No React:** By choice, React is omitted to focus on vanilla web technologies and backend integration. This sacrifices 6 rubric points but aims to gain up to 10 extra credit points for database implementation.

## Page Structure (5 Core Pages)

1.  **Home Page:** Introduction to the academy.
2.  **Teachers Grid:** Displays a list of all teachers, dynamically generated from the database.
3.  **Teacher Detail View:** A dynamic template that displays detailed information for a selected teacher (counts as 1 page for structure, but serves ~20 dynamic views).
4.  **Recital Sign-up Form:** A form for students to register for upcoming recitals.
5.  **Recital Participants List:** Displays the current list of registered participants, dynamically pulled from the database.

## Extra Credit Goals

- **Database Connection:** Connecting to Turso to submit, retrieve, and display information.
- **Responsive Design:** Using CSS Grid and Flexbox without external frameworks.

## Deployment Plan

The application will be deployed on a platform like Render or Fly.io, which supports Go binaries and allows for easy connection to the Turso database.

## AI Usage Disclosure

- **Content:**
  To ensure a professional and polished final product without infringing on privacy, all teacher biographies and profile images are generated using AI. This approach avoids the use of "Lorem Ipsum" placeholder text, allowing for a realistic user experience.
- **README.md:** This documentation file was generated with AI assistance.
