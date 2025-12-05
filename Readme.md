Mini CMS (Go)

A simple mini Content Management System (CMS) built using Go, Chi Router, SQLite, and HTML/JS.
This project provides a lightweight backend API for creating and managing pages, along with a basic admin UI for adding content.

Features

Create, read, update, and delete pages.

API built using Go and Chi router.

SQLite database for storing pages.

Simple Admin Panel (HTML + JavaScript).

Public pages served directly from the web/public folder.

Clean project structure following Go best practices.

Project Structure
mini-cms/
│
├── cmd/
│   └── server/
│       └── main.go         – App entry point
│
├── internal/
│   ├── database/
│   │   └── db.go           – SQLite database setup
│   ├── handlers/
│   │   └── page_handlers.go – API handlers
│   └── models/
│       └── page.go          – Page model
│
├── web/
│   ├── admin/               – Admin UI
│   └── public/              – Public site
│
├── go.mod
└── go.sum

Requirements

Go 1.24+

SQLite

Git

Installation

Clone the repository:

git clone git@github.com:Shoaib552/mini-cms.git
cd mini-cms


Install dependencies:

go mod tidy

Run the Project

Use:

go run cmd/server/main.go


Server will start at:

http://localhost:8080

API Endpoints
1. Get all pages

GET /api/pages

2. Create a new page

POST /api/pages
JSON body:

{
  "title": "Home",
  "slug": "home",
  "content": "Welcome to my site"
}

3. Get a single page

GET /api/pages/{id}

4. Update a page

PUT /api/pages/{id}

5. Delete a page

DELETE /api/pages/{id}

Admin Panel

Access admin panel:

http://localhost:8080/admin/create.html


This panel allows creating new pages from a form.

How Pages Are Stored

New pages are added to pages table in SQLite database.

Fields:

id

title

slug

content

How to View the Created Pages

After creating a page, you can retrieve it through API:

http://localhost:8080/api/pages


This returns all pages.

You can also build a frontend to display pages from slug.

Build a Binary (optional)
go build -o mini-cms ./cmd/server/
