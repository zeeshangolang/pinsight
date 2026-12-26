# Pinsight

A Pinterest-style image app written in Go. Upload an image with a title and description, then open any post to see visually similar ones.

## Screenshots

### Home feed
![Home feed](pics/c.png)


### Similar posts
![Similar posts](pics/a.png)

## How it works

1. An uploaded image is stored in Supabase Storage.
2. The image is sent to the Jina Embeddings API (`jina-clip-v2`), which returns a vector.
3. The post and its vector are saved in Postgres (Neon) using `pgvector`.
4. A post page runs a nearest-neighbour query and shows the 6 closest posts.

## Tech stack

- Go 1.25 (`net/http`, `html/template`, `log/slog`)
- PostgreSQL on Neon with `pgvector`
- Supabase Storage
- Jina CLIP v2 embeddings

## Setup

### Requirements

- Go 1.25+
- A Postgres database with `pgvector` (for example Neon)
- A Supabase project with a **public** storage bucket named `newb`
- A Jina API key

### Database

```sql
CREATE EXTENSION IF NOT EXISTS vector;

CREATE TABLE posts (
    id          SERIAL PRIMARY KEY,
    title       TEXT NOT NULL,
    descr       TEXT NOT NULL,
    imagelink   TEXT NOT NULL,
    embeddings  VECTOR(1024) NOT NULL
);
```

### Environment variables

The app reads these from the shell (it does not load `.env` files itself).

```bash
export neondb_dsn="postgres://user:password@host/dbname?sslmode=require"
export supabasestorageurl1="https://<project-ref>.supabase.co/storage/v1"
export supabase_pin_key="<supabase-key>"
export Jina_Api_Key="<jina-key>"
```

> **Note:** The public image URL is currently hardcoded in `cmd/handlers.go`. Change it to your own Supabase project before running.

### Run

```bash
git clone https://github.com/zeeshangolang/pinsight.git
cd pinsight
go run ./cmd
```

Open http://localhost:8000. Run it from the project root, because template and static paths are relative.

## Routes

| Method | Path          | Description                  |
|--------|---------------|------------------------------|
| GET    | `/`           | All posts                    |
| GET    | `/posts`      | Upload form                  |
| POST   | `/posts`      | Create a post (max 10 MB)    |
| GET    | `/posts/{id}` | Posts similar to the given one |

## Project structure

```
cmd/             server, routes, handlers, API and storage helpers
internal/model/  database queries
ui/html/         templates
ui/static/       CSS and images
```