# Blogging Platform API

Project Url

https://roadmap.sh/projects/blogging-platform-api

## Run
```bash
go run Delivery/main.go

API runs at http://localhost:8080

Endpoints & Example Commands

1️⃣ Create Post

curl -X POST http://localhost:8080/posts \
-H "Content-Type: application/json" \
-d '{
  "title": "My First Blog Post",
  "content": "This is the content of my first blog post.",
  "category": "Technology",
  "tags": ["Tech", "Programming"]
}'

2️⃣ Get All Posts

curl http://localhost:8080/posts

3️⃣ Get Single Post

curl http://localhost:8080/posts/{id}

4️⃣ Update Post

curl -X PUT http://localhost:8080/posts/{id} \
-H "Content-Type: application/json" \
-d '{
  "title": "Updated Title",
  "content": "Updated content",
  "category": "Technology",
  "tags": ["Tech","Programming","Go"]
}'

5️⃣ Delete Post

curl -X DELETE http://localhost:8080/posts/{id}

Project Structure
blog-api/
├── Delivery/
│   ├── main.go
│   ├── controllers/
│   └── routers/
├── Domain/
├── Infrastructure/
├── Repositories/
└── Usecases/
