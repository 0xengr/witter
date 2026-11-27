# Bruno collection for the Witter API

This folder **is** a Bruno collection. Bruno stores requests as plain-text
`.bru` files, so they live here in the repo next to the handlers and can be
edited with any text editor.

## Use it

1. Start the API: `make run` (default `http://localhost:8081`).
2. In Bruno: **Open Collection →** select this `bruno/` folder.
3. Right-click the collection → **Run**, or open a request and send it.

Run them in order. `Create User` saves the token returned by `POST /users`
into the `token` variable; `Create Post` uses it as a bearer token. You never
need to copy/paste a token between requests.

Override `baseUrl` and `handle` in `collection.bru` if needed.

With the Bruno CLI installed (`npm i -g @usebruno/cli`), `make bruno` runs the
whole collection from the terminal.

## Add a request for a new handler

Create a file like this, matching the route you just added:

```
meta {
  name: My Request
  type: http
  seq: 5
}

get {
  url: {{baseUrl}}/my/route
  body: none
  auth: none
}

assert {
  res.status: eq 200
}
```

Bruno picks up new files automatically. `seq` controls the order in a
collection run. If you're unsure about exact syntax, create one request in
the Bruno GUI once and inspect the `.bru` file it writes.

## Routes covered

| Request | Route |
| --- | --- |
| `healthz.bru` | `GET /healthz` |
| `users/create-user.bru` | `POST /users` |
| `posts/create-post.bru` | `POST /posts` (bearer) |
| `posts/list-posts.bru` | `GET /users/{handle}/posts` |
