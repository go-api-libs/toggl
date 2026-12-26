# Roadmap

Work not yet done in this module.

- **The rest of the API.** `api/swagger.json`, Toggl's own specification, has
  far more than the nine calls of the client: endpoints for managing
  projects, clients and tags, and detailed reports, which the README used to
  promise.
- **Members Toggl documents and the client does not know.** A tag, a project,
  a workspace and the user may hold more than the specification here says,
  such as `permissions` or the user's `tasks`. Outside debug mode, an answer
  with one of them fails to decode.
