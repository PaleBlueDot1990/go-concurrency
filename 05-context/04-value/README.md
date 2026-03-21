# Context with Value: `context.WithValue`

## Concept Focus
This exercise demonstrates `context.WithValue`, which attaches **request-scoped data** to a context and passes it through the call chain without adding parameters to every function signature.

### Key Takeaways
1. **`context.WithValue(parent, key, val)`**: Creates a child context carrying a key-value pair. The value is retrievable downstream via `ctx.Value(key)`.
2. **Custom Key Types**: Keys should be **unexported custom types** (like `type userIDKeyType string`) to avoid collisions between packages. Using plain strings or built-in types as keys risks accidental overwrites by different packages storing values under the same key.
3. **Type Assertion on Retrieval**: `ctx.Value(key)` returns `interface{}`, so a type assertion (e.g., `.(string)`) is needed to extract the concrete value.
4. **When to Use**: Context values are meant for request-scoped metadata that crosses API boundaries—like user IDs, trace IDs, or auth tokens. They should **not** be used for passing optional function parameters.

## Code Connection
In `main.go`, a cancellable context is created in `main` and passed to `processRequest`. This function attaches a user ID (`"jane"`) to the context using `context.WithValue` with the custom key type `userIDKeyType("userIDKey")`, then passes the enriched context to `checkMembership`. The `checkMembership` function spawns a goroutine that extracts the user ID via `ctx.Value(userIDKeyType("userIDKey")).(string)`, looks it up in the `db` map, and sends the membership status back on a channel. The result (`true` for `"jane"`) is printed by `processRequest`.
